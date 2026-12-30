package project

import (
	"io/fs"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// prefixRow is a row of the table of prefixes in requirements/README.md, e.g. "| `SCH` | `schema.md` | ...".
var prefixRow = regexp.MustCompile("^\\| `([A-Z]{2,5})` \\|")

// anyID is everything that looks like the identifier of a requirement; in a "REQ:" line every such word must be
// defined, also when its prefix is not in the table.
var anyID = regexp.MustCompile(`\b[A-Z]{2,5}-\d{3}\b`)

// TestRequirementsCovered: every accepted requirement from requirements/ has a test, and every "REQ:" reference points to
// an existing requirement (accepted or draft). A line "Status: draft" or "Status: accepted" applies to the tables below
// it, up to the next such line (requirements/README.md). Taken over from gozipgo.
// REQ: API-001
func TestRequirementsCovered(t *testing.T) {
	prefixes := map[string]bool{}
	for _, line := range strings.Split(readFile(t, "requirements/README.md"), "\n") {
		if m := prefixRow.FindStringSubmatch(line); m != nil {
			prefixes[m[1]] = true
		}
	}
	if len(prefixes) == 0 {
		t.Fatal("no prefixes in requirements/README.md")
	}

	accepted := map[string]bool{} // identifier → whether accepted
	withdrawn := map[string]bool{}
	docs, _ := filepath.Glob("requirements/*.md")
	for _, doc := range docs {
		if filepath.Base(doc) == "README.md" {
			continue
		}
		status := ""
		for _, line := range strings.Split(readFile(t, doc), "\n") {
			if s, ok := strings.CutPrefix(line, "Status: "); ok {
				status = strings.TrimSpace(s)
				if status != "draft" && status != "accepted" && status != "withdrawn" {
					t.Errorf("%s: unknown status %q", doc, status)
				}
				continue
			}
			id := anyID.FindString(line)
			if id == "" || !strings.HasPrefix(line, "| "+id+" |") {
				continue
			}
			if !prefixes[id[:strings.IndexByte(id, '-')]] {
				t.Errorf("%s: %s has a prefix that is not in requirements/README.md", doc, id)
			}
			if status == "" {
				t.Errorf("%s: %s is defined before any Status line", doc, id)
			}
			if _, dup := accepted[id]; dup {
				t.Errorf("requirement %s is defined twice", id)
			}
			accepted[id] = status == "accepted"
			withdrawn[id] = status == "withdrawn"
		}
	}

	var sources []string
	filepath.WalkDir(".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if p == "out" || (strings.HasPrefix(d.Name(), ".") && p != ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(p, "_test.go") {
			sources = append(sources, p)
		}
		return nil
	})
	used := map[string]bool{}
	for _, f := range sources {
		for _, line := range strings.Split(readFile(t, f), "\n") {
			i := strings.Index(line, "REQ:")
			// in this file only a comment is a reference, not a literal in the code of the test
			if i < 0 || filepath.Base(f) == "requirements_test.go" && !strings.Contains(line, "// REQ:") {
				continue
			}
			for _, id := range anyID.FindAllString(line[i:], -1) {
				used[id] = true
				if _, ok := accepted[id]; !ok {
					t.Errorf("%s refers to unknown requirement %s", f, id)
				}
				if withdrawn[id] {
					t.Errorf("%s refers to withdrawn requirement %s", f, id)
				}
			}
		}
	}
	var ids []string
	for id := range accepted {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	nAccepted, nDraft := 0, 0
	for _, id := range ids {
		if withdrawn[id] {
			continue
		}
		if !accepted[id] {
			nDraft++
			continue
		}
		nAccepted++
		if !used[id] {
			t.Errorf("accepted requirement %s has no test", id)
		}
	}
	t.Logf("requirements: %d accepted, %d draft; %d referenced by tests", nAccepted, nDraft, len(used))
}
