package compile

import (
	"os"
	"path/filepath"
	"testing"
)

// TestParentModule: a module in a subdirectory of a repository takes the licence from its main module, also in a
// repository other than slogic; a directory of somebody else further up does not count.
// REQ: DEP-009
func TestParentModule(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module github.com/a/forms\n\ngo 1.26\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ module, dir, want string }{
		{"github.com/a/forms/check", filepath.Join(root, "check"), root},
		{"github.com/a/forms/tools/run", filepath.Join(root, "tools", "run"), root},
		{"github.com/a/other/check", filepath.Join(root, "check"), ""},
		{"github.com/a/forms", root, ""},
	} {
		if got := parentModule(c.module, c.dir); got != c.want {
			t.Errorf("%s: %q, want %q", c.module, got, c.want)
		}
	}
}
