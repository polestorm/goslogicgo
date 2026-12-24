package sqldb

import (
	"strings"
	"testing"

	"github.com/polestorm/gosqldiffgo/ddl"
)

// TestSplitMigration: plik zmian dzieli się na polecenia przy średnikach poza tekstem, nazwą i komentarzem;
// polecenie w komentarzu nie jest poleceniem, a „-- setting” i „-- check:” nadają rodzaj temu, co po nich.
// REQ: SQLDB-004
func TestSplitMigration(t *testing.T) {
	got := splitMigration(`-- slogic migration: x (sqlite), 2 changes
-- database state: a   schema: b

-- setting
PRAGMA foreign_keys=OFF;

-- change 1/2  id 1  class safe
ALTER TABLE "A;B" ADD COLUMN "C" TEXT DEFAULT 'x;''y'; /* a; b */
-- ALTER TABLE "A" DROP COLUMN "D";
UPDATE "A" SET "C" = 'z'
  -- why; not
  WHERE "C" IS NULL;

-- check: must give no rows
PRAGMA foreign_key_check;
`)
	want := []statement{
		{`PRAGMA foreign_keys=OFF`, ddl.Pragma, ""},
		{`ALTER TABLE "A;B" ADD COLUMN "C" TEXT DEFAULT 'x;''y'`, "", "1"},
		{"UPDATE \"A\" SET \"C\" = 'z'\n  \n  WHERE \"C\" IS NULL", "", "1"},
		{`PRAGMA foreign_key_check`, ddl.Verify, ""},
	}
	if len(got) != len(want) {
		t.Fatalf("%d statements: %q", len(got), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("statement %d: %q, want %q", i, got[i], want[i])
		}
	}
}

// TestReadMigration: plik zmian czyta się z powrotem do kroków; zmiana, której polecenia są komentarzem, jest
// wyłączona, a odkomentowana ma swoje polecenia.
// REQ: SQLDB-004
func TestReadMigration(t *testing.T) {
	d := &Difference{Engine: "sqlite", State: "a", Schema: "b", Steps: []Step{
		{ID: "aaa1111", Class: "safe", Title: "new column Pages in Books", Text: "safe change.column-add Books.Pages: integer", Reason: "rows get the default",
			SQL: []string{`ALTER TABLE "Books" ADD COLUMN "Pages" INTEGER`}},
		{ID: "bbb2222", Class: "destructive", Title: "column Shelf of Books is not in the schema", Text: "destructive change.column-drop Books.Shelf: text",
			Rename: "Books.Place", SQL: []string{`ALTER TABLE "Books" DROP COLUMN "Shelf"`}, Off: true},
	}}
	text := d.Migration("cards.db")
	got := ReadMigration(text)
	if len(got) != 2 {
		t.Fatalf("%d steps in:\n%s", len(got), text)
	}
	if s := got[0]; s.ID != "aaa1111" || s.Class != "safe" || s.Title != "new column Pages in Books" || s.Code != "change.column-add" ||
		s.Text != d.Steps[0].Text || s.Reason != "rows get the default" || s.Off || len(s.SQL) != 1 || s.SQL[0] != d.Steps[0].SQL[0] {
		t.Errorf("the first step: %+v", s)
	}
	if s := got[1]; s.ID != "bbb2222" || !s.Off || len(s.SQL) != 0 || s.Title != d.Steps[1].Title {
		t.Errorf("the second step: %+v", s)
	}
	on := ReadMigration(strings.Replace(text, "-- ALTER TABLE", "ALTER TABLE", 1))
	if s := on[1]; s.Off || len(s.SQL) != 1 || s.SQL[0] != d.Steps[1].SQL[0] {
		t.Errorf("the uncommented step: %+v", s)
	}
}

// TestSplitMigrationBackslash: w pliku zmian dla MySQL znak po ukośniku w tekście jest dosłowny, więc apostrof
// po nim nie kończy tekstu; w pliku dla innego silnika ukośnik jest zwykłym znakiem.
// REQ: SQLDB-004
func TestSplitMigrationBackslash(t *testing.T) {
	body := "UPDATE t SET a = 'x\\'; y' WHERE b = 1;\nUPDATE t SET a = 2;\n"
	if got := splitMigration("-- slogic migration: x (mysql), 1 changes\n" + body); len(got) != 2 || !strings.HasSuffix(got[0].sql, "WHERE b = 1") {
		t.Errorf("mysql: %d statements, want 2 with the first whole: %+v", len(got), got)
	}
	if got := splitMigration("-- slogic migration: x (postgresql), 1 changes\nUPDATE t SET a = 'x\\'; UPDATE t SET a = 2;\n"); len(got) != 2 {
		t.Errorf("postgresql: %d statements, want 2: %+v", len(got), got)
	}
}
