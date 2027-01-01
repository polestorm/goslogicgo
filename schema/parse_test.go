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

// TestExamples: every schema file of examples/ reads without an error.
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
		if s.Dialect == "" || len(s.Tables) == 0 {
			t.Errorf("%s: dialect %q, %d tables", f, s.Dialect, len(s.Tables))
		}
	}
}

// TestModel: the model holds types, keys, default values, foreign keys and the native type.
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

// TestErrors: every mistake gives one error with a stable code; an error in a column does not spoil the next ones.
// REQ: SCH-003, SCH-004
func TestErrors(t *testing.T) {
	cases := []struct{ name, src, want string }{
		{"empty file", "", "no-dialect"},
		{"no dialect", "create table T (Id int);", "no-dialect"},
		{"unknown dialect", "schema for oracle;", "unknown-dialect"},
		{"dialect twice", head + "schema for mysql;", "unexpected"},
		{"dialect in quotes", "schema for \"sqlite\";", "unexpected"},
		{"named column", head + "create table T (A int, constraint C unique int);", "unexpected"},
		{"not as a value", head + "create table T (A int, B int, check (A = not B));", "unsupported"},
		{"comment in a table named sql", head + "create table sql ( -- the key\n A int);", ""},
		{"unknown type", head + "create table T (Id int, A float, B text);", "unknown-type"},
		{"decimal without scale", head + "create table T (A decimal);", "decimal"},
		{"decimal scale over precision", head + "create table T (A decimal(2,5));", "decimal"},
		{"decimal too large", head + "create table T (A decimal(1000001, 2), B numeric(1000001));", "unexpected unexpected"},
		{"text too large", head + "create table T (A varchar(1000001), B int);", "unexpected"},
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
		{"check on a quoted column", head + "create table T (\"Order\" int check (\"Order\" > 0), \"Group\" text, check (\"Group\" <> 'x' and \"Order\" between 1 and 9));", ""},
		{"check with a function", head + "create table T (A text check (length(A) > 0));", "unsupported"},
		{"check with arithmetic", head + "create table T (A int, check (A + 1 > 0));", "unsupported"},
		{"check with null", head + "create table T (A int check (A <> null));", "unsupported"},
		{"check of a missing column", head + "create table T (A int, check (B > 0), C int);", "check"},
		{"constraint with nothing", head + "create table T (A int, constraint X, B int);", "unexpected"},
		{"on delete", head + "create table U (Id int primary key); create table T (A int references U on delete cascade, B int references U (Id) on delete set null, C int references U on delete restrict);", ""},
		{"on update", head + "create table U (Id int primary key); create table T (A int references U on update cascade);", "unsupported"},
		{"on delete what", head + "create table U (Id int primary key); create table T (A int references U on delete nothing);", "unexpected"},
		{"set null on not null", head + "create table U (Id int primary key); create table T (A int references U on delete set null not null);", "on-delete"},
		{"create view", head + "create view V as select 1;", "unsupported"},
		{"index before its table", head + "create index I on T (A);", "unknown-reference"},
		{"index of a missing column", head + "create table T (A int);\ncreate index I on T (B);", "unknown-reference"},
		{"index named twice", head + "create table T (A int);\ncreate index I on T (A);\ncreate unique index i on T (A);", "duplicate"},
		{"index with a condition", head + "create table T (A int);\ncreate index I on T (A) where A > 0;", "unsupported"},
		{"index with an order", head + "create table T (A int);\ncreate index I on T (A desc);", "unexpected"},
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

// TestErrorLimit: after the limit of errors reading stops, and the last entry tells about the limit.
// REQ: SCH-005
func TestErrorLimit(t *testing.T) {
	src := head + strings.Repeat("create view V;\n", 50)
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

// TestTruncated: every beginning of every schema of the examples reads without a panic and the same twice.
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

// FuzzParse: any input ends with a schema and a list of errors within the limit.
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

// TestChecksAndIndexes: the model holds the check conditions (of the table and of columns, with the name after
// constraint) and the indexes; the name of a constraint at a key is read and changes nothing.
// REQ: SCH-007
func TestChecksAndIndexes(t *testing.T) {
	s, errs := Parse([]byte(head+`create table Lines (
    Id       int constraint LinesKey primary key auto,
    OrderId  int not null constraint LinesOrder references Lines,
    Quantity decimal(12,3) not null check (Quantity > 0),
    State    text not null constraint LinesState check (State in ('new', 'sent') or State is null),
    Rate     int check (not (Rate not between 0 and 100)),
    Paid     bool,
    constraint LinesPair unique (OrderId, State),
    constraint LinesPaid check (Paid = true and Rate >= -1 or Quantity <> 2.5)
);
create index LinesByOrder on Lines (OrderId);
create unique index LinesByState on Lines (State, Rate);
`), Options{})
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	l := s.Table("Lines")
	if len(l.Columns) != 6 || len(l.PrimaryKey) != 1 || l.Column("OrderId").References == nil || len(l.Unique) != 1 {
		t.Fatalf("lines: %+v", l)
	}
	var got []string
	for _, c := range l.Checks {
		got = append(got, c.Name.Text+": "+condText(c.Cond))
	}
	want := []string{
		": (Quantity > 0)",
		"LinesState: ((State in new sent) or (State is null))",
		": (not (Rate not between 0 100))",
		"LinesPaid: (((Paid = true) and (Rate >= -1)) or (Quantity <> 2.5))",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("checks:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if len(s.Indexes) != 2 {
		t.Fatalf("indexes: %+v", s.Indexes)
	}
	a, b := s.Indexes[0], s.Indexes[1]
	if a.Name.Text != "LinesByOrder" || a.Table != l || a.Unique || len(a.Columns) != 1 || a.Columns[0] != l.Column("OrderId") {
		t.Errorf("first index: %+v", a)
	}
	if !b.Unique || len(b.Columns) != 2 || b.Columns[1] != l.Column("Rate") {
		t.Errorf("second index: %+v", b)
	}
}

// condText writes the condition with parentheses around every node, so that the test sees the shape of the tree.
func condText(c *Cond) string {
	switch c.Op {
	case "column":
		return c.Column.Text
	case "value":
		return c.Value.Text
	}
	var args []string
	for _, a := range c.Args {
		args = append(args, condText(a))
	}
	if len(args) == 1 && c.Op != "not" {
		return "(" + args[0] + " " + c.Op + ")"
	}
	if c.Op == "not" {
		return "(not " + args[0] + ")"
	}
	return "(" + args[0] + " " + c.Op + " " + strings.Join(args[1:], " ") + ")"
}

// TestDeepCheck: a very deeply nested condition is an error, not a stack overflow.
// REQ: SCH-007
func TestDeepCheck(t *testing.T) {
	src := head + "create table T (A int, check (" + strings.Repeat("(", 5000) + "A > 0" + strings.Repeat(")", 5000) + "));"
	if _, errs := Parse([]byte(src), Options{}); codes(errs) != "unsupported" {
		t.Errorf("got %q", codes(errs))
	}
}
