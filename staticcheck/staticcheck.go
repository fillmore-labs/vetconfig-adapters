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

// Package staticcheck adapts [honnef.co/go/tools] analyzers (SA*, S1*, ST*, QF*)
// for [fillmore-labs.com/vetconfig] suites, replacing staticcheck.conf filesystem
// discovery with compiled-in configuration so analyzers remain hermetic.
//
// Note: [honnef.co/go/tools/unused] (U1000) is omitted because it computes a
// whole-program Result for staticcheck's lintcmd runner.
package staticcheck

import (
	"slices"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"
	"honnef.co/go/tools/analysis/lint"
	scconfig "honnef.co/go/tools/config"
	"honnef.co/go/tools/quickfix"
	"honnef.co/go/tools/simple"
	"honnef.co/go/tools/staticcheck"
	"honnef.co/go/tools/stylecheck"
)

// UnknownCheckError indicates a check filter pattern that matched no analyzers.
type UnknownCheckError struct {
	Pattern string
}

func (e *UnknownCheckError) Error() string {
	return "unknown staticcheck check: " + strconv.Quote(e.Pattern)
}

// Settings configures which Staticcheck analyzers run and supplies compiled-in
// options equivalent to staticcheck.conf.
type Settings struct {
	Checks                  []string `json:"checks,omitzero"`
	Initialisms             []string `json:"initialisms,omitzero"`
	DotImportWhitelist      []string `json:"dot-import-whitelist,omitzero"`
	HTTPStatusCodeWhitelist []string `json:"http-status-code-whitelist,omitzero"`
}

// Analyzers configures [Staticcheck]'s [honnef.co/go/tools/config.Analyzer] hermetically
// in memory from settings and returns the selected *analysis.Analyzer slice.
//
// It updates the process-global Analyzer and must not be called concurrently with
// running analyzers.
//
// [Staticcheck]: https://staticcheck.dev
func Analyzers(settings Settings) ([]*analysis.Analyzer, error) {
	installHermeticConfig(settings)

	all := allLintAnalyzers()

	return filterAnalyzers(all, settings.Checks)
}

func installHermeticConfig(settings Settings) {
	cfg := scconfig.DefaultConfig.Merge(scconfig.Config{
		Initialisms:             settings.Initialisms,
		DotImportWhitelist:      settings.DotImportWhitelist,
		HTTPStatusCodeWhitelist: settings.HTTPStatusCodeWhitelist,
	})

	scconfig.Analyzer.Run = func(*analysis.Pass) (any, error) {
		c := cfg

		return &c, nil
	}
}

func allLintAnalyzers() []*lint.Analyzer {
	return slices.Concat(
		staticcheck.Analyzers,
		simple.Analyzers,
		stylecheck.Analyzers,
		quickfix.Analyzers,
	)
}

func filterAnalyzers(all []*lint.Analyzer, patterns []string) ([]*analysis.Analyzer, error) {
	if len(patterns) == 0 {
		patterns = []string{"inherit"}
	}

	enabled := make([]bool, len(all))

	for _, rawPat := range patterns {
		negate := false

		pat := rawPat
		if strings.HasPrefix(pat, "-") {
			negate = true
			pat = pat[1:]
		}

		matched := false

		for i, la := range all {
			if !matchPattern(la, pat) {
				continue
			}

			matched = true
			enabled[i] = !negate
		}

		if !matched {
			return nil, &UnknownCheckError{rawPat}
		}
	}

	out := make([]*analysis.Analyzer, 0, len(all))
	for i, la := range all {
		if enabled[i] {
			out = append(out, la.Analyzer)
		}
	}

	return out, nil
}

func matchPattern(la *lint.Analyzer, pat string) bool {
	switch pat {
	case "all":
		return true
	case "default", "inherit":
		return !la.Doc.NonDefault
	}

	if prefix, ok := strings.CutSuffix(pat, "*"); ok {
		return strings.HasPrefix(la.Analyzer.Name, prefix)
	}

	return la.Analyzer.Name == pat
}
