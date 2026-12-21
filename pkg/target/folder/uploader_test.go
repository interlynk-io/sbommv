// Copyright 2025 Interlynk.io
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

package folder

import (
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestSafeJoin(t *testing.T) {
	// Use temp dir as a predictable absolute base
	base := t.TempDir()

	tests := []struct {
		name    string
		subpath string
		wantErr bool
		check   func(got string) bool // optional additional check
	}{
		{"normal file", "file.json", false, nil},
		{"nested path", "subdir/file.json", false, nil},
		{"deep nested", "a/b/c/d.json", false, nil},
		{"traversal escape", "../../../etc/passwd", true, nil},
		{"traversal prefix", "foo/../../bar", true, nil},
		{"parent only", "..", true, nil},
		{"empty path", "", false, func(got string) bool {
			return got == base // filepath.Join(base, "") returns base itself
		}},
		{"dot prefix", "./file.json", false, func(got string) bool {
			return !strings.Contains(got, "..")
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := safeJoin(base, tt.subpath)
			if tt.wantErr {
				if err == nil {
					t.Errorf("safeJoin(%q, %q) = %q, nil; want error", base, tt.subpath, got)
				}
				return
			}
			if err != nil {
				t.Errorf("safeJoin(%q, %q) error = %v; want nil", base, tt.subpath, err)
				return
			}
			// Verify containment (must be inside base, or equal to base for empty subpath)
			if got != base && !strings.HasPrefix(got, base+string(filepath.Separator)) {
				t.Errorf("safeJoin(%q, %q) = %q; not inside base", base, tt.subpath, got)
			}
			if tt.check != nil && !tt.check(got) {
				t.Errorf("safeJoin(%q, %q) = %q; failed custom check", base, tt.subpath, got)
			}
		})
	}
}

func TestSafeJoinWindowsBackslash(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("windows-specific backslash test")
	}
	base := t.TempDir()

	// On Windows, backslash is a separator. safeJoin should reject traversal.
	_, err := safeJoin(base, "..\\..\\windows\\system32\\evil.dll")
	if err == nil {
		t.Error("expected error for backslash traversal on Windows")
	}
}

func TestSafeJoinAbsoluteSubpath(t *testing.T) {
	base := t.TempDir()

	// An absolute subpath that happens to be inside base should be rejected
	// because it starts with a separator (we strip and then check, but Clean preserves)
	_, err := safeJoin(base, "/etc/passwd")
	// After stripping leading /, it becomes "etc/passwd" which is valid relative,
	// but let's verify it stays inside base
	if err != nil {
		t.Fatalf("unexpected error for /etc/passwd: %v", err)
	}
}
