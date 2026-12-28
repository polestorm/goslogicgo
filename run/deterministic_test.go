package run

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/polestorm/goslogicgo/check"
	"github.com/polestorm/goslogicgo/sqltext"
)

// TestDeterministic: dziesięć przebiegów daje te same problemy, zdarzenia okien i teksty zapytań, także dla
// programu z błędami (ADR 0002, K9).
//
// REQ: DET-002
func TestDeterministic(t *testing.T) {
	dirs, _ := filepath.Glob("../examples/*")
	queries := 0
	for _, dir := range dirs {
		if info, err := os.Stat(dir); err != nil || !info.IsDir() {
			continue
		}
		broken := fstest.MapFS{}
		files, _ := filepath.Glob(filepath.Join(dir, "*.*"))
		for _, f := range files {
			if !strings.HasSuffix(f, ".slogic") && !strings.HasSuffix(f, ".sql") && !strings.HasSuffix(f, ".sform.xml") {
				continue
			}
			src, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			text := string(src)
			if strings.HasSuffix(f, ".slogic") {
				text = strings.NewReplacer("Name", "Nmae", "isEmpty", "isEmpyt").Replace(text)
			}
			broken[filepath.Base(f)] = &fstest.MapFile{Data: []byte(text)}
		}
		for name, fsys := range map[string]func() (*check.Loaded, []check.Problem, error){
			"program": func() (*check.Loaded, []check.Problem, error) { return check.Load(os.DirFS(dir), check.Options{}) },
			"broken":  func() (*check.Loaded, []check.Problem, error) { return check.Load(broken, check.Options{}) },
		} {
			first := ""
			for i := range 10 {
				loaded, problems, err := fsys()
				if err != nil {
					t.Fatal(err)
				}
				var texts []string
				m := New(loaded, Options{})
				for _, u := range loaded.Units {
					texts = append(texts, fmt.Sprint(u.Name, m.Listens(u.Name)))
				}
				var sql []string
				for q, columns := range loaded.Columns {
					for _, d := range []sqltext.Dialect{sqltext.SQLite, sqltext.MySQL, sqltext.PostgreSQL} {
						text, err := sqltext.Render(q, d, loaded.Schema)
						sql = append(sql, fmt.Sprintf("%v %d %s %d %v %v", q.Pos, d, text.SQL, len(text.Params), err, columns))
						queries++
					}
				}
				slices.Sort(sql) // Columns to mapa, więc kolejność nadaje test
				got := fmt.Sprint(problems, texts, sql)
				if i == 0 {
					first = got
				} else if got != first {
					t.Fatalf("%s %s: run %d differs from the first", dir, name, i+1)
				}
			}
		}
	}
	if queries < 100 {
		t.Errorf("only %d texts of queries compared", queries)
	}
}
