package compile

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// licenseName: LICENSE, LICENSE-3RD-PARTY.md, NOTICE, COPYING, OFL.txt, icons-LICENSE.txt…, but not a Go file.
var licenseName = regexp.MustCompile(`(?i)^([a-z0-9]+[-_.])*(licen[sc]es?|copying|notice|ofl)([-_.].*)?$`)

// Licenses returns the text of deploy.LicensesFile for the Go program in dir: the licences and notices of Go and of every
// module that is part of the program on any of the three systems. The same text of several modules stands there once.
// env is added to the environment of the Go compiler and flags to its arguments.
func Licenses(dir string, env []string, flags ...string) ([]byte, error) {
	goTool := func(more []string, args ...string) (string, error) {
		cmd := exec.Command("go", args...)
		cmd.Dir = dir
		cmd.Env = append(append(os.Environ(), env...), more...)
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil {
			return "", fmt.Errorf("the licences of the modules: %w\n%s", err, &stderr)
		}
		return string(out), nil
	}

	// module → directories where its licences can lie: the directory of the module, of its packages and of the files embedded in them
	dirs := map[string]map[string]bool{}
	roots := map[string]string{}
	const format = `{{with .Module}}{{.Path}} {{.Version}}{{"\t"}}{{.Dir}}{{"\t"}}{{$.Dir}}{{range $.EmbedFiles}}{{"\t"}}{{.}}{{end}}{{end}}`
	for _, system := range []string{"windows", "darwin", "linux"} {
		args := append([]string{"list", "-deps", "-tags", "sform", "-f", format}, flags...)
		list, err := goTool([]string{"GOOS=" + system, "GOARCH=amd64", "CGO_ENABLED=0"}, append(args, ".")...)
		if err != nil {
			return nil, err
		}
		for line := range strings.Lines(list) {
			f := strings.Split(strings.TrimRight(line, "\r\n"), "\t")
			if len(f) < 3 || strings.HasPrefix(f[0], "slogic.local/") {
				continue
			}
			module := strings.TrimSpace(f[0])
			if dirs[module] == nil {
				dirs[module] = map[string]bool{f[1]: true}
				roots[module] = f[1]
			}
			dirs[module][f[2]] = true
			for _, embedded := range f[3:] {
				dirs[module][filepath.Join(f[2], filepath.FromSlash(path.Dir(embedded)))] = true
			}
		}
	}

	type entry struct {
		modules []string
		name    string // the path of the file in the module, at the first module
		text    string
	}
	var entries []*entry
	byText := map[string]*entry{}
	add := func(module, name, text string) {
		text = strings.TrimSpace(strings.ReplaceAll(text, "\r\n", "\n"))
		e := byText[text]
		if e == nil {
			e = &entry{name: name, text: text}
			byText[text] = e
			entries = append(entries, e)
		}
		if !slices.Contains(e.modules, module) {
			e.modules = append(e.modules, module)
		}
	}
	collect := func(module, root string, from []string) (int, error) {
		n := 0
		for _, d := range from {
			files, err := os.ReadDir(d)
			if err != nil {
				return n, err
			}
			for _, f := range files {
				if f.IsDir() || !licenseName.MatchString(f.Name()) || strings.HasSuffix(f.Name(), ".go") {
					continue
				}
				src, err := os.ReadFile(filepath.Join(d, f.Name()))
				if err != nil {
					return n, err
				}
				rel, err := filepath.Rel(root, filepath.Join(d, f.Name()))
				if err != nil {
					return n, err
				}
				add(module, filepath.ToSlash(rel), string(src))
				n++
			}
		}
		return n, nil
	}

	version, err := goTool(nil, "env", "GOVERSION", "GOROOT")
	if err != nil {
		return nil, err
	}
	goVersion, goRoot, _ := strings.Cut(strings.TrimSpace(version), "\n")
	goRoot = strings.TrimSpace(goRoot)
	goModule := "Go " + strings.TrimPrefix(strings.TrimSpace(goVersion), "go") + " (the standard library)"
	found := false
	for _, d := range []string{goRoot, filepath.Dir(goRoot)} { // Homebrew keeps the licence one directory up
		if src, err := os.ReadFile(filepath.Join(d, "LICENSE")); err == nil {
			add(goModule, "LICENSE", string(src))
			found = true
			break
		}
	}

	var modules, without []string
	if !found {
		without = append(without, goModule+": https://go.dev/LICENSE") // some system packages do not have it
	}
	for m := range dirs {
		modules = append(modules, m)
	}
	slices.Sort(modules)
	for _, m := range modules {
		var from []string
		for d := range dirs[m] {
			from = append(from, d)
		}
		slices.Sort(from)
		n, err := collect(m, roots[m], from)
		if err != nil {
			return nil, err
		}
		if root := parentModule(strings.Fields(m)[0], roots[m]); n == 0 && root != "" {
			if n, err = collect(m, root, []string{root}); err != nil {
				return nil, err
			}
		}
		if n == 0 {
			without = append(without, m)
		}
	}

	var b strings.Builder
	b.WriteString("Licences and notices of the software inside the file that runs this program.\nWritten by slogic build; keep it with that file.\n")
	if len(without) > 0 {
		b.WriteString("\nWithout a licence file of their own:\n")
		for _, m := range without {
			b.WriteString("  " + m + "\n")
		}
	}
	for _, e := range entries {
		b.WriteString("\n" + strings.Repeat("=", 80) + "\n")
		for _, m := range e.modules {
			b.WriteString(m + "\n")
		}
		b.WriteString("(" + e.name + ")\n" + strings.Repeat("-", 80) + "\n\n" + e.text + "\n")
	}
	return []byte(b.String()), nil
}

// parentModule returns the directory of the main module of the repository that holds the module module from the
// directory dir, or "". A module taken from the network has the licence of the repository inside it (Go adds it), a
// module on the disk only one directory up.
func parentModule(module, dir string) string {
	for strings.Count(module, "/") > 2 { // host/owner/repository
		module, dir = path.Dir(module), filepath.Dir(dir)
		src, err := os.ReadFile(filepath.Join(dir, "go.mod"))
		if err == nil && slices.Contains(strings.Fields(string(src)), module) && strings.HasPrefix(strings.TrimSpace(string(src)), "module") {
			return dir
		}
	}
	return ""
}

// Licenses is the function Licenses for the program being compiled, with its libraries.
func (c *Compiler) Licenses() ([]byte, error) {
	return Licenses(c.work, []string{"GOWORK=off"}, "-mod=mod")
}
