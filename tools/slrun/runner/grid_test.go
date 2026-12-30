package runner

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/polestorm/goslogicgo/run"
)

// TestGridOfWindow: the filter of a detail grid, the rules of a row that read a field of the window, fill into the whole
// window, and a lookup field that takes its table from source because the window has no foreign key.
// REQ: RUN-055, RUN-056
func TestGridOfWindow(t *testing.T) {
	dir := t.TempDir()
	for name, text := range map[string]string{
		"app.slogic": "database \"x\" schema \"schema.sql\";\nstart [Orders];\n",
		"schema.sql": `schema for sqlite;
create table Goods (Id int primary key auto, Name text not null, Price decimal(12,2));
create table Orders (Id int primary key auto, Title text, City text);
create table Lines (Id int primary key auto, OrderId int not null references Orders, Name text, Quantity int);
`,
		"seed.sql": `insert into Goods (Name, Price) values ('Lamp', 12.5);
insert into Orders (Title, City) values ('First', 'Hel');
insert into Lines (OrderId, Name, Quantity) values (1, 'ŻARÓWKA', 2), (1, 'Lampa', 3), (1, null, 3);
`,
		"Orders.sform.xml": `<form name="Orders"><edit name="Title"/><edit name="City"/><number name="Rate" decimals="0"/>
<lookup name="Good" source="Goods" display="Name"/><edit name="Shown" readonly="true"/>
<grid name="Lines" filterable="true"><column field="Name"/><column field="Quantity"/><column field="Value" type="number"/></grid>
<button name="Copy" caption="Copy"/></form>`,
		"Orders.slogic": `form [Orders] for @Orders;
detail [Lines] for @Lines;
rules in [Lines] as $row { $row."Value" = $row.Quantity * ([Rate] ?? 1); }
rules { [Shown] = "{[Good]."Name"} {[Good].Price}"; }
on click in [Copy] { fill [Orders] from sql(select 'Second' as Title, 'Gdynia' as City from Orders where Id = 1); }
`,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	a := loadDir(t, dir, "gridofwindow")
	w, err := a.open("Orders", []any{int64(1)})
	if err != nil {
		t.Fatal(err)
	}
	names := func(filters ...run.Filter) string {
		t.Helper()
		rows, total, err := w.in.Rows("Lines", run.RowsQuery{Limit: 10, Filters: filters})
		if err != nil || total != len(rows) {
			t.Fatal(total, rows, err)
		}
		out := ""
		for _, r := range rows {
			out += fmt.Sprint(r.Values["Name"], "=", r.Values["Value"], " ")
		}
		return out
	}
	for _, c := range []struct {
		filters []run.Filter
		want    string
	}{
		{nil, "ŻARÓWKA=2 Lampa=3 <nil>=3 "},
		{[]run.Filter{{Column: "Name", Op: "contains", Value: "żar"}}, "ŻARÓWKA=2 "},
		{[]run.Filter{{Column: "Quantity", Op: "equals", Value: int64(3)}}, "Lampa=3 <nil>=3 "},
		{[]run.Filter{{Column: "Quantity", Op: "equals", Value: int64(3)}, {Column: "Name", Op: "contains", Value: "a"}}, "Lampa=3 "},
		{[]run.Filter{{Column: "Name", Op: "contains", Value: ""}}, "ŻARÓWKA=2 Lampa=3 <nil>=3 "},
	} {
		if got := names(c.filters...); got != c.want {
			t.Errorf("filter %v: %q, want %q", c.filters, got, c.want)
		}
	}

	if !slices.Contains(a.m.Listens("Orders"), run.Listen{Element: "Rate", Event: "change"}) {
		t.Errorf("a field read only by the rule of a row is not listened to: %v", a.m.Listens("Orders"))
	}
	w.props["rate.value"] = int64(10)
	w.must("Rate", "change", nil)
	if got := names(); got != "ŻARÓWKA=20 Lampa=30 <nil>=30 " {
		t.Errorf("rows after a change of the rate: %q", got)
	}

	w.props["good.value"] = run.Lookup{Key: "1"}
	w.must("Good", "change", nil)
	if got := w.props["shown.value"]; got != "Lamp 12.50" && got != "Lamp 12.5" {
		t.Errorf("the record of a lookup field with source: %v", got)
	}

	w.must("Copy", "click", nil)
	if got := fmt.Sprint(w.props["title.value"], " ", w.props["city.value"]); got != "Second Gdynia" {
		t.Errorf("fill into the window: %q", got)
	}
}
