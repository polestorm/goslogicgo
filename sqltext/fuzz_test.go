package sqltext

import (
	"regexp"
	"strings"
	"testing"

	"github.com/polestorm/goslogicgo/schema"
	"github.com/polestorm/goslogicgo/syntax"
)

var (
	quotedPart  = regexp.MustCompile("\"(?:[^\"]|\"\")*\"|`(?:[^`]|``)*`|'(?:[^']|'')*'")
	placeholder = regexp.MustCompile(`\$\d+`)
)

// FuzzSQL: a query the parser accepted has for every engine a text or an error with a code, and the text has as many
// places for values as there are parameters. Text from the script does not reach the query: only a mark stands in it.
//
// REQ: SQLT-002, SAFE-003
func FuzzSQL(f *testing.F) {
	for _, q := range []string{
		"select 1",
		"select Id, Name from Customers where City = $t and Born > '2020-01-02' order by Name desc limit 5",
		"select distinct c.City as Town, count(*) from Customers c join Orders o on o.CustomerId = c.Id group by c.City having count(*) > 1",
		"select * from Orders where Total between 1.5 and $a and Paid and not Qty in (1, 2, $a) or Day.isEmpty",
		"select case when Total > 1 then 'marker' else $t end, coalesce(Qty, 0) from Orders left join Customers c on c.Id = CustomerId",
		"select Id from Customers where Name like $t || '%' and exists (select Id from Orders where CustomerId = Customers.Id)",
		"select date(2026, 1, 2), weekday(Day), round(Total / 3, 2), div(Qty, 2), mod(Qty, 2), upper($t) from Orders",
		"insert into Orders (CustomerId, Total, Paid, Day, Qty) values ($a, 1.25, true, today(), null)",
		"update Orders set Total = Total + 1, Paid = false where Id = $a",
		"delete from Orders where Day < '2026-01-01'",
	} {
		f.Add(q)
	}
	model, errs := schema.Parse([]byte(testSchema), schema.Options{})
	if len(errs) > 0 {
		f.Fatal(errs[0])
	}
	f.Fuzz(func(t *testing.T, sql string) {
		tree, errs := syntax.Parse([]byte("function f($a: int, $t: text) { let $x = sql("+sql+"); }\n"), syntax.Options{})
		if len(errs) > 0 || len(tree.Decls) != 1 {
			return
		}
		body := tree.Decls[0].(*syntax.FuncDecl).Body.Stmts
		if len(body) != 1 {
			return
		}
		let, ok := body[0].(*syntax.LetStmt)
		if !ok {
			return
		}
		x, ok := let.Value.(*syntax.SQLExpr)
		if !ok {
			return
		}
		for _, d := range []Dialect{SQLite, MySQL, PostgreSQL} {
			text, err := Render(x.Query, d, model)
			again, err2 := Render(x.Query, d, model)
			if (err == nil) != (err2 == nil) || text.SQL != again.SQL {
				t.Fatalf("two runs differ: %q %q", text.SQL, again.SQL)
			}
			if err != nil {
				if e, ok := err.(*Error); !ok || e.Code == "" || e.Msg == "" {
					t.Fatalf("incomplete error %v", err)
				}
				continue
			}
			bare := quotedPart.ReplaceAllString(text.SQL, "")
			places := strings.Count(bare, "?")
			if d == PostgreSQL {
				places = len(placeholder.FindAllString(bare, -1))
			}
			if places != len(text.Params) {
				t.Fatalf("engine %d: %d places for %d parameters\n%s", d, places, len(text.Params), text.SQL)
			}
			if strings.Contains(sql, "'marker'") && strings.Contains(text.SQL, "'marker'") {
				t.Fatalf("a text of the script stands in the query: %s", text.SQL)
			}
		}
	})
}
