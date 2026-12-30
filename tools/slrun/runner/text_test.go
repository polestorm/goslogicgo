package runner

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// TestTextFunctions: substring and position give the same in code and in a query, on every engine.
// REQ: RUN-057, RUN-058, SQLT-007
func TestTextFunctions(t *testing.T) {
	dir := t.TempDir()
	for name, text := range map[string]string{
		"app.slogic": "database \"x\" schema \"schema.sql\";\n",
		"schema.sql": "schema for sqlite;\ncreate table T (Id int primary key auto, Name text, Start int);\n",
		"seed.sql": `insert into T (Name, Start) values ('MON-04', 5), ('żółw i Żuk', 0), ('', 1), (null, 2), ('abc', -2), ('a%_b', 3);
`,
		"W.sform.xml": `<form name="W"><edit name="Code"/><edit name="Query"/><edit name="What"/><number name="Count" decimals="0"/><button name="Go" caption="Go"/></form>`,
		"W.slogic": `form [W];
on click in [Go] {
  let $code = ""; let $query = "";
  for $r in sql(select Name, Start from T order by Id) {
    $code = "{$code}{substring($r.Name, $r.Start)}|{substring($r.Name, $r.Start, [Count])}|{substring($r.Name, 2, 2)}|{position($r.Name, [What])}|{position($r.Name, "")};";
  }
  for $r in sql(select substring(Name, Start) as A, substring(Name from Start for [Count]) as B, substring(Name, 2, 2) as C,
      position(Name, [What]) as D, position(Name, '') as E from T order by Id) {
    $query = "{$query}{$r.A}|{$r.B}|{$r.C}|{$r.D}|{$r.E};";
  }
  [Code] = $code; [Query] = $query;
}
`,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	a := loadDir(t, dir, "textfunctions")
	w, err := a.open("W", nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		what  any
		count int64
	}{{"-", 3}, {"Ż", 1}, {"ż", 0}, {nil, 100}, {"%", -4}, {"B", 2}} {
		w.props["what.value"], w.props["count.value"] = c.what, c.count
		w.must("Go", "click", nil)
		code, query := fmt.Sprint(w.props["code.value"]), fmt.Sprint(w.props["query.value"])
		if code != query {
			t.Errorf("%v, %d:\n  code  %s\n  query %s", c.what, c.count, code, query)
		}
		if c.what == "-" && code != "04|04|ON|4|0;żółw i Żuk|żó|ół|0|0;|||0|0;|||0|0;abc||bc|0|0;_b|_b|%_|0|0;" {
			t.Errorf("code: %s", code)
		}
	}
}

// TestMonths: the example adds typed lines up by month and names the lines it could not read.
// REQ: RUN-059, RUN-061, RUN-063
func TestMonths(t *testing.T) {
	a := load(t, "months")
	w, err := a.open("Months", nil)
	if err != nil {
		t.Fatal(err)
	}
	w.must("Count", "click", nil)
	if got := fmt.Sprint(w.props["result.value"], "|", w.props["skipped.value"]); got != "1: 150\n3: 80\n12: 200|styczeń: 5" {
		t.Errorf("all months: %q", got)
	}
	w.props["wanted.value"], w.props["entries.value"] = dec("3"), "3: 7\n\n13: 1\n3 : 8\nx\n3:"
	w.must("Count", "click", nil)
	if got := fmt.Sprint(w.props["result.value"], "|", w.props["skipped.value"]); got != "3: 15|13: 1, x, 3:" {
		t.Errorf("one month: %q", got)
	}
}
