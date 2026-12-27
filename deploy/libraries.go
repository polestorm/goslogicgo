package deploy

import (
	"errors"
	"fmt"
	"io/fs"
	"strings"

	"github.com/polestorm/goslogicgo/library"
)

// LibrariesFile is the name of the file of a package that records the libraries the program was built with, one
// on a line: its name and its version. The author does not write it.
const LibrariesFile = "libraries.txt"

const librariesHeading = "# written by build: the libraries this package was checked with; slrun runs it only with the same versions\n"

func libraries(used []*library.Entry) []byte {
	if len(used) == 0 {
		return nil
	}
	text := librariesHeading
	for _, l := range used {
		text += l.Name + " " + l.Version + "\n"
	}
	return []byte(text)
}

// CheckLibraries compares the libraries a program uses (check.Loaded.Libraries) with those its package was built
// with. A directory without LibrariesFile is not a package, and nothing is compared. The error has the code
// CodeLibraries and names every difference.
func CheckLibraries(dir fs.FS, used []*library.Entry) error {
	src, err := fs.ReadFile(dir, LibrariesFile)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return &Error{CodeLibraries, err.Error()}
	}
	packed := map[string]string{}
	for i, line := range strings.Split(string(src), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		f := strings.Fields(line)
		if len(f) != 2 {
			return &Error{CodeLibraries, fmt.Sprintf("%s:%d: a line holds the name and the version of a library; build the package again", LibrariesFile, i+1)}
		}
		packed[f[0]] = f[1]
	}
	var wrong []string
	for _, l := range used {
		switch was, ok := packed[l.Name]; {
		case !ok:
			wrong = append(wrong, fmt.Sprintf("library %s: the package was built without it", l.Name))
		case was != l.Version:
			wrong = append(wrong, fmt.Sprintf("library %s: the package was built with %s, this slrun has %s", l.Name, was, l.Version))
		}
	}
	if len(wrong) == 0 {
		return nil
	}
	return &Error{CodeLibraries, strings.Join(wrong, "; ") + "; build the package again"}
}
