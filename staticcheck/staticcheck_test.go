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

//nolint:paralleltest // Shares global scconfig.Analyzer state.
package staticcheck_test

import (
	"errors"
	"slices"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"

	"fillmore-labs.com/vetconfig/adapters/staticcheck"
)

func TestAnalyzersSelection(t *testing.T) {
	tests := []struct {
		name        string
		settings    staticcheck.Settings
		wantPresent []string
		wantAbsent  []string
	}{
		{
			name:        "default_excludes_non_default",
			settings:    staticcheck.Settings{},
			wantPresent: []string{"SA1000", "S1000", "QF1001"},
			wantAbsent:  []string{"ST1003"},
		},
		{
			name:        "all_with_exclusions",
			settings:    staticcheck.Settings{Checks: []string{"all", "-ST1000", "-ST1012"}},
			wantPresent: []string{"SA1000", "ST1003"},
			wantAbsent:  []string{"ST1000", "ST1012"},
		},
		{
			name:        "prefix_and_negation",
			settings:    staticcheck.Settings{Checks: []string{"SA*", "-SA1000"}},
			wantPresent: []string{"SA1001", "SA4006"},
			wantAbsent:  []string{"SA1000", "S1000", "ST1003"},
		},
		{
			name:        "inherit_plus_specific_non_default",
			settings:    staticcheck.Settings{Checks: []string{"inherit", "ST1003"}},
			wantPresent: []string{"SA1000", "ST1003"},
			wantAbsent:  []string{"ST1000"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			list, err := staticcheck.Analyzers(tt.settings)
			if err != nil {
				t.Fatalf("Analyzers(%+v) unexpected error: %v", tt.settings, err)
			}

			names := make([]string, len(list))
			for i, a := range list {
				names[i] = a.Name
			}

			for _, want := range tt.wantPresent {
				if !slices.Contains(names, want) {
					t.Errorf("Analyzers(%+v) missing expected check %q", tt.settings, want)
				}
			}

			for _, absent := range tt.wantAbsent {
				if slices.Contains(names, absent) {
					t.Errorf("Analyzers(%+v) unexpectedly contains %q", tt.settings, absent)
				}
			}
		})
	}
}

func TestAnalyzersUnknownCheck(t *testing.T) {
	const pattern = "NOPE9999"

	_, err := staticcheck.Analyzers(staticcheck.Settings{Checks: []string{"all", pattern}})
	if e, ok := errors.AsType[*staticcheck.UnknownCheckError](err); !ok || e.Pattern != pattern {
		t.Errorf("Analyzers with check %s got error %v, want %T for it", pattern, err, e)
	}
}

func TestHermeticCompiledInConfig(t *testing.T) {
	list, err := staticcheck.Analyzers(staticcheck.Settings{
		Checks:      []string{"ST1003"},
		Initialisms: []string{"inherit", "K8S"},
	})
	if err != nil {
		t.Fatalf("Analyzers() unexpected error: %v", err)
	}

	var st1003 *analysis.Analyzer

	for _, a := range list {
		if a.Name == "ST1003" {
			st1003 = a
			break
		}
	}

	if st1003 == nil {
		t.Fatal("ST1003 missing from returned analyzers")
	}

	analysistest.Run(t, analysistest.TestData(), st1003, "st1003pkg")
}
