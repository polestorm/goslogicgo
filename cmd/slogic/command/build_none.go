//go:build !sform

package command

import (
	"fmt"
	"io"

	"github.com/polestorm/goslogicgo/library"
)

// Build checks the forms of the program before it packs them, so it needs the form library.
func Build(_ []string, _ *library.Set, _, stderr io.Writer) int {
	fmt.Fprintln(stderr, "slogic build needs the form library: build with -tags sform (docs/testing.md)")
	return 2
}
