//go:build !sform

package main

import "github.com/polestorm/goslogicgo/form"

// formReader is nil in a build without the tag "sform": the contents of form files are not checked then
// (docs/testing.md).
var formReader form.Reader
