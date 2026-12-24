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

package linefinder

import "testing"

func TestNormalizeTOMLLine(t *testing.T) {
	tests := []struct {
		name string
		line string
		want string
	}{
		{
			name: "plain_header",
			line: "[[package]]",
			want: "[[package]]",
		},
		{
			name: "header_with_trailing_comment",
			line: "[[package]] # note",
			want: "[[package]]",
		},
		{
			name: "header_with_comment_without_space",
			line: "[[packages]]#note",
			want: "[[packages]]",
		},
		{
			name: "header_with_trailing_whitespace",
			line: "  [[package]]   ",
			want: "[[package]]",
		},
		{
			name: "comment_only",
			line: "  # [[package]]",
			want: "",
		},
		{
			name: "hash_inside_double_quotes",
			line: `name = "beta#pkg" # trailing`,
			want: `name = "beta#pkg"`,
		},
		{
			name: "hash_inside_single_quotes",
			line: `name = 'beta#pkg' # trailing`,
			want: `name = 'beta#pkg'`,
		},
		{
			name: "escaped_quote_before_hash",
			line: `name = "beta\"#pkg" # trailing`,
			want: `name = "beta\"#pkg"`,
		},
		{
			name: "hash_inside_multiline_basic_string",
			line: `description = """foo # bar""" # trailing`,
			want: `description = """foo # bar"""`,
		},
		{
			name: "hash_inside_multiline_literal_string",
			line: `description = '''foo # bar''' # trailing`,
			want: `description = '''foo # bar'''`,
		},
		{
			name: "empty",
			line: "   ",
			want: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NormalizeTOMLLine(tt.line); got != tt.want {
				t.Errorf("NormalizeTOMLLine(%q) = %q, want %q", tt.line, got, tt.want)
			}
		})
	}
}
