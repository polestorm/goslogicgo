package sqlimport

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/polestorm/goslogicgo/schema"
)

// read converts a script and checks that the result is a correct slogic schema file.
func read(t *testing.T, src []byte, dialect string) (*Result, *schema.Schema, string) {
	t.Helper()
	res := Convert(src, dialect)
	text := res.Schema("sqlite", "a test")
	parsed, problems := schema.Parse([]byte(text), schema.Options{})
	for _, p := range problems {
		t.Errorf("the schema written from the script has a problem: %v", p)
	}
	if t.Failed() {
		t.Logf("schema:\n%s", text)
	}
	return res, parsed, text
}

// The same Chinook schema in three dialects of SQL gives the same tables, keys and relations.
//
// REQ: IMP-001, IMP-002
func TestChinook(t *testing.T) {
	for _, dialect := range Dialects {
		t.Run(dialect, func(t *testing.T) {
			src, err := os.ReadFile(filepath.Join("testdata", "chinook", dialect+".sql"))
			if err != nil {
				t.Fatal(err)
			}
			if got := Detect(src); got != dialect {
				t.Errorf("detected %q", got)
			}
			_, parsed, text := read(t, src, "")
			if len(parsed.Tables) != 11 {
				t.Fatalf("%d tables, want 11\n%s", len(parsed.Tables), text)
			}
			track := parsed.Table("Track")
			if track == nil || len(track.Columns) != 9 || len(track.PrimaryKey) != 1 || track.PrimaryKey[0].Name.Text != "TrackId" {
				t.Fatalf("Track: %+v", track)
			}
			for column, target := range map[string]string{"AlbumId": "Album", "GenreId": "Genre", "MediaTypeId": "MediaType"} {
				if c := track.Column(column); c == nil || c.References == nil || c.References.Table.Text != target {
					t.Errorf("Track.%s does not point to %s", column, target)
				}
			}
			if c := track.Column("UnitPrice"); c == nil || c.Type.Kind != schema.Decimal || c.Type.Precision != 10 || c.Type.Scale != 2 || !c.NotNull {
				t.Errorf("Track.UnitPrice: %+v", c)
			}
			if c := track.Column("Name"); c == nil || c.Type.Kind != schema.Text || c.Type.MaxLength != 200 {
				t.Errorf("Track.Name: %+v", c)
			}
			if c := parsed.Table("Employee").Column("BirthDate"); c == nil || c.Type.Kind != schema.DateTime {
				t.Errorf("Employee.BirthDate: %+v", c)
			}
			if link := parsed.Table("PlaylistTrack"); link == nil || len(link.PrimaryKey) != 2 {
				t.Errorf("PlaylistTrack has no key of two columns: %+v", link)
			}
			if c := parsed.Table("Employee").Column("ReportsTo"); c == nil || c.References == nil || c.References.Table.Text != "Employee" {
				t.Errorf("Employee.ReportsTo does not point to Employee")
			}
			// the database gives an INTEGER key in SQLite; in the other dialects the script does not say so
			// indexes of foreign keys: one for each of the eleven keys
			if len(parsed.Indexes) != 11 {
				t.Errorf("%d indexes, want 11", len(parsed.Indexes))
			}
			if auto := parsed.Table("Album").Column("AlbumId").Auto; auto != (dialect == "sqlite") {
				t.Errorf("Album.AlbumId auto = %v", auto)
			}
		})
	}
}

