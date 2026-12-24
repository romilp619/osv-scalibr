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

import "strings"

// NormalizeTOMLLine trims surrounding whitespace and removes a trailing TOML
// comment. Hash characters inside quoted strings are preserved.
func NormalizeTOMLLine(line string) string {
	return strings.TrimSpace(stripTOMLComment(strings.TrimSpace(line)))
}

// stripTOMLComment returns line with any unquoted '#' comment removed.
func stripTOMLComment(line string) string {
	inBasic := false
	inLiteral := false
	inMultiBasic := false
	inMultiLiteral := false
	escaped := false

	for i := 0; i < len(line); i++ {
		c := line[i]

		switch {
		case inMultiBasic:
			if isTripleQuote(line, i, '"') {
				inMultiBasic = false
				i += 2
			}
		case inMultiLiteral:
			if isTripleQuote(line, i, '\'') {
				inMultiLiteral = false
				i += 2
			}
		case inBasic:
			if escaped {
				escaped = false
				continue
			}
			if c == '\\' {
				escaped = true
				continue
			}
			if c == '"' {
				inBasic = false
			}
		case inLiteral:
			if c == '\'' {
				inLiteral = false
			}
		case c == '#':
			return line[:i]
		case c == '"':
			if isTripleQuote(line, i, '"') {
				inMultiBasic = true
				i += 2
			} else {
				inBasic = true
			}
		case c == '\'':
			if isTripleQuote(line, i, '\'') {
				inMultiLiteral = true
				i += 2
			} else {
				inLiteral = true
			}
		}
	}
	return line
}

func isTripleQuote(line string, i int, quote byte) bool {
	return i+2 < len(line) && line[i] == quote && line[i+1] == quote && line[i+2] == quote
}
