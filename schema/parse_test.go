package schema

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/polestorm/goslogicgo/syntax"
)

func codes(errs []*syntax.Error) string {
	var c []string
	for _, e := range errs {
		c = append(c, strings.TrimPrefix(e.Code, "schema."))
	}
	return strings.Join(c, " ")
}

// TestExamples: każdy plik schematu z examples/ czyta się bez błędu.
// REQ: SCH-001
func TestExamples(t *testing.T) {
	files, _ := filepath.Glob("../examples/*/schema.sql")
	if len(files) == 0 {
		t.Fatal("no schema files found")
	}
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		s, errs := Parse(src, Options{})
		for _, e := range errs {
			t.Errorf("%s:%v", f, e)
		}
		if s.Dialect != "sqlite" || len(s.Tables) == 0 {
			t.Errorf("%s: dialect %q, %d tables", f, s.Dialect, len(s.Tables))
		}
	}
}

// TestModel: model oddaje typy, klucze, wartości domyślne, klucze obce i typ rodzimy.
// REQ: SCH-002, SCH-006
func TestModel(t *testing.T) {
	s, errs := Parse([]byte(`-- komentarz SQL
schema for MySQL;
/* komentarz blokowy */
create table Categories (Id integer primary key auto, Name varchar(50) not null unique);
create table Products (
    Id        int primary key auto,
    Name      text not null default 'it''s',
    Price     decimal(12,2) default -1.50,
    Rate      numeric(5),
    Active    boolean not null default true,
    Withdrawn date native varchar(10),
    Changed   timestamp default current_timestamp,
    CategoryId int references Categories,
    OtherId   int null,
    foreign key (OtherId) references Categories (Id) on delete set null,
    unique (Name, CategoryId)
);
create table Counters (Series text, Period int, Value int not null, primary key (Series, Period));
create table "Order" (Id int primary key, "Group" text, "From" int references "Order" ("Id"), unique ("Group"));
`), Options{})
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	if s.Dialect != "mysql" || len(s.Tables) != 4 {
		t.Fatalf("dialect %q, %d tables", s.Dialect, len(s.Tables))
	}
	if o := s.Table("Order"); o == nil || !o.Name.Quoted || o.Column("Group") == nil || o.Column("From").References.Table.Text != "Order" {
		t.Errorf("the table with quoted names: %+v", o)
	}
	p := s.Table("PRODUCTS")
	if p == nil || len(p.Columns) != 9 || len(p.PrimaryKey) != 1 || p.PrimaryKey[0].Name.Text != "Id" || !p.PrimaryKey[0].Auto {
		t.Fatalf("products: %+v", p)
	}
	check := func(name string, ok bool) {
		if !ok {
			t.Errorf("column %s: %+v", name, p.Column(name))
		}
	}
	c := p.Column("name")
	check("Name", c.Type.Kind == Text && c.NotNull && c.Default.Kind == "text" && c.Default.Text == "it's")
	c = p.Column("Price")
	check("Price", c.Type == Type{Kind: Decimal, Precision: 12, Scale: 2} && !c.NotNull && c.Default.Text == "-1.50")
	c = p.Column("Rate")
	check("Rate", c.Type == Type{Kind: Decimal, Precision: 5})
	c = p.Column("Active")
	check("Active", c.Type.Kind == Bool && c.NotNull && c.Default.Text == "true")
	c = p.Column("Withdrawn")
	check("Withdrawn", c.Type.Kind == Date && c.Native == "varchar(10)")
	c = p.Column("Changed")
	check("Changed", c.Type.Kind == DateTime && c.Default.Kind == "function")
	c = p.Column("CategoryId")
	check("CategoryId", c.References.Table.Text == "Categories" && c.References.Column.Text == "")
	c = p.Column("OtherId")
	check("OtherId", c.References != nil && c.References.Column.Text == "Id" && c.References.OnDelete == "set null")
	if len(p.Unique) != 1 || len(p.Unique[0]) != 2 {
		t.Errorf("unique: %+v", p.Unique)
	}
	if cat := s.Table("Categories").Column("Name"); cat.Type.MaxLength != 50 || !cat.Unique {
		t.Errorf("varchar: %+v", cat)
	}
	k := s.Table("Counters")
	if len(k.PrimaryKey) != 2 || k.PrimaryKey[0].Name.Text != "Series" || k.PrimaryKey[1].Name.Text != "Period" ||
		!k.PrimaryKey[0].NotNull {
		t.Errorf("composite key: %+v", k.PrimaryKey)
	}
}

const head = "schema for sqlite;\n"