// The notation given by the tools that dump databases: pg_dump, mysqldump and .dump of sqlite3.
//
// REQ: IMP-001, IMP-004
func TestDumps(t *testing.T) {
	cases := map[string]string{
		"postgresql": `
SET search_path = public, pg_catalog;
CREATE TABLE public.customer (
    customer_id integer NOT NULL,
    first_name character varying(45) NOT NULL,
    active boolean DEFAULT true NOT NULL,
    balance numeric(12,2) DEFAULT 0.00,
    note text DEFAULT 'n/a'::text,
    created timestamp without time zone DEFAULT now() NOT NULL,
    born date,
    picture bytea,
    tags text[]
);
CREATE SEQUENCE public.customer_customer_id_seq START WITH 1;
ALTER TABLE ONLY public.customer ALTER COLUMN customer_id SET DEFAULT nextval('public.customer_customer_id_seq'::regclass);
CREATE TABLE public."order" (
    id serial PRIMARY KEY,
    customer_id integer NOT NULL,
    total double precision
);
COPY public.customer (customer_id, first_name) FROM stdin;
\.
ALTER TABLE ONLY public.customer ADD CONSTRAINT customer_pkey PRIMARY KEY (customer_id);
ALTER TABLE ONLY public."order" ADD CONSTRAINT order_customer_fkey FOREIGN KEY (customer_id) REFERENCES public.customer(customer_id) ON UPDATE CASCADE ON DELETE RESTRICT;
CREATE FUNCTION f() RETURNS trigger AS $$ begin; return new; end; $$ LANGUAGE plpgsql;
`,
		"mysql": "" +
			"/*!40101 SET NAMES utf8 */;\n" +
			"DROP TABLE IF EXISTS `customer`;\n" +
			"CREATE TABLE `customer` (\n" +
			"  `customer_id` smallint(5) unsigned NOT NULL AUTO_INCREMENT,\n" +
			"  `first_name` varchar(45) COLLATE utf8mb4_unicode_ci NOT NULL COMMENT 'the name, with a comma',\n" +
			"  `active` tinyint(1) NOT NULL DEFAULT '1',\n" +
			"  `balance` decimal(12,2) DEFAULT '0.00',\n" +
			"  `note` text,\n" +
			"  `created` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,\n" +
			"  `born` date DEFAULT NULL,\n" +
			"  `picture` blob,\n" +
			"  `tags` enum('a','b') DEFAULT 'a',\n" +
			"  PRIMARY KEY (`customer_id`),\n" +
			"  KEY `idx_name` (`first_name`(10)),\n" +
			"  UNIQUE KEY `uq` (`first_name`,`born`)\n" +
			") ENGINE=InnoDB AUTO_INCREMENT=600 DEFAULT CHARSET=utf8mb4;\n" +
			"CREATE TABLE `order` (\n" +
			"  `id` int NOT NULL AUTO_INCREMENT,\n" +
			"  `customer_id` smallint unsigned NOT NULL,\n" +
			"  `total` double DEFAULT NULL,\n" +
			"  PRIMARY KEY (`id`),\n" +
			"  CONSTRAINT `fk` FOREIGN KEY (`customer_id`) REFERENCES `customer` (`customer_id`) ON DELETE RESTRICT ON UPDATE CASCADE\n" +
			") ENGINE=InnoDB;\n" +
			"INSERT INTO `customer` VALUES (1,'It\\'s; me',1,0.00,NULL,'2020-01-01',NULL,NULL,'a');\n",
		"sqlite": `
PRAGMA foreign_keys=OFF;
BEGIN TRANSACTION;
CREATE TABLE IF NOT EXISTS "customer" (
    customer_id INTEGER PRIMARY KEY AUTOINCREMENT,
    first_name VARCHAR(45) NOT NULL,
    active BOOLEAN NOT NULL DEFAULT 1,
    balance NUMERIC(12,2) DEFAULT 0.00,
    note,
    created DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    born DATE,
    picture BLOB,
    tags TEXT CHECK (tags in ('a', 'b')),
    CONSTRAINT positive CHECK (balance >= 0 AND customer_id <> 7),
    CHECK (length(first_name) > 1)
);
CREATE TABLE "order" (
    id INTEGER PRIMARY KEY,
    customer_id INTEGER NOT NULL REFERENCES customer(customer_id) ON DELETE RESTRICT,
    total REAL
);
INSERT INTO customer VALUES(1,'It''s; me',1,0,NULL,'2020-01-01',NULL,NULL,'a');
CREATE INDEX idx ON customer(first_name);
COMMIT;
`,
	}
	for dialect, src := range cases {
		t.Run(dialect, func(t *testing.T) {
			if got := Detect([]byte(src)); got != dialect {
				t.Errorf("detected %q", got)
			}
			res, parsed, text := read(t, []byte(src), "")
			customer, order := parsed.Table("Customer"), parsed.Table("Order")
			if customer == nil || order == nil || len(parsed.Tables) != 2 {
				t.Fatalf("tables:\n%s", text)
			}
			if len(customer.Columns) != 8 || customer.Column("Picture") != nil {
				t.Errorf("Customer has %d columns, want 8 without the binary one\n%s", len(customer.Columns), text)
			}
			id := customer.Column("CustomerId")
			if id == nil || !id.PrimaryKey || !id.Auto {
				t.Errorf("Customer.CustomerId is not a key given by the database\n%s", text)
			}
			for name, kind := range map[string]schema.Kind{"FirstName": schema.Text, "Active": schema.Bool, "Balance": schema.Decimal,
				"Note": schema.Text, "Created": schema.DateTime, "Born": schema.Date, "Tags": schema.Text} {
				if c := customer.Column(name); c == nil || c.Type.Kind != kind {
					t.Errorf("Customer.%s: %+v, want %v", name, c, kind)
				}
			}
			if c := customer.Column("Active"); c == nil || c.Default == nil || c.Default.Text != "true" || !c.NotNull {
				t.Errorf("Customer.Active default: %+v", c)
			}
			if c := customer.Column("Created"); c == nil || c.Default == nil || c.Default.Text != "current_timestamp" {
				t.Errorf("Customer.Created default: %+v", c)
			}
			if c := order.Column("CustomerId"); c == nil || c.References == nil || c.References.Table.Text != "Customer" || c.References.OnDelete != "restrict" {
				t.Errorf("Order.CustomerId: %+v", c)
			}
			if c := order.Column("Id"); c == nil || !c.Auto {
				t.Errorf("Order.Id is not given by the database")
			}
			if dialect == "sqlite" {
				// two simple conditions stay (with slogic names), a condition with a function is left out with a remark; the index stays too
				if len(customer.Checks) != 2 || customer.Checks[1].Name.Text != "Positive" || len(parsed.Indexes) != 1 {
					t.Errorf("%d checks, %d indexes\n%s", len(customer.Checks), len(parsed.Indexes), text)
				}
				skipped := false
				for _, n := range res.Notes {
					skipped = skipped || strings.Contains(n.Text, "length")
				}
				if !skipped {
					t.Errorf("no note about the check with a function: %+v", res.Notes)
				}
			}
			if res.Inserts != 1 {
				t.Errorf("%d inserts counted, want 1", res.Inserts)
			}
			binary := false
			for _, n := range res.Notes {
				binary = binary || strings.Contains(n.Text, "binary column")
			}
			if !binary {
				t.Errorf("no note about the skipped binary column: %+v", res.Notes)
			}
		})
	}
}

