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

package revive_test

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"fillmore-labs.com/vetconfig/adapters/revive"
)

func TestNew(t *testing.T) { //nolint:paralleltest // Revive rule instances are process-global.
	a, err := revive.New(revive.Settings{
		Rules: map[string]revive.Rule{
			"error-strings":  {},
			"argument-limit": {Arguments: []any{float64(2)}},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	analysistest.Run(t, analysistest.TestData(), a, "p")
}

func TestInvalidSettings(t *testing.T) { //nolint:paralleltest // Revive rule instances are process-global.
	tests := []struct {
		settings revive.Settings
		want     string
	}{
		{settings: revive.Settings{Rules: map[string]revive.Rule{"no-such-rule": {}}}, want: "rules"},
		{settings: revive.Settings{Rules: map[string]revive.Rule{"atomic": {Exclude: []string{"~["}}}}, want: "rules.atomic"},
		{settings: revive.Settings{EnableAllRules: true, EnableDefaultRules: true}, want: "enable-all-rules"},
		{settings: revive.Settings{Severity: "fatal"}, want: "severity"},
		{settings: revive.Settings{GoVersion: "x"}, want: "go-version"},
	}

	for _, tt := range tests { //nolint:paralleltest // Revive rule instances are process-global.
		t.Run(tt.want, func(t *testing.T) {
			_, err := revive.New(tt.settings)

			e, ok := errors.AsType[*revive.InvalidSettingError](err)
			if !ok {
				t.Fatalf("New(%+v) got error %v, want %T", tt.settings, err, e)
			}

			if e.Setting != tt.want {
				t.Errorf("New(%+v) got invalid setting %q, want %q", tt.settings, e.Setting, tt.want)
			}
		})
	}
}

func TestRulesJSON(t *testing.T) {
	t.Parallel()

	decode := func(in string) (revive.Settings, error) {
		var s revive.Settings

		dec := json.NewDecoder(strings.NewReader(in))
		dec.DisallowUnknownFields()

		err := dec.Decode(&s)

		return s, err
	}

	const in = `{"rules": {"atomic": null, "blank-imports": {}, "dot-imports": {"exclude": ["TEST"]}, "early-return": {"arguments": [{"allow-jump": true}]}}}`

	s, err := decode(in)
	if err != nil {
		t.Fatal(err)
	}

	if want := (map[string]revive.Rule{
		"atomic":        {},
		"blank-imports": {},
		"dot-imports":   {Exclude: []string{"TEST"}},
		"early-return":  {Arguments: []any{map[string]any{"allow-jump": true}}},
	}); !reflect.DeepEqual(s.Rules, want) {
		t.Errorf("got %v, want %v", s.Rules, want)
	}

	for _, bad := range []string{
		`{"rules": {"atomic": {"bogus": 1}}}`,
		`{"rules": ["atomic"]}`,
	} {
		if _, err := decode(bad); err == nil {
			t.Errorf("%s: expected error", bad)
		}
	}
}

// TestTypeAwareRules checks that rules needing type information are rejected when configured,
// but do not prevent using the rule sets containing them.
func TestTypeAwareRules(t *testing.T) { //nolint:paralleltest // Revive rule instances are process-global.
	_, err := revive.New(revive.Settings{Rules: map[string]revive.Rule{"errorf": {}}})
	if e, ok := errors.AsType[revive.UnsupportedRuleError](err); !ok || e != "errorf" {
		t.Errorf("New with rule errorf got error %v, want %T for it", err, e)
	}

	for _, s := range []revive.Settings{
		{Rules: map[string]revive.Rule{"errorf": {Disabled: true}}},
		{EnableAllRules: true},
		{},
	} {
		if _, err := revive.New(s); err != nil {
			t.Errorf("New(%+v): %v", s, err)
		}
	}
}
