//go:build !sform

package main

import (
	"fmt"
	"os"

	"github.com/polestorm/goslogicgo/form"
)

// formReader is nil in a build without the tag "sform": the contents of form files are not checked then
// (docs/testing.md).
var formReader form.Reader

// runProgram needs the form library, which this build does not have.
func runProgram([]string) int {
	fmt.Fprintln(os.Stderr, "slogic run needs the form library: build with -tags sform (docs/testing.md)")
	return 2
}
