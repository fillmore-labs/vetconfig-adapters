// Copyright 2026 Oliver Eikemeier. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//
// SPDX-License-Identifier: Apache-2.0

// Package revive adapts the [github.com/mgechev/revive] linter for
// [fillmore-labs.com/vetconfig] suites, replacing revive.toml discovery with
// compiled-in configuration.
//
// Revive rules that type-check the package themselves via the default importer
// (for example errorf, time-naming, var-declaration) read export data from
// disk and are therefore rejected with an [UnsupportedRuleError]; they are silently
// omitted from enable-all-rules and enable-default-rules.
//
// Revive rule instances are process-global and are configured in place, so all
// analyzers created in one process share the configuration of the most
// recently created one for the same rule.
package revive

import (
	"errors"
	"fmt"
	"go/token"
	"maps"
	"slices"
	"strings"

	goversion "github.com/hashicorp/go-version"
	reviveconfig "github.com/mgechev/revive/config"
	"github.com/mgechev/revive/lint"
	"golang.org/x/tools/go/analysis"
)

const (
	name = "revive"
	doc  = "revive is a fast, configurable, extensible, flexible, and beautiful linter for Go"

	// maxOpenFiles limits concurrent file reads, as in the revive command.
	maxOpenFiles = 1024
)

// Settings is the compiled-in equivalent of revive.toml.
type Settings struct {
	// Confidence is the minimum confidence of a failure to be reported (default 0.8).
	Confidence float64 `json:"confidence,omitzero"`
	// Severity is the default severity of rules and directives (default "warning").
	Severity string `json:"severity,omitzero"`
	// EnableAllRules enables all rules. Cannot be combined with EnableDefaultRules.
	EnableAllRules bool `json:"enable-all-rules,omitzero"`
	// EnableDefaultRules enables revive's default rule set in addition to Rules.
	EnableDefaultRules bool `json:"enable-default-rules,omitzero"`
	// IgnoreGeneratedHeader also lints files with a "Code generated" header.
	IgnoreGeneratedHeader bool `json:"ignore-generated-header,omitzero"`
	// GoVersion overrides the Go language version of the linted module.
	GoVersion string `json:"go-version,omitzero"`
	// Rules maps rule names to their configuration.
	// An empty or null value enables a rule with its default configuration.
	Rules map[string]Rule `json:"rules,omitzero"`
	// Directives configures revive's //revive:enable/disable directives by name.
	Directives map[string]Directive `json:"directives,omitzero"`
}

// Rule configures a single revive rule.
type Rule struct {
	Arguments []any    `json:"arguments,omitzero"`
	Severity  string   `json:"severity,omitzero"`
	Disabled  bool     `json:"disabled,omitzero"`
	Exclude   []string `json:"exclude,omitzero"`
}

// Directive configures a revive directive.
type Directive struct {
	Severity string `json:"severity,omitzero"`
}

// New returns an analyzer running [revive] with the given settings.
// With zero settings, revive's default rule set is used.
//
// It returns an [*InvalidSettingError] for settings revive does not accept and an
// [UnsupportedRuleError] for rules that are not hermetic.
//
// It updates process-global revive rule instances and must not be called
// concurrently with running analyzers.
//
// [revive]: https://revive.run
func New(settings Settings) (*analysis.Analyzer, error) {
	r, err := newRunner(settings)
	if err != nil {
		return nil, err
	}

	return &analysis.Analyzer{
		Name: name,
		Doc:  doc,
		URL:  "https://revive.run",
		Run:  r.run,
	}, nil
}

type runner struct {
	rules []lint.Rule
	conf  lint.Config
}

func newRunner(settings Settings) (runner, error) {
	conf, err := buildConfig(settings)
	if err != nil {
		return runner{}, err
	}

	rules, err := reviveconfig.GetLintingRules(conf, nil)
	if err != nil {
		return runner{}, &InvalidSettingError{Setting: "rules", Err: err}
	}

	// Deterministic rule order.
	slices.SortFunc(rules, func(a, b lint.Rule) int { return strings.Compare(a.Name(), b.Name()) })

	return runner{rules: rules, conf: *conf}, nil
}

