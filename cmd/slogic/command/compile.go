package command

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/polestorm/goslogicgo/check"
	"github.com/polestorm/goslogicgo/cmd/slogic/compile"
	"github.com/polestorm/goslogicgo/deploy"
)

// ownRunner compiles an slrun with the libraries of the program.
type ownRunner struct {
	compiler       *compile.Compiler
	temp           string
	stdout, stderr io.Writer
}

// newOwnRunner reads app.slogic; nil with the code 0 means a program without libraries to compile in.
func newOwnRunner(dir, source string, stdout, stderr io.Writer) (*ownRunner, int) {
	fail := func(err error) (*ownRunner, int) {
		fmt.Fprintln(stderr, "slogic:", err)
		return nil, 1
	}
	b, problems, err := check.ReadBuild(os.DirFS(dir))
	if err != nil {
		return fail(err)
	}
	needed, err := compile.Needed(b)
	if err != nil {
		return fail(err)
	}
	if !needed {
		return nil, 0 // the usual check will show the errors of the file
	}
	if len(problems) > 0 {
		for _, p := range problems {
			fmt.Fprintln(stderr, filepath.Join(dir, p.File)+":"+p.Error.Error())
		}
		return nil, 1
	}
	c, err := compile.New(dir, b, source, stderr)
	if err != nil {
		return fail(err)
	}
	temp, err := os.MkdirTemp("", "slogic-runner-")
	if err != nil {
		c.Close()
		return fail(err)
	}
	return &ownRunner{compiler: c, temp: temp, stdout: stdout, stderr: stderr}, 0
}

func (o *ownRunner) close() {
	o.compiler.Close()
	os.RemoveAll(o.temp)
}

// host compiles the file for this machine: only this file can check a program with libraries.
func (o *ownRunner) host() (string, error) {
	file := filepath.Join(o.temp, hostName(deploy.Runner))
	return file, o.compiler.Build(file, compile.Target{})
}

func hostName(name string) string {
	if runtime.GOOS == "windows" {
		return name + ".exe"
	}
	return name
}

// call runs a command of the compiled file and returns its exit code.
func (o *ownRunner) call(file string, args ...string) int {
	cmd := exec.Command(file, args...)
	cmd.Stdout, cmd.Stderr = o.stdout, o.stderr
	err := cmd.Run()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return exit.ExitCode()
	}
	if err != nil {
		fmt.Fprintln(o.stderr, "slogic:", err)
		return 1
	}
	return 0
}

// build repeats the command build in the compiled file; for a given system it adds the file compiled for that system.
func (o *ownRunner) build(args []string, system, processor string) int {
	host, err := o.host()
	if err == nil && system != "" {
		if processor == "" {
			processor = deploy.Processors(system)[0]
		}
		target := filepath.Join(o.temp, "target")
		if err = o.compiler.Build(target, compile.Target{System: system, Processor: processor}); err == nil {
			var licenses []byte
			if licenses, err = o.compiler.Licenses(); err == nil {
				err = os.WriteFile(filepath.Join(o.temp, deploy.LicensesFile), licenses, 0o644)
			}
			args = append([]string{"-runner", target}, args...)
		}
	}
	if err != nil {
		fmt.Fprintln(o.stderr, "slogic:", err)
		return 1
	}
	return o.call(host, append([]string{"build"}, args...)...)
}

// Compile runs "compile [-source DIR] [-o FILE] DIR": it writes the file that runs the program in DIR on this machine, with
// the libraries app.slogic says from where to take, and prints its path. An editor asks that file for the libraries
// (describe) and runs the program with it.
func Compile(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("compile", flag.ContinueOnError)
	flags.SetOutput(stderr)
	source := flags.String("source", "", "the directory with the source of slogic (otherwise "+compile.SourceVariable+")")
	out := flags.String("o", "", "the file to write (otherwise dist/run/NAME in the directory of the program)")
	if flags.Parse(args) != nil {
		return 2
	}
	if flags.NArg() != 1 {
		fmt.Fprintln(stderr, "usage: slogic compile [-source DIR] [-o FILE] DIR")
		return 2
	}
	dir := flags.Arg(0)
	own, code := newOwnRunner(dir, *source, stdout, stderr)
	if own == nil {
		if code == 0 {
			fmt.Fprintf(stderr, "slogic compile: %s has no library line with from \"…\" and names no library of slogic; the plain slrun runs it\n", filepath.Join(dir, "app.slogic"))
			code = 1
		}
		return code
	}
	defer own.close()
	file := *out
	if file == "" {
		b, _, err := check.ReadBuild(os.DirFS(dir))
		if err != nil {
			fmt.Fprintln(stderr, "slogic compile:", err)
			return 1
		}
		if b.Binary == "" {
			b.Binary = deploy.Runner
		}
		file = filepath.Join(dir, "dist", "run", hostName(b.Binary))
	}
	if err := own.compiler.Build(file, compile.Target{}); err != nil {
		fmt.Fprintln(stderr, "slogic compile:", err)
		return 1
	}
	fmt.Fprintln(stdout, file)
	return 0
}
