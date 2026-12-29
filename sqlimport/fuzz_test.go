package sqlimport

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/polestorm/goslogicgo/schema"
)

// FuzzConvert: z dowolnego skryptu powstaje plik schematu, który czyta się bez błędu, za każdym razem taki sam.
//
// REQ: IMP-001, SAFE-003
func FuzzConvert(f *testing.F) {
	for _, dialect := range Dialects {
		if src, err := os.ReadFile(filepath.Join("testdata", "chinook", dialect+".sql")); err == nil {
			f.Add(string(src[:min(len(src), 1200)]), dialect)
		}
	}
	f.Add("create table A (Id integer primary key autoincrement, N varchar(20) not null default 'x', D numeric(10,2) check (D > 0));\ncreate index I on A (N);\ncreate table B (A int references A (Id) on delete cascade, primary key (A));", "sqlite")
	f.Add("create table `order` (`a b` int unsigned auto_increment, k enum('x','y'), primary key (`a b`), key q (k)) engine=InnoDB;", "mysql")
	f.Add("create table A (Id integer primary key, B numeric(2,4) default .5, C numeric(5,-2) default 1e3, D text default 'it''s', E boolean default 0., F varchar(2000000), G date default current_date);", "postgresql")
	f.Add(`create table "ż" ("ł" int primary key, "Ł" int unique check ("Ł" > 0)); create table "Ż" ("ł" int references "ż" ("ł") on delete set null, "Ł" int, primary key ("Ł", "ł"), unique ("ł", "Ł")); create unique index "i" on "Ż" ("ł", "Ł");`, "postgresql")
	f.Fuzz(func(t *testing.T, src, dialect string) {
		known := dialect == ""
		for _, d := range Dialects {
			known = known || d == dialect
		}
		if !known {
			return
		}
		text := Convert([]byte(src), dialect).Schema("sqlite", "a test")
		if again := Convert([]byte(src), dialect).Schema("sqlite", "a test"); text != again {
			t.Fatalf("two runs differ:\n%s\n%s", text, again)
		}
		if _, problems := schema.Parse([]byte(text), schema.Options{}); len(problems) > 0 {
			t.Fatalf("%v\n%s", problems[0], text)
		}
	})
}