func buildConfig(settings Settings) (*lint.Config, error) {
	if settings.EnableAllRules && settings.EnableDefaultRules {
		return nil, &InvalidSettingError{
			Setting: "enable-all-rules",
			Err:     errors.New("cannot be combined with enable-default-rules"),
		}
	}

	conf := &lint.Config{
		IgnoreGeneratedHeader: settings.IgnoreGeneratedHeader,
		Confidence:            settings.Confidence,
		Severity:              lint.Severity(settings.Severity),
		EnableAllRules:        settings.EnableAllRules,
		EnableDefaultRules:    settings.EnableDefaultRules,
		ErrorCode:             -1,
		WarningCode:           -1,
		Rules:                 make(lint.RulesConfig, len(settings.Rules)),
		Directives:            make(lint.DirectivesConfig, len(settings.Directives)),
	}

	if conf.Confidence == 0 {
		conf.Confidence = reviveconfig.DefaultConfidence
	}

	if conf.Severity == "" {
		conf.Severity = lint.SeverityWarning
	}

	switch conf.Severity {
	case lint.SeverityWarning, lint.SeverityError:
	default:
		return nil, &InvalidSettingError{Setting: "severity", Err: fmt.Errorf("unknown severity %q", settings.Severity)}
	}

	if settings.GoVersion != "" {
		v, err := goversion.NewVersion(settings.GoVersion)
		if err != nil {
			return nil, &InvalidSettingError{Setting: "go-version", Err: err}
		}

		conf.GoVersion = v
	}

	// Without any rule selection, behave like revive without a config file.
	if len(settings.Rules) == 0 && !settings.EnableAllRules {
		conf.EnableDefaultRules = true
	}

	for _, ruleName := range slices.Sorted(maps.Keys(settings.Rules)) {
		s := settings.Rules[ruleName]
		if _, ok := typeAwareRules[ruleName]; ok && !s.Disabled {
			return nil, UnsupportedRuleError(ruleName)
		}

		rc := lint.RuleConfig{
			Arguments: normalizeArguments(s.Arguments),
			Severity:  lint.Severity(s.Severity),
			Disabled:  s.Disabled,
			Exclude:   s.Exclude,
		}

		if err := rc.Initialize(); err != nil {
			return nil, &InvalidSettingError{Setting: "rules." + ruleName, Err: err}
		}

		conf.Rules[ruleName] = rc
	}

	for dirName, s := range settings.Directives {
		conf.Directives[dirName] = lint.DirectiveConfig{Severity: lint.Severity(s.Severity)}
	}

	reviveconfig.Normalize(conf)

	// Drop type-aware rules that were only added by enable-all-rules or
	// enable-default-rules; explicitly configured ones were rejected above.
	for ruleName := range conf.Rules {
		if _, ok := typeAwareRules[ruleName]; ok {
			delete(conf.Rules, ruleName)
		}
	}

	return conf, nil
}

// normalizeArguments converts JSON-decoded values to the types revive gets from
// [github.com/BurntSushi/toml]: integral numbers become int64, other numbers float64.
func normalizeArguments(args []any) []any {
	if args == nil {
		return nil
	}

	out := make([]any, len(args))
	for i, a := range args {
		out[i] = normalizeValue(a)
	}

	return out
}

func normalizeValue(v any) any {
	switch v := v.(type) {
	case float64:
		if i := int64(v); float64(i) == v {
			return i
		}

		return v
	case int:
		return int64(v)
	case []any:
		return normalizeArguments(v)
	case map[string]any:
		out := make(map[string]any, len(v))
		for k, e := range v {
			out[k] = normalizeValue(e)
		}

		return out
	default:
		return v
	}
}

