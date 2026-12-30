// Package command holds the commands check and build, which slogic and the slrun of an application share: only the
// latter has the libraries its programs name (ADR 0001, decision 176).
package command

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/polestorm/goslogicgo/check"
	"github.com/polestorm/goslogicgo/form"
	"github.com/polestorm/goslogicgo/library"
	"github.com/polestorm/goslogicgo/schema"
	"github.com/polestorm/goslogicgo/syntax"
)

// Check runs "check [-max-errors N] FILE|DIR..." and returns the exit code. A nil reader leaves the contents of
// form files unchecked; libraries are those the tool was built with, nil without any. With nil, as in slogic, the command
// compiles the libraries of a program that says from where to take them, and checks it with the result.
func Check(args []string, forms form.Reader, libraries *library.Set, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("check", flag.ContinueOnError)
	flags.SetOutput(stderr)
	maxErrors := flags.Int("max-errors", syntax.DefaultMaxErrors, "errors reported for one file")
	if flags.Parse(args) != nil {
		return 2
	}
	if flags.NArg() == 0 {
		fmt.Fprintln(stderr, "usage: check [-max-errors N] FILE|DIR...")
		return 2
	}
	failed := false
	for _, name := range flags.Args() {
		if info, err := os.Stat(name); err == nil && info.IsDir() {
			if libraries == nil && forms != nil {
				own, code := newOwnRunner(name, "", stdout, stderr)
				if own != nil {
					if host, err := own.host(); err != nil {
						fmt.Fprintln(stderr, "slogic:", err)
						code = 1
					} else {
						code = own.call(host, "check", "-max-errors", strconv.Itoa(*maxErrors), name)
					}
					own.close()
				}
				if own != nil || code != 0 {
					failed = failed || code != 0
					continue
				}
			}
			problems, err := check.Program(os.DirFS(name), check.Options{MaxErrors: *maxErrors, Forms: forms, Libraries: libraries})
			if err != nil {
				fmt.Fprintln(stderr, err)
				failed = true
			}
			for _, p := range problems {
				fmt.Fprintln(stdout, filepath.Join(name, p.File)+":"+p.Error.Error())
			}
			for _, p := range problems {
				failed = failed || !p.Warning // a warning does not change the exit code
			}
			continue
		}
		src, err := os.ReadFile(name)
		if err != nil {
			fmt.Fprintln(stderr, err)
			failed = true
			continue
		}
		var errs []*syntax.Error
		if strings.HasSuffix(strings.ToLower(name), ".sql") {
			_, errs = schema.Parse(src, schema.Options{MaxErrors: *maxErrors})
		} else {
			_, errs = syntax.Parse(src, syntax.Options{MaxErrors: *maxErrors})
		}
		for _, e := range errs {
			fmt.Fprintf(stdout, "%s:%v\n", name, e)
		}
		failed = failed || len(errs) > 0
	}
	if failed {
		return 1
	}
	return 0
}
