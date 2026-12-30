// Command release builds the slrun files that slogic build copies into a package (the directory "runners"),
// for every system at once. Run it in tools/slrun:
//
//	go run ./release [-o DIR] [SYSTEM-PROCESSOR...]
//
// Without names it builds windows-amd64, macos-arm64 and linux-amd64; macos-amd64, linux-arm64 and
// windows-arm64 can be named. The files are called slrun-SYSTEM-PROCESSOR (with .exe for Windows), as slogic
// build looks for them, SHA256SUMS in the same directory lists their checksums, and LICENSES.txt holds the licences
// of the software inside them. The build uses no C compiler, so one machine builds them all.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/polestorm/goslogicgo/cmd/slogic/compile"
	"github.com/polestorm/goslogicgo/deploy"
)

// goos translates the name of a system in the names of slrun files into the name in Go.
var goos = map[string]string{"windows": "windows", "macos": "darwin", "linux": "linux"}

func main() {
	out := flag.String("o", "runners", "the directory for the files")
	flag.Parse()
	targets := flag.Args()
	if len(targets) == 0 {
		targets = []string{"windows-amd64", "macos-arm64", "linux-amd64"}
	}
	if err := build(*out, targets); err != nil {
		fmt.Fprintln(os.Stderr, "release:", err)
		os.Exit(1)
	}
}

// fileName gives the name of the file for the target and the parts of the go command; an error for an unknown target.
func fileName(target string) (name, system, arch string, err error) {
	system, arch, ok := strings.Cut(target, "-")
	if !ok || goos[system] == "" || arch != "amd64" && arch != "arm64" {
		return "", "", "", fmt.Errorf("%q is not a target: write SYSTEM-PROCESSOR with windows, macos or linux and amd64 or arm64", target)
	}
	name = "slrun-" + target
	if system == "windows" {
		name += ".exe"
	}
	return name, system, arch, nil
}

func build(out string, targets []string) error {
	for _, t := range targets {
		if _, _, _, err := fileName(t); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(out, 0o755); err != nil {
		return err
	}
	for _, t := range targets {
		name, system, arch, _ := fileName(t)
		cmd := exec.Command("go", "build", "-tags", "sform", "-trimpath", "-ldflags=-s -w", "-o", filepath.Join(out, name), ".")
		cmd.Env = append(os.Environ(), "GOOS="+goos[system], "GOARCH="+arch, "CGO_ENABLED=0")
		cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("%s: %w", t, err)
		}
	}
	licenses, err := compile.Licenses(".", nil)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(out, deploy.LicensesFile), licenses, 0o644); err != nil {
		return err
	}
	return writeSums(out)
}

// writeSums writes the checksums of all slrun files of the directory, also of those built earlier, in the order of names.
func writeSums(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	var lines []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasPrefix(e.Name(), "slrun-") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		lines = append(lines, hex.EncodeToString(sum[:])+"  "+e.Name())
		fmt.Printf("%s  %.1f MB\n", filepath.Join(dir, e.Name()), float64(len(data))/1e6)
	}
	sort.Slice(lines, func(i, j int) bool { return lines[i][66:] < lines[j][66:] })
	return os.WriteFile(filepath.Join(dir, "SHA256SUMS"), []byte(strings.Join(lines, "\n")+"\n"), 0o644)
}
