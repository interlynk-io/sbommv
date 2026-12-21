// Copyright 2026 Interlynk.io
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

package s3

import "testing"

func TestSanitizePath(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"normal path", "subdir/file.json", "subdir/file.json"},
		{"nested path", "a/b/c/d.json", "a/b/c/d.json"},
		{"traversal escape", "../../../etc/passwd", "passwd"},
		{"traversal with valid suffix", "foo/../../etc/passwd", "passwd"},
		{"leading slash", "/absolute/path.json", "absolute/path.json"},
		{"leading backslash", "\\windows\\path.json", "windows\\path.json"},
		{"double dots in middle", "subdir/../../../etc/passwd", "passwd"},
		{"only dots", "..", "unnamed-sbom"},
		{"empty after clean", ".", "unnamed-sbom"},
		{"empty string", "", "unnamed-sbom"},
		{"traversal then valid", "../foo/bar.json", "bar.json"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := sanitizePath(tt.input)
			if got != tt.expected {
				t.Errorf("sanitizePath(%q) = %q; want %q", tt.input, got, tt.expected)
			}
		})
	}
}
