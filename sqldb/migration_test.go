package sqldb

import (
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
		{`PRAGMA foreign_keys=OFF`, ddl.Pragma},
		{`ALTER TABLE "A;B" ADD COLUMN "C" TEXT DEFAULT 'x;''y'`, ""},
		{"UPDATE \"A\" SET \"C\" = 'z'\n  \n  WHERE \"C\" IS NULL", ""},
		{`PRAGMA foreign_key_check`, ddl.Verify},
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
