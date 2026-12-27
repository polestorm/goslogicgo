// Command labels is an slrun with the example library label: it runs examples/labels. An application with libraries
// of its own is built the same way.
package main

import (
	"github.com/polestorm/goslogicgo/examples/labels/label"
	"github.com/polestorm/goslogicgo/tools/slrun/runner"
)

func main() { runner.Main(label.Library) }
