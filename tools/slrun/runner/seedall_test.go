package runner

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"github.com/polestorm/goslogicgo/check"
	"github.com/polestorm/goslogicgo/sformbind"
	"github.com/polestorm/goslogicgo/tools/slrun/program"
)

// TestExampleSeeds: the seed.sql of every example can be read into a new database with its schema.
func TestExampleSeeds(t *testing.T) {
	seeds, err := filepath.Glob(filepath.Join("..", "..", "..", "examples", "*", "seed.sql"))
	if err != nil || len(seeds) == 0 {
		t.Fatalf("no seed files: %v", err)
	}
	for _, seed := range seeds {
		dir := filepath.Dir(seed)
		loaded, _, err := check.Load(os.DirFS(dir), check.Options{Forms: sformbind.Read})
		if err != nil {
			t.Fatal(err)
		}
		db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "e.db")+"?_pragma=foreign_keys(1)")
		if err != nil {
			t.Fatal(err)
		}
		if err := program.Create(db, dir, loaded); err != nil {
			t.Errorf("%s: %v", dir, err)
		}
		db.Close()
	}
}
