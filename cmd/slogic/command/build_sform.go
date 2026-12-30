//go:build sform

package command

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/polestorm/goslogicgo/cmd/slogic/compile"
	"github.com/polestorm/goslogicgo/connection"
	"github.com/polestorm/goslogicgo/deploy"
	"github.com/polestorm/goslogicgo/library"
	"github.com/polestorm/goslogicgo/sformbind"
)

// Build makes the package of a program for the person who will use it (ADR 0001, decision 169): the checked files of the program, without what belongs to the author's machine, and on request the file that
// runs them on the system of that person. Package deploy says what goes in; this command copies the files.
//
// With nil libraries, as in slogic, a program that says from where to take its libraries is packed by a file compiled for
// it, which has them; that needs the Go compiler (package compile).
func Build(args []string, libraries *library.Set, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("build", flag.ContinueOnError)
	flags.SetOutput(stderr)
	target := flags.String("os", "", "add the file that runs the program on this system: windows, macos or linux, or several with commas")
	arch := flags.String("arch", "", "the processor of that system: amd64 or arm64 (macos: arm64, the others: amd64)")
	runner := flags.String("runner", "", "the file that runs programs on that system (otherwise from the directory runners next to slogic)")
	source := flags.String("source", "", "the directory with the source of slogic, to compile the libraries of the program in (otherwise "+compile.SourceVariable+")")
	conn := flags.String("connection", "", "a connection file to put in the package as connection.ini")
	out := flags.String("o", "", "the directory of the package (otherwise dist, or dist/SYSTEM, in the directory of the program)")
	if flags.Parse(args) != nil {
		return 2
	}
	if flags.NArg() != 1 {
		fmt.Fprintln(stderr, "usage: slogic build [-os windows|macos|linux] [-arch amd64|arm64] [-runner FILE] [-source DIR] [-connection FILE] [-o DIR] DIR")
		return 2
	}
	fail := func(format string, a ...any) int {
		fmt.Fprintf(stderr, "slogic build: "+format+"\n", a...)
		return 1
	}
	if *target == "" && *runner != "" {
		return fail("-runner needs -os")
	}
	if systems := strings.Split(*target, ","); len(systems) > 1 {
		if *arch != "" || *runner != "" || *out != "" {
			return fail("-arch, -runner and -o go with one system")
		}
		for _, system := range systems {
			one := []string{"-os", strings.TrimSpace(system), "-source", *source, "-connection", *conn, flags.Arg(0)}
			if code := Build(one, libraries, stdout, stderr); code != 0 {
				return code
			}
		}
		return 0
	}
	src, err := filepath.Abs(flags.Arg(0))
	if err != nil {
		return fail("%v", err)
	}
	name := filepath.Base(src)
	if *runner == "" && libraries == nil {
		own, code := newOwnRunner(src, *source, stdout, stderr)
		if own != nil {
			defer own.close()
			return own.build(args, *target, *arch)
		}
		if code != 0 {
			return code
		}
	}
	opts := deploy.Options{System: *target, Processor: *arch, Forms: sformbind.Read, Libraries: libraries}
	if *conn != "" {
		if opts.Connection, err = os.ReadFile(*conn); err != nil {
			return fail("%v", err)
		}
	}
	pkg, problems, err := deploy.Plan(os.DirFS(src), opts)
	for _, p := range problems {
		fmt.Fprintln(stderr, filepath.Join(flags.Arg(0), p.File)+":"+p.Error.Error())
	}
	if err != nil {
		var de *deploy.Error
		if errors.As(err, &de) && de.Code == deploy.CodeProgram {
			return fail("the program in %s has errors; nothing was built", flags.Arg(0))
		}
		if errors.As(err, &de) && (de.Code == deploy.CodeConnection || de.Code == deploy.CodeSealed) {
			return fail("%s: %v", *conn, err)
		}
		return fail("%v", err)
	}

	if strings.EqualFold(pkg.RunnerName, name) {
		// on macOS and Linux the file and the directory of the program would have the same name in the package
		return fail("the binary and the directory of the program are both called %s; change the name in app.slogic (binary \"…\";)", name)
	}

	runnerFile := ""
	if pkg.RunnerSource != "" {
		if runnerFile = *runner; runnerFile == "" {
			exe, err := os.Executable()
			if err != nil {
				return fail("%v", err)
			}
			if real, err := filepath.EvalSymlinks(exe); err == nil {
				exe = real
			}
			runnerFile = filepath.Join(filepath.Dir(exe), "runners", pkg.RunnerSource)
		}
		if info, err := os.Stat(runnerFile); err != nil || !info.Mode().IsRegular() {
			return fail("no file that runs programs on %s: %s is missing; put it there or name one with -runner", *target, runnerFile)
		}
	}

	dist := *out
	if dist == "" {
		dist = filepath.Join(src, "dist", pkg.Dir)
	}
	dest := filepath.Join(dist, name)
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return fail("%v", err)
	}
	// files of the program from the previous build that are no longer in the source must not stay in the package;
	// we do not touch a database or settings that somebody may have created there with a trial run
	old, err := os.ReadDir(dest)
	if err != nil {
		return fail("%v", err)
	}
	for _, e := range old {
		if !e.IsDir() && deploy.Travels(e.Name()) {
			if err := os.Remove(filepath.Join(dest, e.Name())); err != nil {
				return fail("%v", err)
			}
		}
	}
	for _, f := range pkg.Files {
		if err := copyFile(filepath.Join(src, f), filepath.Join(dest, f), 0o644); err != nil {
			return fail("%v", err)
		}
	}
	fmt.Fprintf(stdout, "%s: %d files of the program\n", dest, len(pkg.Files))
	if len(pkg.Left) > 0 {
		fmt.Fprintf(stdout, "left out: %s\n", strings.Join(pkg.Left, ", "))
	}
	// the list of libraries from the previous build would name other versions, or a library that is no longer there
	manifest := filepath.Join(dest, deploy.LibrariesFile)
	if pkg.Libraries == nil {
		if err := os.Remove(manifest); err != nil && !os.IsNotExist(err) {
			return fail("%v", err)
		}
	} else {
		if err := os.WriteFile(manifest, pkg.Libraries, 0o644); err != nil {
			return fail("%v", err)
		}
		fmt.Fprintf(stdout, "%s: the versions of the libraries; only an slrun with the same ones runs the package\n", manifest)
	}
	if pkg.Connection == nil {
		// the connection file from the previous build would still carry the old password
		switch err := os.Remove(filepath.Join(dest, connection.File)); {
		case err == nil:
			fmt.Fprintf(stdout, "%s: removed, it came from an earlier build\n", filepath.Join(dest, connection.File))
		case !os.IsNotExist(err):
			return fail("%v", err)
		}
	}
	switch {
	case pkg.Connection != nil:
		if err := os.WriteFile(filepath.Join(dest, connection.File), pkg.Connection, 0o600); err != nil {
			return fail("%v", err)
		}
		fmt.Fprintf(stdout, "%s: from %s\n", filepath.Join(dest, connection.File), *conn)
	case pkg.NeedsConnection:
		fmt.Fprintf(stdout, "note: the program works on a %s server and the package has no %s; write one where the program will run\n", pkg.Engine, connection.File)
	}
	if runnerFile != "" {
		if err := copyFile(runnerFile, filepath.Join(dist, pkg.RunnerName), 0o755); err != nil {
			return fail("%v", err)
		}
		fmt.Fprintf(stdout, "%s: runs the program on %s\n", filepath.Join(dist, pkg.RunnerName), *target)
		// the licences of the modules in this file lie next to it and travel with it (point 177)
		licenses := filepath.Join(dist, deploy.LicensesFile)
		switch err := copyFile(filepath.Join(filepath.Dir(runnerFile), deploy.LicensesFile), licenses, 0o644); {
		case err == nil:
			fmt.Fprintf(stdout, "%s: the licences of the software inside it\n", licenses)
		case !os.IsNotExist(err):
			return fail("%v", err)
		default:
			if err := os.Remove(licenses); err != nil && !os.IsNotExist(err) {
				return fail("%v", err)
			}
			fmt.Fprintf(stdout, "note: there is no %s next to %s; the licences of the software inside it have to travel with the package\n", deploy.LicensesFile, runnerFile)
		}
	} else {
		fmt.Fprintf(stdout, "note: the package has no %s; put the directory %s next to one (build with -os to add it)\n", deploy.Runner, name)
	}
	return 0
}

func copyFile(from, to string, mode os.FileMode) error {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(to, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	if err := out.Chmod(mode); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
