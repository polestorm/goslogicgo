//go:build sform

package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/polestorm/goslogicgo/check"
	"github.com/polestorm/goslogicgo/connection"
	"github.com/polestorm/goslogicgo/sformbind"
)

// runnerName to nazwa pliku, który uruchamia programy u odbiorcy (moduł tools/slrun).
const runnerName = "slrun"

// buildProgram makes the package of a program for the person who will use it (ADR 0001, decision 169): the
// checked files of the program, without what belongs to the author's machine, and on request the file that
// runs them on the system of that person.
func buildProgram(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("build", flag.ContinueOnError)
	flags.SetOutput(stderr)
	target := flags.String("os", "", "add the file that runs the program on this system: windows, macos or linux")
	arch := flags.String("arch", "", "the processor of that system: amd64 or arm64 (macos: arm64, the others: amd64)")
	runner := flags.String("runner", "", "the file that runs programs on that system (otherwise from the directory runners next to slogic)")
	conn := flags.String("connection", "", "a connection file to put in the package as connection.ini")
	out := flags.String("o", "", "the directory of the package (otherwise dist, or dist/SYSTEM, in the directory of the program)")
	if flags.Parse(args) != nil {
		return 2
	}
	if flags.NArg() != 1 {
		fmt.Fprintln(stderr, "usage: slogic build [-os windows|macos|linux] [-arch amd64|arm64] [-runner FILE] [-connection FILE] [-o DIR] DIR")
		return 2
	}
	fail := func(format string, a ...any) int {
		fmt.Fprintf(stderr, "slogic build: "+format+"\n", a...)
		return 1
	}
	if *target != "" && *target != "windows" && *target != "macos" && *target != "linux" {
		return fail("-os is windows, macos or linux")
	}
	if *arch != "" && *arch != "amd64" && *arch != "arm64" {
		return fail("-arch is amd64 or arm64")
	}
	if *target == "" && (*arch != "" || *runner != "") {
		return fail("-arch and -runner need -os")
	}
	src, err := filepath.Abs(flags.Arg(0))
	if err != nil {
		return fail("%v", err)
	}
	name := filepath.Base(src)

	// program z błędami nie trafia do odbiorcy
	loaded, problems, err := check.Load(os.DirFS(src), check.Options{Forms: sformbind.Read})
	if err != nil {
		return fail("%v", err)
	}
	failed := false
	for _, p := range problems {
		fmt.Fprintln(stderr, filepath.Join(flags.Arg(0), p.File)+":"+p.Error.Error())
		failed = failed || !p.Warning
	}
	if failed {
		return fail("the program in %s has errors; nothing was built", flags.Arg(0))
	}

	var connText []byte
	if *conn != "" {
		if connText, err = os.ReadFile(*conn); err != nil {
			return fail("%v", err)
		}
		cfg, errs := connection.Parse(connText)
		if len(errs) > 0 {
			return fail("%s: %v", *conn, errs[0])
		}
		if cfg.Sealed() {
			return fail("the password in %s is sealed with the key of this machine and cannot be read on another; write it in the open, it is sealed again on the first start there", *conn)
		}
	}

	runnerFile, runnerOut := "", ""
	if *target != "" {
		if *arch == "" {
			*arch = "amd64"
			if *target == "macos" {
				*arch = "arm64"
			}
		}
		ext := ""
		if *target == "windows" {
			ext = ".exe"
		}
		runnerOut = runnerName + ext
		if runnerFile = *runner; runnerFile == "" {
			exe, err := os.Executable()
			if err != nil {
				return fail("%v", err)
			}
			if real, err := filepath.EvalSymlinks(exe); err == nil {
				exe = real
			}
			runnerFile = filepath.Join(filepath.Dir(exe), "runners", runnerName+"-"+*target+"-"+*arch+ext)
		}
		if info, err := os.Stat(runnerFile); err != nil || !info.Mode().IsRegular() {
			return fail("no file that runs programs on %s (%s): %s is missing; put it there or name one with -runner", *target, *arch, runnerFile)
		}
	}

	dist := *out
	if dist == "" {
		dist = filepath.Join(src, "dist")
		if *target != "" {
			dist = filepath.Join(dist, *target)
		}
	}
	dest := filepath.Join(dist, name)
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return fail("%v", err)
	}
	// pliki programu z poprzedniego budowania, których w źródłach już nie ma, nie mogą zostać w pakiecie;
	// bazy i ustawień, które ktoś mógł tam założyć próbnym uruchomieniem, nie ruszamy
	old, err := os.ReadDir(dest)
	if err != nil {
		return fail("%v", err)
	}
	for _, e := range old {
		if !e.IsDir() && travels(e.Name()) {
			if err := os.Remove(filepath.Join(dest, e.Name())); err != nil {
				return fail("%v", err)
			}
		}
	}
	entries, err := os.ReadDir(src)
	if err != nil {
		return fail("%v", err)
	}
	copied := 0
	var left []string
	for _, e := range entries {
		switch {
		case strings.HasPrefix(e.Name(), "."):
		case e.IsDir():
			if e.Name() != "dist" {
				left = append(left, e.Name()+string(filepath.Separator))
			}
		case !travels(e.Name()):
			left = append(left, e.Name())
		default:
			if err := copyFile(filepath.Join(src, e.Name()), filepath.Join(dest, e.Name()), 0o644); err != nil {
				return fail("%v", err)
			}
			copied++
		}
	}
	fmt.Fprintf(stdout, "%s: %d files of the program\n", dest, copied)
	if len(left) > 0 {
		fmt.Fprintf(stdout, "left out: %s\n", strings.Join(left, ", "))
	}
	switch {
	case connText != nil:
		if err := os.WriteFile(filepath.Join(dest, connection.File), connText, 0o600); err != nil {
			return fail("%v", err)
		}
		fmt.Fprintf(stdout, "%s: from %s\n", filepath.Join(dest, connection.File), *conn)
	case loaded.Schema != nil && loaded.Schema.Dialect != "sqlite":
		fmt.Fprintf(stdout, "note: the program works on a %s server and the package has no %s; write one where the program will run\n", loaded.Schema.Dialect, connection.File)
	}
	// pakiet sprawdzamy tak, jak przeczyta go odbiorca: np. plik połączenia przy programie z bazą w pliku
	// to błąd, którego źródła autora nie mają
	if _, problems, err := check.Load(os.DirFS(dest), check.Options{Forms: sformbind.Read}); err != nil {
		return fail("%v", err)
	} else {
		bad := false
		for _, p := range problems {
			if !p.Warning {
				fmt.Fprintln(stderr, filepath.Join(dest, p.File)+":"+p.Error.Error())
				bad = true
			}
		}
		if bad {
			if connText != nil {
				os.Remove(filepath.Join(dest, connection.File))
			}
			return fail("the package in %s does not pass the check", dest)
		}
	}
	if runnerFile != "" {
		if err := copyFile(runnerFile, filepath.Join(dist, runnerOut), 0o755); err != nil {
			return fail("%v", err)
		}
		fmt.Fprintf(stdout, "%s: runs the program on %s (%s)\n", filepath.Join(dist, runnerOut), *target, *arch)
	} else if *target == "" {
		fmt.Fprintf(stdout, "note: the package has no %s; put the directory %s next to one (build with -os to add it)\n", runnerName, name)
	}
	return 0
}

// travels mówi, czy plik katalogu programu jedzie do odbiorcy: skrypty, formularze, schemat i dane początkowe.
// Baza, plik połączenia, plik zmian bazy, przykładowe dane formularzy dla edytora i wszystko inne zostaje.
func travels(name string) bool {
	lower := strings.ToLower(name)
	if lower == "migration.sql" {
		return false
	}
	return strings.HasSuffix(lower, ".slogic") || strings.HasSuffix(lower, ".sform.xml") || strings.HasSuffix(lower, ".sql")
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
