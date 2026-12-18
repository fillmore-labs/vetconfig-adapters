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

package revive

import "fmt"

// InvalidSettingError reports a setting revive does not accept.
type InvalidSettingError struct {
	Setting string // name of the setting, such as "severity" or "rules.exported"
	Err     error
}

// Error implements the error interface.
func (e *InvalidSettingError) Error() string {
	return fmt.Sprintf("invalid revive setting %s: %v", e.Setting, e.Err)
}

// Unwrap returns the underlying error.
func (e *InvalidSettingError) Unwrap() error {
	return e.Err
}

// UnsupportedRuleError reports a rule that is not available because it is not hermetic.
// See the README for the list of unsupported rules.
type UnsupportedRuleError string

// Error implements the error interface.
func (e UnsupportedRuleError) Error() string {
	return fmt.Sprintf("unsupported revive rule %q: needs type information that revive cannot obtain hermetically", string(e))
}
