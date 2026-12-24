package sqltext

import (
	"fmt"
	"strings"
	"testing"

	"github.com/polestorm/goslogicgo/schema"
	"github.com/polestorm/goslogicgo/syntax"
)

const testSchema = `schema for sqlite;
create table Customers (Id int primary key auto, Name text not null, City text, Born date);
create table Orders (Id int primary key auto, CustomerId int not null references Customers, Total decimal(12,2),
    Paid bool, Day date, Qty int);
`

// queries wyciąga zapytania z bloku skryptu, w kolejności zapisu.
func queries(t *testing.T, body string) []syntax.Query {
	t.Helper()
	tree, errs := syntax.Parse([]byte("function f($a: int, $t: text) {\n"+body+"\n}\n"), syntax.Options{})
	if len(errs) > 0 {
		t.Fatalf("%s: %v", body, errs[0])
	}
	var out []syntax.Query
	for _, s := range tree.Decls[0].(*syntax.FuncDecl).Body.Stmts {
		switch s := s.(type) {
		case *syntax.ExprStmt:
			out = append(out, s.X.(*syntax.SQLExpr).Query)
		case *syntax.LetStmt:
			out = append(out, s.Value.(*syntax.SQLExpr).Query)
		}
	}
	return out
}

func testModel(t *testing.T) *schema.Schema {
	t.Helper()
	s, errs := schema.Parse([]byte(testSchema), schema.Options{})
	if len(errs) > 0 {
		t.Fatal(errs[0])
	}
	return s
}

func render(t *testing.T, query string, d Dialect) Text {
	t.Helper()
	text, err := Render(queries(t, "let $x = sql("+query+");")[0], d, testModel(t))
	if err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	return text
}

// TestGolden: tekst zapytania dla każdego silnika jest stały; nazwy mają pisownię ze schematu.
// REQ: SQLT-001, SQLT-003
// TestRenderExact: parametr z liczbą dziesiętną jako tekstem dostaje rzutowanie na liczbę tam, gdzie nie jest
// zapisywany wprost do kolumny; SQLite go nie potrzebuje.
//
// REQ: SQLT-002
func TestRenderExact(t *testing.T) {
	// w miejscu na tekst wartość zostaje tekstem
	q := queries(t, "sql(select upper($a), 'x' || ($a), length($a) + $a from Orders where $t like $a);")[0]
	for d, want := range map[Dialect]string{
		MySQL:      "SELECT UPPER(?), CONCAT(?, (?)), (CHAR_LENGTH(?) + CAST(? AS DECIMAL(65,10))) FROM `Orders` WHERE (? LIKE ? COLLATE utf8mb4_0900_as_ci)",
		PostgreSQL: `SELECT UPPER($1), ($2 || ($3)), (CHAR_LENGTH($4) + CAST($5 AS NUMERIC)) FROM "Orders" WHERE ($6 ILIKE $7)`,
	} {
		text, err := RenderExact(q, d, nil, []int{0, 2, 3, 4, 6})
		if err != nil || text.SQL != want {
			t.Errorf("engine %d: %v\n  got  %s\n  want %s", d, err, text.SQL, want)
		}
	}
	q = queries(t, "sql(update Orders set Total = $a where Total > $a and $a < Qty);")[0]
	for d, want := range map[Dialect]string{
		SQLite:     `UPDATE "Orders" SET "Total" = ? WHERE (("Total" > ?) AND (? < "Qty"))`,
		MySQL:      "UPDATE `Orders` SET `Total` = ? WHERE ((`Total` > CAST(? AS DECIMAL(65,10))) AND (? < `Qty`))",
		PostgreSQL: `UPDATE "Orders" SET "Total" = $1 WHERE (("Total" > CAST($2 AS NUMERIC)) AND ($3 < "Qty"))`,
	} {
		text, err := RenderExact(q, d, nil, []int{0, 1})
		if err != nil || text.SQL != want || len(text.Params) != 3 {
			t.Errorf("engine %d: %v %v\n  got  %s\n  want %s", d, err, len(text.Params), text.SQL, want)
		}
	}
}