// A name from the script becomes a slogic name: words with a capital letter, without characters other than letters and digits.
//
// REQ: IMP-003
func TestNames(t *testing.T) {
	for in, want := range map[string]string{"album": "Album", "first_name": "FirstName", "AlbumId": "AlbumId", "ORDER_LINES": "OrderLines",
		"order lines": "OrderLines", "2fa": "N2Fa", "zażółć": "Za", "mediaType": "MediaType", "ID": "ID", "x-y": "XY"} {
		if got := pascal(in); got != want {
			t.Errorf("pascal(%q) = %q, want %q", in, got, want)
		}
	}
}

// Sakila has views, triggers, functions, procedures, enumerated types and partitions next to its tables: the reader takes
// only the tables, and the result is a correct schema. A temporary table from the body of a procedure is not a table of
// the database.
//
// REQ: IMP-002, IMP-004
func TestSakila(t *testing.T) {
	// PostgreSQL: 15 tables; six partitions of the table payment have no columns of their own (inherits), so they are not
	// tables of the schema
	for dialect, want := range map[string]int{"sqlite": 16, "mysql": 16, "postgresql": 15} {
		t.Run(dialect, func(t *testing.T) {
			src, err := os.ReadFile(filepath.Join("testdata", "sakila", dialect+".sql"))
			if err != nil {
				t.Fatal(err)
			}
			_, parsed, text := read(t, src, dialect)
			if len(parsed.Tables) != want {
				t.Errorf("%d tables, want %d", len(parsed.Tables), want)
			}
			film, actor, link := parsed.Table("Film"), parsed.Table("Actor"), parsed.Table("FilmActor")
			if film == nil || actor == nil || link == nil || parsed.Table("TmpCustomer") != nil {
				t.Fatalf("tables:\n%s", text)
			}
			if c := film.Column("LanguageId"); c == nil || c.References == nil || c.References.Table.Text != "Language" {
				t.Errorf("Film.LanguageId does not point to Language")
			}
			if len(link.PrimaryKey) != 2 {
				t.Errorf("FilmActor has a key of %d columns, want 2", len(link.PrimaryKey))
			}
			if c := film.Column("Description"); c == nil || c.Type.Kind != schema.Text {
				t.Errorf("Film.Description: %+v", c)
			}
			if c := film.Column("RentalRate"); c == nil || c.Type.Kind != schema.Decimal || c.Type.Scale != 2 {
				t.Errorf("Film.RentalRate: %+v", c)
			}
			// the database gives the key in every dialect; in SQLite also when the INTEGER key stands separately under the columns
			if c := actor.Column("ActorId"); c == nil || !c.PrimaryKey || !c.Auto {
				t.Errorf("Actor.ActorId: %+v", c)
			}
			// the column of the full-text search and indexes other than plain ones do not enter the schema
			if film.Column("Fulltext") != nil {
				t.Errorf("Film has the search column")
			}
			for _, ix := range parsed.Indexes {
				if name := strings.ToLower(ix.Name.Text); strings.Contains(name, "fulltext") || name == "idxtitledescription" {
					t.Errorf("the index %s is in the schema", ix.Name.Text)
				}
			}
			// unique on one column stands at the column
			if c := parsed.Table("Store").Column("ManagerStaffId"); dialect == "mysql" && (c == nil || !c.Unique) {
				t.Errorf("Store.ManagerStaffId: %+v", c)
			}
		})
	}
}