func (r runner) run(pass *analysis.Pass) (any, error) {
	if len(pass.Files) == 0 {
		return nil, nil
	}

	files := make([]string, 0, len(pass.Files))
	tokFiles := make(map[string]*token.File, len(pass.Files))

	for _, f := range pass.Files {
		tf := pass.Fset.File(f.Pos())
		if tf == nil {
			continue
		}

		fname := pass.Fset.PositionFor(f.Pos(), false).Filename
		files = append(files, fname)
		tokFiles[fname] = tf
	}

	conf := r.conf
	if conf.GoVersion == nil {
		conf.GoVersion = moduleGoVersion(pass)
	}

	linter := lint.New(pass.ReadFile, maxOpenFiles)

	failures, err := linter.Lint([][]string{files}, r.rules, conf)
	if err != nil {
		return nil, err
	}

	var errs []error

	for failure := range failures {
		if failure.IsInternal() {
			errs = append(errs, errors.New(failure.Failure))

			continue
		}

		if failure.Confidence < conf.Confidence {
			continue
		}

		report(pass, tokFiles, &failure)
	}

	return nil, errors.Join(errs...)
}

// moduleGoVersion returns the language version of the package's module, so
// revive does not search for go.mod on disk.
func moduleGoVersion(pass *analysis.Pass) *goversion.Version {
	if pass.Module != nil {
		if v, err := goversion.NewVersion(strings.TrimPrefix(pass.Module.GoVersion, "go")); err == nil {
			return v
		}
	}

	return nil
}

func report(pass *analysis.Pass, tokFiles map[string]*token.File, failure *lint.Failure) {
	d := analysis.Diagnostic{
		Category: failure.RuleName,
		Message:  failure.RuleName + ": " + failure.Failure,
	}

	tf, ok := tokFiles[failure.Filename()]
	if !ok {
		// Position cannot be mapped; report at the package.
		d.Pos = pass.Files[0].Package
		d.Message = fmt.Sprintf("%s: %s (%s)", failure.RuleName, failure.Failure, failure.Position.Start)
		pass.Report(d)

		return
	}

	d.Pos = tokenPos(tf, failure.Position.Start)
	if end := tokenPos(tf, failure.Position.End); end > d.Pos {
		d.End = end
	}

	if failure.ReplacementLine != "" && failure.Position.Start.Line > 0 && failure.Position.End.Line <= tf.LineCount() {
		start := tf.LineStart(failure.Position.Start.Line)

		end := token.Pos(tf.Base() + tf.Size())
		if l := failure.Position.End.Line; l < tf.LineCount() {
			end = tf.LineStart(l + 1)
		}

		// ReplacementLine lacks the trailing newline.
		d.SuggestedFixes = []analysis.SuggestedFix{{
			Message:   "Apply revive suggestion",
			TextEdits: []analysis.TextEdit{{Pos: start, End: end, NewText: []byte(failure.ReplacementLine + "\n")}},
		}}
	}

	pass.Report(d)
}

func tokenPos(tf *token.File, p token.Position) token.Pos {
	if p.Offset >= 0 && p.Offset <= tf.Size() && p.IsValid() {
		return tf.Pos(p.Offset)
	}

	if p.Line >= 1 && p.Line <= tf.LineCount() {
		pos := tf.LineStart(p.Line)
		if p.Column > 1 {
			pos += token.Pos(p.Column - 1)
		}

		return min(pos, token.Pos(tf.Base()+tf.Size()))
	}

	return token.NoPos
}

// typeAwareRules lists revive rules that call lint.Package.TypeCheck. Revive
// then type-checks the package itself with importer.Default, which reads
// export data from GOROOT and the build cache and cannot be given the type
// information of the analysis driver. This violates the hermeticity required
// by GOEXPERIMENT=vetfiles, so these rules are not supported.
var typeAwareRules = map[string]struct{}{
	"context-keys-type":       {},
	"epoch-naming":            {},
	"errorf":                  {},
	"inefficient-map-lookup":  {},
	"modifies-value-receiver": {},
	"range-val-address":       {},
	"string-of-int":           {},
	"time-equal":              {},
	"time-naming":             {},
	"unexported-return":       {},
	"unhandled-error":         {},
	"var-declaration":         {},
}
