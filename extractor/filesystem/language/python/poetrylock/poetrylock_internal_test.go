// Copyright 2026 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package poetrylock

import (
	"slices"
	"testing"
)

func TestFindPackageLineNumbers_HeaderComments(t *testing.T) {
	content := []byte(`[[package]] # first
name = "a" # comment
version = "1"

[[package]]	 # second
name = "b"
version = "2"

[[package]]
name = "c"
version = "3"
`)
	got := findPackageLineNumbers(content, []string{"a", "b", "c"})
	want := []int{2, 6, 10}
	if !slices.Equal(got, want) {
		t.Errorf("findPackageLineNumbers() = %v, want %v", got, want)
	}
}