func TestGolden(t *testing.T) {
	for _, c := range []struct{ query, sqlite, mysql, postgres string }{
		{
			`select count(*) from orders where customerid = $a`,
			`SELECT COUNT(*) FROM "Orders" WHERE ("CustomerId" = ?)`,
			"SELECT COUNT(*) FROM `Orders` WHERE (`CustomerId` = ?)",
			`SELECT COUNT(*) FROM "Orders" WHERE ("CustomerId" = $1)`,
		},
		{
			`select c.name, sum(o.total) as Spent from Customers c left join Orders o on o.CustomerId = c.Id where c.City = 'Łódź' and o.Paid = true group by c.Name having sum(o.Total) > 100.50 order by spent desc, c.Name limit 10`,
			`SELECT "c"."Name", SUM("o"."Total") AS "Spent" FROM "Customers" AS "c" LEFT JOIN "Orders" AS "o" ON ("o"."CustomerId" = "c"."Id") WHERE (("c"."City" = ?) AND ("o"."Paid" = 1)) GROUP BY "c"."Name" HAVING (SUM("o"."Total") > 100.50) ORDER BY "Spent" DESC, "c"."Name" LIMIT 10`,
			"SELECT `c`.`Name`, SUM(`o`.`Total`) AS `Spent` FROM `Customers` AS `c` LEFT JOIN `Orders` AS `o` ON (`o`.`CustomerId` = `c`.`Id`) WHERE ((`c`.`City` = ?) AND (`o`.`Paid` = TRUE)) GROUP BY `c`.`Name` HAVING (SUM(`o`.`Total`) > 100.50) ORDER BY `Spent` DESC, `c`.`Name` LIMIT 10",
			`SELECT "c"."Name", SUM("o"."Total") AS "Spent" FROM "Customers" AS "c" LEFT JOIN "Orders" AS "o" ON ("o"."CustomerId" = "c"."Id") WHERE (("c"."City" = $1) AND ("o"."Paid" = TRUE)) GROUP BY "c"."Name" HAVING (SUM("o"."Total") > 100.50) ORDER BY "Spent" DESC, "c"."Name" LIMIT 10`,
		},
		{
			// cast na bool i date znaczy to samo na każdym silniku (pkt 175)
			`select cast(Qty as bool), cast(Paid as bool), cast(Day as date) from Orders`,
			`SELECT (("Qty") <> 0), "Paid", DATE("Day") FROM "Orders"`,
			"SELECT ((`Qty`) <> 0), `Paid`, CAST(`Day` AS DATE) FROM `Orders`",
			`SELECT (CAST("Qty" AS NUMERIC) <> 0), "Paid", CAST("Day" AS DATE) FROM "Orders"`,
		},
		{
			// alias z listy select w having: w tekście stoi jego wyrażenie, bo PostgreSQL nie zna tam aliasów
			`select CustomerId, sum(Total) as Spent from Orders group by CustomerId having spent > 100 order by spent`,
			`SELECT "CustomerId", SUM("Total") AS "Spent" FROM "Orders" GROUP BY "CustomerId" HAVING ((SUM("Total")) > 100) ORDER BY "Spent"`,
			"SELECT `CustomerId`, SUM(`Total`) AS `Spent` FROM `Orders` GROUP BY `CustomerId` HAVING ((SUM(`Total`)) > 100) ORDER BY `Spent`",
			`SELECT "CustomerId", SUM("Total") AS "Spent" FROM "Orders" GROUP BY "CustomerId" HAVING ((SUM("Total")) > 100) ORDER BY "Spent"`,
		},
		{
			`select Total / Qty, Name || '!', div(Qty, 2), mod(Qty, 2), round(Total), round(Total, 1) from Orders join Customers on Customers.Id = CustomerId where Total != 0`,
			`SELECT ROUND(CAST("Total" AS REAL) / ("Qty"), 10), ("Name" || ?), (CAST("Qty" AS INTEGER) / CAST(2 AS INTEGER)), (CAST("Qty" AS INTEGER) % CAST(2 AS INTEGER)), CAST(ROUND("Total") AS INTEGER), ROUND("Total", 1) FROM "Orders" JOIN "Customers" ON ("Customers"."Id" = "CustomerId") WHERE ("Total" <> 0)`,
			"SELECT ROUND(CAST(`Total` AS DECIMAL(38,10)) / NULLIF(`Qty`, 0), 10), CONCAT(`Name`, ?), (`Qty` DIV NULLIF(2, 0)), MOD(`Qty`, NULLIF(2, 0)), CAST(ROUND(`Total`) AS SIGNED), ROUND(`Total`, 1) FROM `Orders` JOIN `Customers` ON (`Customers`.`Id` = `CustomerId`) WHERE (`Total` <> 0)",
			`SELECT ROUND(CAST("Total" AS NUMERIC) / NULLIF(CAST("Qty" AS NUMERIC), 0), 10), ("Name" || $1), (CAST("Qty" AS BIGINT) / NULLIF(CAST(2 AS BIGINT), 0)), MOD(CAST("Qty" AS BIGINT), NULLIF(CAST(2 AS BIGINT), 0)), CAST(ROUND(CAST("Total" AS NUMERIC)) AS BIGINT), ROUND(CAST("Total" AS NUMERIC), 1) FROM "Orders" JOIN "Customers" ON ("Customers"."Id" = "CustomerId") WHERE ("Total" <> 0)`,
		},
		{
			`select year(Day), addDays(Day, 3), addMonths(Day, $a), daysBetween(Day, today()), length(Name) from Orders join Customers on Customers.Id = CustomerId where Day < current_date`,
			`SELECT CAST(STRFTIME('%Y', "Day") AS INTEGER), DATE("Day", CAST(3 AS TEXT) || ' days'), DATE("Day", CAST(? AS TEXT) || ' months', 'floor'), CAST(JULIANDAY(DATE(?)) - JULIANDAY(DATE("Day")) AS INTEGER), LENGTH("Name") FROM "Orders" JOIN "Customers" ON ("Customers"."Id" = "CustomerId") WHERE ("Day" < ?)`,
			"SELECT YEAR(`Day`), DATE_ADD(`Day`, INTERVAL 3 DAY), DATE_ADD(`Day`, INTERVAL ? MONTH), DATEDIFF(?, `Day`), CHAR_LENGTH(`Name`) FROM `Orders` JOIN `Customers` ON (`Customers`.`Id` = `CustomerId`) WHERE (`Day` < ?)",
			`SELECT CAST(EXTRACT(YEAR FROM "Day") AS INTEGER), CAST("Day" + (3) * INTERVAL '1 day' AS DATE), CAST("Day" + ($1) * INTERVAL '1 month' AS DATE), (CAST($2 AS DATE) - CAST("Day" AS DATE)), CHAR_LENGTH("Name") FROM "Orders" JOIN "Customers" ON ("Customers"."Id" = "CustomerId") WHERE ("Day" < $3)`,
		},
		{
			`select Id from Customers where City.isEmpty and Born.isSet and Name like 'A%' and Id in (1, 2) and Id not in (select CustomerId from Orders where Qty between 1 and $a) and exists (select 1 from Orders o where o.CustomerId = Customers.Id) and not (City is null)`,
			`SELECT "Id" FROM "Customers" WHERE ((((((("City" IS NULL OR "City" = '') AND ("Born" IS NOT NULL)) AND ("Name" LIKE ?)) AND ("Id" IN (1, 2))) AND ("Id" NOT IN (SELECT "CustomerId" FROM "Orders" WHERE ("Qty" BETWEEN 1 AND ?)))) AND EXISTS (SELECT 1 FROM "Orders" AS "o" WHERE ("o"."CustomerId" = "Customers"."Id"))) AND NOT ((("City" IS NULL))))`,
			"", "",
		},
		{
			// date i weekday (pkt 137); like bez względu na wielkość liter (pkt 139)
			`select date(2026, $a, 1), weekday(Day) from Orders join Customers on Customers.Id = CustomerId where Name like $a`,
			`SELECT DATE(PRINTF('%04d-%02d-%02d', 2026, ?, 1)), ((CAST(STRFTIME('%w', "Day") AS INTEGER) + 6) % 7 + 1) FROM "Orders" JOIN "Customers" ON ("Customers"."Id" = "CustomerId") WHERE ("Name" LIKE ?)`,
			"SELECT STR_TO_DATE(CONCAT(2026, '-', ?, '-', 1), '%Y-%m-%d'), (WEEKDAY(`Day`) + 1) FROM `Orders` JOIN `Customers` ON (`Customers`.`Id` = `CustomerId`) WHERE (`Name` LIKE ? COLLATE utf8mb4_0900_as_ci)",
			`SELECT MAKE_DATE(2026, $1, 1), CAST(EXTRACT(ISODOW FROM "Day") AS INTEGER) FROM "Orders" JOIN "Customers" ON ("Customers"."Id" = "CustomerId") WHERE ("Name" ILIKE $2)`,
		},
		{
			`select case when Qty > 1 then 'many' else 'one' end, cast(Total as int), cast(Qty as decimal(10,2)), coalesce(Total, 0) from Orders`,
			`SELECT CASE WHEN ("Qty" > 1) THEN ? ELSE ? END, CAST("Total" AS INTEGER), CAST("Qty" AS NUMERIC(10,2)), COALESCE("Total", 0) FROM "Orders"`,
			"", "",
		},
	} {
		for d, want := range map[Dialect]string{SQLite: c.sqlite, MySQL: c.mysql, PostgreSQL: c.postgres} {
			if want == "" {
				continue
			}
			if got := render(t, c.query, d).SQL; got != want {
				t.Errorf("%s (engine %d):\n  got  %s\n  want %s", c.query, d, got, want)
			}
		}
	}
	// insert, update i delete
	for query, want := range map[string]string{
		`insert into customers (name, city) values ($t, 'x')`:              `INSERT INTO "Customers" ("Name", "City") VALUES ($1, $2)`,
		`update orders set total = total + $a, paid = false where id = $a`: `UPDATE "Orders" SET "Total" = ("Total" + $1), "Paid" = FALSE WHERE ("Id" = $2)`,
		`delete from Orders where Day < today() and Paid = true`:           `DELETE FROM "Orders" WHERE (("Day" < $1) AND ("Paid" = TRUE))`,
	} {
		q := queries(t, "sql("+query+");")[0]
		text, err := Render(q, PostgreSQL, testModel(t))
		if err != nil || text.SQL != want {
			t.Errorf("%s:\n  got  %s %v\n  want %s", query, text.SQL, err, want)
		}
	}
	// ten sam wynik w 10 przebiegach (K9)
	first := render(t, `select c.Name, o.Total from Customers c join Orders o on o.CustomerId = c.Id where o.Day = today()`, MySQL)
	for i := 0; i < 10; i++ {
		if again := render(t, `select c.Name, o.Total from Customers c join Orders o on o.CustomerId = c.Id where o.Day = today()`, MySQL); again.SQL != first.SQL || len(again.Params) != len(first.Params) {
			t.Fatalf("run %d differs: %s", i, again.SQL)
		}
	}
}