// TestErrors: każda pomyłka daje jeden błąd ze stałym kodem; błąd w kolumnie nie psuje następnych.
// REQ: SCH-003, SCH-004
func TestErrors(t *testing.T) {
	cases := []struct{ name, src, want string }{
		{"empty file", "", "no-dialect"},
		{"no dialect", "create table T (Id int);", "no-dialect"},
		{"unknown dialect", "schema for oracle;", "unknown-dialect"},
		{"dialect twice", head + "schema for mysql;", "unexpected"},
		{"unknown type", head + "create table T (Id int, A float, B text);", "unknown-type"},
		{"decimal without scale", head + "create table T (A decimal);", "decimal"},
		{"decimal scale over precision", head + "create table T (A decimal(2,5));", "decimal"},
		{"size on int", head + "create table T (A int(11));", "unexpected"},
		{"duplicate table", head + "create table T (A int); create table t (B int);", "duplicate"},
		{"duplicate column", head + "create table T (A int, a text);", "duplicate"},
		{"two primary keys", head + "create table T (A int primary key, B int primary key);", "primary-key"},
		{"key twice", head + "create table T (A int primary key, B int, primary key (B));", "primary-key"},
		{"key of unknown column", head + "create table T (A int, primary key (X));", "primary-key"},
		{"auto without key", head + "create table T (A int auto);", "auto"},
		{"auto on text", head + "create table T (A text primary key auto);", "auto"},
		{"auto in composite key", head + "create table T (A int auto, B int, primary key (A, B));", "auto"},
		{"unknown table", head + "create table T (A int references U (Id));", "unknown-reference"},
		{"unknown column", head + "create table U (Id int primary key); create table T (A int references U (X));", "unknown-reference"},
		{"reference without key", head + "create table U (Id int); create table T (A int references U);", "unknown-reference"},
		{"forward reference", head + "create table T (A int references U); create table U (Id int primary key);", ""},
		{"engine word for auto", head + "create table T (Id int primary key auto_increment);", "unsupported"},
		{"check", head + "create table T (A int check (A > 0));", "unsupported"},
		{"on delete", head + "create table U (Id int primary key); create table T (A int references U on delete cascade, B int references U (Id) on delete set null, C int references U on delete restrict);", ""},
		{"on update", head + "create table U (Id int primary key); create table T (A int references U on update cascade);", "unsupported"},
		{"on delete what", head + "create table U (Id int primary key); create table T (A int references U on delete nothing);", "unexpected"},
		{"set null on not null", head + "create table U (Id int primary key); create table T (A int references U on delete set null not null);", "on-delete"},
		{"create index", head + "create index I on T (A);", "unsupported"},
		{"insert", head + "insert into T values (1);", "unsupported"},
		{"double quotes", head + "create table T (A text default \"x\");", "unexpected"},
		{"missing comma", head + "create table T (A int B text);", "unexpected"},
		{"missing semicolon", head + "create table T (A int) create table U (B int);", "unexpected"},
		{"error per column", head + "create table T (A float, B int, C money, D text);", "unknown-type unknown-type"},
		{"error per statement", head + "create table T (A int; create table U (B float); create table V (C int);", "unexpected unknown-type"},
		{"lexer error", head + "create table T (A int # );", "syntax.bad-char"},
	}
	for _, c := range cases {
		s, errs := Parse([]byte(c.src), Options{})
		if got := codes(errs); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
			for _, e := range errs {
				t.Logf("  %v", e)
			}
		}
		if s == nil {
			t.Errorf("%s: nil schema", c.name)
		}
	}
	s, _ := Parse([]byte(head+"create table T (A float, B int, C money, D text);"), Options{})
	if tab := s.Table("T"); tab == nil || len(tab.Columns) != 2 || tab.Column("D") == nil {
		t.Errorf("columns after an error are lost: %+v", tab)
	}
}

// TestErrorLimit: po limicie błędów czytanie się kończy, a ostatni wpis mówi o limicie.
// REQ: SCH-005
func TestErrorLimit(t *testing.T) {
	src := head + strings.Repeat("create index I on T (A);\n", 50)
	for _, c := range []struct{ max, want int }{{0, syntax.DefaultMaxErrors}, {3, 3}, {200, 50}} {
		_, errs := Parse([]byte(src), Options{MaxErrors: c.max})
		n := len(errs)
		limited := n > 0 && errs[n-1].Code == syntax.ErrTooManyErrors
		if limited {
			n--
		}
		if n != c.want || limited != (c.want < 50) {
			t.Errorf("max %d: %d errors, limit note %v", c.max, n, limited)
		}
	}
}

// TestTruncated: każdy początek każdego schematu z przykładów czyta się bez paniki i dwa razy tak samo.
// REQ: SAFE-003, DET-001
func TestTruncated(t *testing.T) {
	files, _ := filepath.Glob("../examples/*/schema.sql")
	for _, f := range files {
		src, _ := os.ReadFile(f)
		for i := 0; i <= len(src); i += 3 {
			_, a := Parse(src[:i], Options{})
			_, b := Parse(src[:i], Options{})
			if codes(a) != codes(b) {
				t.Fatalf("%s[:%d]: two runs differ", f, i)
			}
		}
	}
}

// FuzzParse: dowolne wejście kończy się schematem i listą błędów w granicach limitu.
// REQ: SAFE-003
func FuzzParse(f *testing.F) {
	files, _ := filepath.Glob("../examples/*/schema.sql")
	for _, name := range files {
		if src, err := os.ReadFile(name); err == nil {
			f.Add(src)
		}
	}
	f.Fuzz(func(t *testing.T, src []byte) {
		s, errs := Parse(src, Options{})
		if s == nil || len(errs) > syntax.DefaultMaxErrors+1 {
			t.Fatalf("schema %v, %d errors", s, len(errs))
		}
		for _, e := range errs {
			if e.Code == "" || e.Msg == "" || e.Pos.Line < 1 || e.Pos.Col < 1 {
				t.Fatalf("incomplete error %+v", e)
			}
		}
	})
}