// A dollar-quoted string from PostgreSQL reaches the condition with its content; one that is not closed does not give a
// condition with an empty string.
//
// REQ: IMP-002
func TestDollarQuotedCheck(t *testing.T) {
	_, parsed, text := read(t, []byte("CREATE TABLE t (id integer PRIMARY KEY, state text CHECK (state = $$active$$), kind text CHECK (kind = $k$a'b$k$));\n"), "postgresql")
	if table := parsed.Table("T"); table == nil || len(table.Checks) != 2 || !strings.Contains(text, "'active'") || !strings.Contains(text, "'a''b'") {
		t.Errorf("the text in dollars is lost:\n%s", text)
	}
}

// The name of a column in quotes reaches the check condition, also when it is a word of SQL; a doubled quote is a part of
// the name, not its end.
//
// REQ: IMP-002
func TestQuotedNamesInChecks(t *testing.T) {
	_, parsed, text := read(t, []byte("CREATE TABLE t (id integer PRIMARY KEY, \"order\" integer CHECK (\"order\" > 0));\n"), "postgresql")
	if table := parsed.Table("T"); table == nil || len(table.Checks) != 1 {
		t.Errorf("the check on a quoted column is lost:\n%s", text)
	}
	var names []string
	for _, statement := range scan("check (\"a\"\"b\" > 0 and `c``d` < 1 and [e] = 2)", "postgresql") {
		for _, tok := range statement {
			if tok.kind == 'q' {
				names = append(names, tok.text)
			}
		}
	}
	if strings.Join(names, "|") != "a\"b|c`d|e" {
		t.Errorf("quoted names: %q", names)
	}
}

// A doubled quote in the name of a column does not split it into a name and a type (gosqldiffgo v0.1.1).
//
// REQ: IMP-002
func TestDoubledQuoteInColumnName(t *testing.T) {
	_, parsed, text := read(t, []byte("CREATE TABLE t (id integer PRIMARY KEY, \"a\"\"b\" integer, after_it text);\n"), "postgresql")
	table := parsed.Table("T")
	if table == nil || len(table.Columns) != 3 {
		t.Fatalf("columns are lost:\n%s", text)
	}
	if kind := table.Columns[1].Type.Kind; kind != schema.Int {
		t.Errorf("the column with a doubled quote has the type %v:\n%s", kind, text)
	}
}

// TestDefaultLineBreak: a default value with a line break does not fit in a text of the schema, so the import skips
// it with a remark.
// REQ: IMP-001
func TestDefaultLineBreak(t *testing.T) {
	res := Convert([]byte("create table A (Id integer primary key, N text default 'a\nb', M text default 'c');"), "sqlite")
	text := res.Schema("sqlite", "a test")
	if strings.Contains(text, "'a") || !strings.Contains(text, "default 'c'") {
		t.Error(text)
	}
	for _, n := range res.Notes {
		if n.Column == "N" && strings.Contains(n.Text, `"a\nb" is skipped`) {
			return
		}
	}
	t.Errorf("no note: %+v", res.Notes)
}