// TestNoSplicedValues: żadna wartość skryptu ani tekst zapytania nie trafia do tekstu dla bazy; wszystko idzie
// parametrami, w kolejności znaków zapytania (ADR 0002 K7).
// REQ: SQLT-002
func TestNoSplicedValues(t *testing.T) {
	const marker = "ZZmarkerZZ"
	query := `select Id from Customers where Name = '` + marker + `'' or 1=1 --' and City = $t and Id = $a and Born = today() and Name like '%` + marker + `\'`
	for _, d := range []Dialect{SQLite, MySQL, PostgreSQL} {
		text := render(t, query, d)
		if strings.Contains(text.SQL, marker) || strings.Contains(text.SQL, "--") || strings.Contains(text.SQL, `\`) {
			t.Errorf("engine %d: a literal went into the text: %s", d, text.SQL)
		}
		var kinds []string
		for _, p := range text.Params {
			kinds = append(kinds, fmt.Sprint(int(p.Kind)))
		}
		if got := strings.Join(kinds, ""); got != "10021" {
			t.Errorf("engine %d: parameters %s, want text, expr, expr, today, text", d, got)
		}
		if text.Params[0].Text != marker+"' or 1=1 --" {
			t.Errorf("engine %d: the literal changed: %q", d, text.Params[0].Text)
		}
		holes := strings.Count(text.SQL, "?")
		if d == PostgreSQL {
			holes = strings.Count(text.SQL, "$")
		}
		if holes != len(text.Params) {
			t.Errorf("engine %d: %d placeholders and %d parameters: %s", d, holes, len(text.Params), text.SQL)
		}
	}
	// nazwa ze znakiem cudzysłowu nie zamyka cudzysłowu
	r := &renderer{d: MySQL}
	if got := r.ident("a`b"); got != "`a``b`" {
		t.Errorf("ident: %s", got)
	}
	r.d = PostgreSQL
	if got := r.ident(`a"b`); got != `"a""b"` {
		t.Errorf("ident: %s", got)
	}
	if _, err := Render(nil, SQLite, nil); err == nil {
		t.Error("Render(nil) gave no error")
	}
}

// Wartość zapisywana wprost w kolumnie jest oznaczona, żeby puste pole zostało puste (pkt 135).
// REQ: SQLT-004
func TestStoredValues(t *testing.T) {
	for query, want := range map[string][]bool{
		`insert into Orders (Id, Qty) values ($a, $a + 1)`:   {true, false},
		`update Orders set Qty = $a where Id = $a`:           {true, false},
		`update Orders set Qty = coalesce($a, 0) where true`: {false},
		`select Id from Orders where Qty = $a`:               {false},
	} {
		var got []bool
		for _, p := range render(t, query, SQLite).Params {
			if p.Kind == ParamExpr {
				got = append(got, p.Stored)
			}
		}
		if fmt.Sprint(got) != fmt.Sprint(want) {
			t.Errorf("%s: stored %v, want %v", query, got, want)
		}
	}
	// kolumna tekstowa not null: pusta wartość zapisywana wprost to pusty tekst, jak przy save
	var empty []bool
	for _, p := range render(t, `insert into Customers (Name, City) values ($a, $a)`, SQLite).Params {
		empty = append(empty, p.EmptyText)
	}
	if fmt.Sprint(empty) != "[true false]" {
		t.Errorf("empty text: %v", empty)
	}
}