// TestSizes: a precision, scale or length that the schema file does not accept becomes a type that holds
// the values, with a remark.
// REQ: IMP-002, IMP-004
func TestSizes(t *testing.T) {
	for _, c := range []struct{ native, want string }{
		{"numeric(12,2)", "decimal(12,2)"},
		{"numeric(12)", "decimal(12,0)"},
		{"numeric(0,0)", "decimal(18,4)"},
		{"numeric(0)", "decimal(18,4)"},
		{"numeric(2,4)", "decimal(4,4)"},
		{"numeric(5,-2)", "decimal(7,0)"},
		{"numeric(2000000,2)", "decimal(18,4)"},
		{"varchar(1000000)", "varchar(1000000)"},
		{"varchar(10485760)", "text"},
	} {
		r := &reader{res: &Result{}}
		col := &Column{Source: "A"}
		typ, size := typeWords(c.native)
		r.mapType(&Table{Source: "T"}, col, typ, size)
		if col.Type != c.want {
			t.Errorf("%s: %s, want %s", c.native, col.Type, c.want)
		}
		same := strings.TrimPrefix(c.native, "numeric") == strings.TrimPrefix(c.want, "decimal") || c.native == c.want || c.native == "numeric(12)"
		if same != (len(r.res.Notes) == 0) {
			t.Errorf("%s: notes %+v", c.native, r.res.Notes)
		}
		script := "create table T (Id integer primary key, A " + c.native + ");"
		text := Convert([]byte(script), "postgresql").Schema("sqlite", "a test")
		if _, problems := schema.Parse([]byte(text), schema.Options{}); len(problems) > 0 {
			t.Errorf("%s: %v\n%s", c.native, problems[0], text)
		}
	}
}

// TestDefaultNumbers: a default number in every SQL notation gives a schema that can be read; a notation outside the schema
// file disappears with a remark.
// REQ: IMP-001, IMP-002, IMP-004
func TestDefaultNumbers(t *testing.T) {
	for _, c := range []struct{ typ, sql, want string }{
		{"numeric(9,2)", "12", "12"},
		{"numeric(9,2)", "-0.50", "-0.50"},
		{"numeric(9,2)", "+1.5", "1.5"},
		{"numeric(9,2)", "0.", "0"},
		{"numeric(9,2)", ".5", "0.5"},
		{"numeric(9,2)", "-.5", "-0.5"},
		{"numeric(9,2)", "1e3", ""},
		{"boolean", "0.", "false"},
		{"boolean", "1", "true"},
	} {
		res := Convert([]byte("create table T (Id integer primary key, A "+c.typ+" default "+c.sql+");"), "sqlite")
		text := res.Schema("sqlite", "a test")
		if _, problems := schema.Parse([]byte(text), schema.Options{}); len(problems) > 0 {
			t.Errorf("%s: %v\n%s", c.sql, problems[0], text)
		}
		if got := res.Tables[0].Columns[1].Default; got != c.want {
			t.Errorf("%s: %q, want %q", c.sql, got, c.want)
		}
		if (c.want == "") != (len(res.Notes) > 0) {
			t.Errorf("%s: notes %+v", c.sql, res.Notes)
		}
	}
}

// TestCaseVariants: names that differ only in the case of letters outside ASCII are different for the reader of the script;
// keys, relations and indexes go to the right one of them.
// REQ: IMP-001, IMP-002
func TestCaseVariants(t *testing.T) {
	res := Convert([]byte(`create table "ż" ("ł" int primary key, "Ł" int not null);
create table "Ż" ("ł" int, "Ł" int primary key, b int references "Ż" ("Ł"), c int references "ż" ("ł"));
create index i on "Ż" ("ł");`), "postgresql")
	text := res.Schema("sqlite", "a test */ x")
	parsed, problems := schema.Parse([]byte(text), schema.Options{})
	if len(problems) > 0 || len(parsed.Tables) != 2 {
		t.Fatalf("%v\n%s", problems, text)
	}
	first, second := parsed.Tables[0], parsed.Tables[1]
	if len(first.PrimaryKey) != 1 || first.PrimaryKey[0] != first.Columns[0] || len(second.PrimaryKey) != 1 || second.PrimaryKey[0] != second.Columns[1] {
		t.Errorf("wrong keys:\n%s", text)
	}
	for i, want := range map[int]string{2: second.Name.Text, 3: first.Name.Text} {
		if ref := second.Columns[i].References; ref == nil || ref.Table.Text != want {
			t.Errorf("column %d does not point to %s:\n%s", i, want, text)
		}
	}
	if !strings.Contains(text, "on "+second.Name.Text+" ("+second.Columns[0].Name.Text+");") {
		t.Errorf("wrong index:\n%s", text)
	}
	res.Only([]string{second.Name.Text})
	text = res.Schema("sqlite", "a test")
	if _, problems := schema.Parse([]byte(text), schema.Options{}); len(problems) > 0 || len(res.Tables) != 1 || len(res.Indexes) != 1 {
		t.Errorf("Only: %v\n%s", problems, text)
	}
}
