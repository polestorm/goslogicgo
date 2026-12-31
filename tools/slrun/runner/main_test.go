package runner

import (
	"database/sql"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/polestorm/goslogicgo/check"
	"github.com/polestorm/goslogicgo/run"
	"github.com/polestorm/goslogicgo/schema"
	"github.com/polestorm/goslogicgo/sformbind"
	"github.com/polestorm/goslogicgo/sqldb"
	"github.com/polestorm/goslogicgo/tools/slrun/program"
)

// app is a program from examples/ on a SQLite database in memory, with windows without a browser.
type app struct {
	t  *testing.T
	m  *run.Machine
	db *sql.DB
	// engine: sqlite, mysql or postgresql
	engine string
	// queries: how many select queries the machine has sent
	queries int
	// the signed-in person and the number of changes of the person (login, logout)
	userKey  any
	userName string
	restarts int
	// answer: what the "user" answers to questions
	answer run.Answer
}

// Login, Logout and User: the test window knows the signed-in person of the program, like a host with sessions.
func (w *window) Login(key any, name string) error {
	w.a.userKey, w.a.userName, w.a.restarts = key, name, w.a.restarts+1
	return nil
}

func (w *window) Logout() error {
	w.a.userKey, w.a.userName, w.a.restarts = nil, "", w.a.restarts+1
	return nil
}

func (w *window) User() (any, string) { return w.a.userKey, w.a.userName }

// Log: the test window collects the entries of the log statement, like a host with a debugging log.
func (w *window) Log(file string, line int, text string) {
	w.logs = append(w.logs, fmt.Sprintf("%s:%d: %s", file, line, text))
}

// window keeps the properties of controls like the form library and opens further windows of the same machine.
type window struct {
	a      *app
	in     *run.Instance
	props  map[string]any
	closed bool
	result any
	opened []*window
	logs   []string
	// the questions and messages the window has shown
	asked    []run.Question
	messages []run.Message
	// next says what to do with a window opened with waiting, before the "user" closes it
	next func(w *window)
	// rows of grids: what the machine wrote through SetRow and SetCell, by the key of the row
	cells     map[string]map[string]any
	rows      []string
	refreshed []string
}

func (w *window) Get(control, property string) (any, error) {
	return w.props[strings.ToLower(control+"."+property)], nil
}

func (w *window) Set(control, property string, value any) error {
	w.props[strings.ToLower(control+"."+property)] = value
	return nil
}

func (w *window) Close(value any) error {
	w.closed, w.result = true, value
	return nil
}

func (w *window) Ask(q run.Question) (run.Answer, error) {
	w.asked = append(w.asked, q)
	return w.a.answer, nil
}

// Message: the test window collects messages in the order they were shown.
func (w *window) Message(m run.Message) error {
	w.messages = append(w.messages, m)
	return nil
}

func (w *window) Refresh(grid string) error {
	w.refreshed = append(w.refreshed, grid)
	return nil
}

// SetColumns keeps the columns of a grid of a table the program does not know, and what the grid was given last.
func (w *window) SetColumns(grid string, columns []run.GridColumn) error {
	var names []string
	for _, c := range columns {
		names = append(names, fmt.Sprint(c.Name, ":", c.Kind))
	}
	w.props[strings.ToLower(grid)+".columns"] = strings.Join(names, " ")
	return nil
}

// SetRow and SetCell remember what the machine wrote into a row of the grid.
func (w *window) SetRow(grid, key, newKey string, values map[string]any) error {
	w.rows = append(w.rows, fmt.Sprintf("%s %q->%q", grid, key, newKey))
	w.cells[newKey] = values
	return nil
}

func (w *window) SetCell(grid, key, column string, value any) error {
	if w.cells[key] == nil {
		w.cells[key] = map[string]any{}
	}
	w.cells[key][column] = value
	return nil
}

func (w *window) Open(name string, arg []any, prepare func(run.Window) error, wait bool) (any, error) {
	var key any
	if arg != nil {
		key = arg
	}
	child, err := w.a.open(name, key)
	if err != nil {
		return nil, err
	}
	w.opened = append(w.opened, child)
	if err := prepare(child); err != nil {
		return nil, err
	}
	child.in.Settle()
	if wait && w.next != nil {
		w.next(child)
	}
	return child.result, nil
}

func (a *app) open(name string, arg any) (*window, error) {
	w := &window{a: a, props: map[string]any{}, cells: map[string]map[string]any{}}
	in, err := a.m.Open(name, w)
	if err != nil {
		return nil, err
	}
	w.in = in
	return w, in.Handle(name, "create", map[string]any{"arg": arg})
}

func load(t *testing.T, example string) *app {
	t.Helper()
	return loadDir(t, "../../../examples/"+example, example)
}

// programDir writes the files of a small program to a directory of the test.
func programDir(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, text := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// loadDir reads a program from a directory; example is the name of the database in memory.
func loadDir(t *testing.T, dir, example string) *app {
	t.Helper()
	loaded, problems, err := check.Load(os.DirFS(dir), check.Options{Forms: sformbind.Read, Libraries: labels(t, "v1.0.0")})
	if err != nil || len(problems) != 0 {
		t.Fatal(err, problems)
	}
	engine := liveEngine()
	var db *sql.DB
	if engine == "sqlite" {
		db, err = sql.Open("sqlite", "file:"+example+"?mode=memory&cache=shared&_pragma=foreign_keys(1)")
		if err != nil {
			t.Fatal(err)
		}
		db.SetMaxOpenConns(1)
		t.Cleanup(func() { db.Close() })
	} else {
		db = liveDatabase(t, engine, example)
		if loaded.Schema != nil {
			loaded.Schema.Dialect = engine // the same program on another engine: only the database changes
		}
	}
	if err := program.CreateFor(db, dir, loaded, engine); err != nil {
		t.Fatal(err)
	}
	today := func() time.Time { return time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC) }
	a := &app{t: t, db: db, engine: engine, answer: run.Yes}
	// the salt is constant in tests: the machine itself draws nothing at random
	random := func(b []byte) (int, error) {
		for i := range b {
			b[i] = byte(i * 7)
		}
		return len(b), nil
	}
	a.m = run.New(loaded, run.Options{Today: today, Random: random, Database: counting{sqldb.New(db), &a.queries}})
	return a
}

// counting counts the queries the machine sends to the database.
type counting struct {
	run.Database
	n *int
}

func (c counting) Begin() (run.Tx, error) {
	tx, err := c.Database.Begin()
	return countingTx{tx, c.n}, err
}

type countingTx struct {
	run.Tx
	n *int
}

func (t countingTx) Query(query string, args []any) ([]string, [][]any, error) {
	*t.n++
	return t.Tx.Query(query, args)
}

// Structure passes sqlmeta on to the database.
func (t countingTx) Structure(engine string) (*run.DatabaseStructure, error) {
	return t.Tx.(run.Structure).Structure(engine)
}

func (a *app) scalar(query string) any {
	a.t.Helper()
	if a.engine == "mysql" {
		query = strings.ReplaceAll(query, `"`, "`")
	}
	var v any
	if err := a.db.QueryRow(query).Scan(&v); err != nil {
		a.t.Fatal(query, err)
	}
	if b, ok := v.([]byte); ok {
		return string(b)
	}
	return v
}

// text returns the result of a query as a text independent of the engine: "|" separates columns, ";" rows, a decimal
// number has no zeros at the end, a logical value is 1 or 0, a date is yyyy-mm-dd, and an empty value is "null".
func (a *app) text(query string) string {
	a.t.Helper()
	if a.engine == "mysql" {
		query = strings.ReplaceAll(query, `"`, "`")
	}
	rows, err := a.db.Query(query)
	if err != nil {
		a.t.Fatal(query, err)
	}
	defer rows.Close()
	names, _ := rows.Columns()
	var out []string
	for rows.Next() {
		values, targets := make([]any, len(names)), make([]any, len(names))
		for i := range values {
			targets[i] = &values[i]
		}
		if err := rows.Scan(targets...); err != nil {
			a.t.Fatal(query, err)
		}
		cells := make([]string, len(values))
		for i, v := range values {
			if b, ok := v.([]byte); ok {
				v = string(b)
			}
			switch v := v.(type) {
			case nil:
				cells[i] = "null"
			case bool:
				cells[i] = map[bool]string{true: "1", false: "0"}[v]
			case time.Time:
				cells[i] = v.Format("2006-01-02")
				if h, m, sec := v.Clock(); h+m+sec != 0 {
					cells[i] = v.Format("2006-01-02 15:04:05")
				}
			case float64:
				cells[i] = strconv.FormatFloat(v, 'f', -1, 64)
			case string:
				if _, err := strconv.ParseFloat(v, 64); err == nil && strings.Contains(v, ".") {
					v = strings.TrimSuffix(strings.TrimRight(v, "0"), ".")
				}
				cells[i] = v
			default:
				cells[i] = fmt.Sprint(v)
			}
		}
		out = append(out, strings.Join(cells, "|"))
	}
	return strings.Join(out, ";")
}

func (w *window) must(element, event string, args map[string]any) {
	w.a.t.Helper()
	if err := w.in.Handle(element, event, args); err != nil {
		w.a.t.Fatalf("%s %s: %v", element, event, err)
	}
}

var save = map[string]any{"action": "save"}

// TestContacts: a list with search, a new record with values from "after new", saving, a refusal from "before save",
// editing and deleting.
// REQ: RUN-009, RUN-010, RUN-011, RUN-017
func TestContacts(t *testing.T) {
	a := load(t, "contacts")
	list, err := a.open("CustomersWindow", nil)
	if err != nil {
		t.Fatal(err)
	}
	list.props["onlyactive.value"] = true
	rows, total, err := list.in.Rows("Customers", run.RowsQuery{Limit: 20, Sort: []run.Sort{{Column: "Name"}}})
	if err != nil || total != 4 || rows[0].Values["Name"] != "Alfa Sp. z o.o." {
		t.Fatalf("active customers: %d %v %v", total, rows, err)
	}
	list.props["search.value"], list.props["onlyactive.value"] = "ań", false
	rows, total, _ = list.in.Rows("Customers", run.RowsQuery{Limit: 20, Sort: []run.Sort{{Column: "Name", Desc: true}}})
	if total != 2 || rows[0].Values["Name"] != "Epsilon Studio" || rows[1].Values["City"] != "Poznań" {
		t.Fatalf("search: %d %v", total, rows)
	}
	// a new customer
	list.must("New", "click", nil)
	form := list.opened[0]
	if form.props["active.value"] != true || form.props["since.value"] != time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC) {
		t.Errorf("after new: %v", form.props)
	}
	form.props["name.value"], form.props["taxid.value"] = "Alfa Sp. z o.o.", "123"
	var user *run.UserError
	if err := form.in.Handle("Save", "action", save); !errors.As(err, &user) || user.Control != "TaxId" {
		t.Fatalf("short tax id: %v", err)
	}
	form.props["taxid.value"] = "1234567890"
	if err := form.in.Handle("Save", "action", save); !errors.As(err, &user) || user.Control != "Name" {
		t.Fatalf("duplicate name: %v", err)
	}
	form.props["name.value"], form.props["discount.value"] = "Zeta", run.NewDecimal(125, 1)
	form.must("Save", "action", save)
	if !form.closed || form.result == nil {
		t.Fatalf("after save the window closes with the key: %v %v", form.closed, form.result)
	}
	if got := a.text(`select "Discount", "Since", "Active" from "Customers" where "Name" = 'Zeta'`); got != "12.5|2026-12-20|1" {
		t.Errorf("saved row: %v", got)
	}
	// editing an existing one through the event open of the row
	list.props["search.value"] = nil // an empty search field means an empty text (point 135)
	rows, _, _ = list.in.Rows("Customers", run.RowsQuery{Filters: []run.Filter{{Column: "Name", Op: "equals", Value: "Zeta"}}})
	if len(rows) != 1 {
		t.Fatalf("filter: %v", rows)
	}
	list.must("Customers", "open", map[string]any{"row": rows[0].Key})
	edit := list.opened[1]
	if edit.props["name.value"] != "Zeta" || edit.props["taxid.value"] != "1234567890" {
		t.Fatalf("loaded record: %v", edit.props)
	}
	edit.props["city.value"] = "Zamość"
	edit.must("Save", "action", save)
	if got := a.scalar(`select "City" from "Customers" where "Name" = 'Zeta'`); got != "Zamość" {
		t.Errorf("updated row: %v", got)
	}
	list.must("Customers", "open", map[string]any{"row": rows[0].Key})
	list.opened[2].must("Delete", "action", map[string]any{"action": "delete"})
	if got := a.scalar(`select count(*) from "Customers" where "Name" = 'Zeta'`); got != int64(0) || !list.opened[2].closed {
		t.Errorf("deleted row: %v", got)
	}
}

// TestHolidays: Easter and the movable holidays computed in the script, saving in a loop, a counter of working days.
// REQ: RUN-009, RUN-012, RUN-019
func TestHolidays(t *testing.T) {
	a := load(t, "holidays")
	w, err := a.open("HolidaysWindow", nil)
	if err != nil {
		t.Fatal(err)
	}
	for year, easter := range map[int64]string{2024: "2024-03-31", 2025: "2025-04-20", 2026: "2026-04-05", 2027: "2027-03-28", 2038: "2038-04-25"} {
		w.props["year.value"] = run.NewDecimal(year, 0)
		w.must("Generate", "click", nil)
		if got := a.text(`select "Day" from "Holidays" where "Name" = 'Wielkanoc' and "Day" between '` + easter[:4] + `-01-01' and '` + easter[:4] + `-12-31'`); got != easter {
			t.Errorf("Easter of %d: %v, want %s", year, got, easter)
		}
	}
	if got := a.text(`select count(*), min("Day"), max("Day") from "Holidays" where "Day" between '2026-01-01' and '2026-12-31'`); got != "14|2026-01-01|2026-12-26" {
		t.Errorf("holidays of 2026: %v", got)
	}
	if got := a.text(`select "Day" from "Holidays" where "Name" = 'Boże Ciało' and "Day" between '2026-01-01' and '2026-12-31'`); got != "2026-06-04" {
		t.Errorf("Corpus Christi 2026: %v", got)
	}
	if got := a.scalar(`select count(*) from "Holidays" where "Day" between '2024-01-01' and '2024-12-31'`); got != int64(13) {
		t.Errorf("holidays of 2024 (before Christmas Eve became one): %v", got)
	}
	// computing the year again does not duplicate the entries
	w.props["year.value"] = run.NewDecimal(2026, 0)
	w.must("Generate", "click", nil)
	rows, total, err := w.in.Rows("Holidays", run.RowsQuery{Sort: []run.Sort{{Column: "Day"}}})
	if err != nil || total != 14 || rows[2].Values["Name"] != "Wielkanoc" {
		t.Fatalf("grid of 2026: %d %v %v", total, rows, err)
	}
	// December 2026: 23 days from Monday to Friday, minus Christmas Eve and Christmas Day (24 and 25; 26 is a Saturday)
	w.props["from.value"] = time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	w.props["to.value"] = time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	w.must("Count", "click", nil)
	if got := w.props["workdays.value"]; got != int64(21) {
		t.Errorf("work days of December 2026: %v", got)
	}
	// the range enters a year whose holidays are not there yet: the counter adds them itself
	w.props["to.value"] = time.Date(2028, 1, 7, 0, 0, 0, 0, time.UTC)
	w.must("Count", "click", nil)
	if got := a.scalar(`select count(*) from "Holidays" where "Day" between '2028-01-01' and '2028-12-31'`); got != int64(14) {
		t.Errorf("holidays of 2028 were not added: %v", got)
	}
	var user *run.UserError
	w.props["to.value"] = time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	if err := w.in.Handle("Count", "click", nil); !errors.As(err, &user) || user.Control != "To" {
		t.Errorf("end before start: %v", err)
	}
}

// TestIssues: a number from a counter in the transaction of the save, rules of the state, changes of state with buttons,
// a window the list waits for.
// REQ: RUN-009, RUN-010, RUN-013, RUN-016, RUN-018
func TestIssues(t *testing.T) {
	a := load(t, "issues")
	list, err := a.open("IssuesWindow", nil)
	if err != nil {
		t.Fatal(err)
	}
	if list.props["opencount.value"] != int64(2) || list.props["overduecount.value"] != int64(1) {
		t.Fatalf("counters: %v", list.props)
	}
	// a new issue: the list waits for the window, the "user" fills it in and saves
	list.next = func(w *window) {
		if w.props["status.value"] != "otwarta" || w.props["daysleft.value"] != int64(14) || w.props["start.visible"] != false {
			t.Errorf("new issue: %v", w.props)
		}
		w.props["title.value"], w.props["kind.value"] = "Test", "inne"
		w.must("Save", "action", save)
		// log gives the host the text with the file and the line of the statement
		// REQ: RUN-037
		if len(w.logs) != 1 || w.logs[0] != "IssueForm.slogic:27: nadany numer NC/2026/004, termin 2027-01-03" {
			t.Errorf("log: %q", w.logs)
		}
	}
	list.must("New", "click", nil)
	if got := a.scalar(`select "Number" from "Issues" where "Title" = 'Test'`); got != "NC/2026/004" {
		t.Errorf("number: %v", got)
	}
	if list.props["opencount.value"] != int64(3) {
		t.Errorf("the counter after the window closed: %v", list.props["opencount.value"])
	}
	// a refusal of the save also rolls back the counter of numbers
	list.next = func(w *window) {
		w.props["title.value"], w.props["kind.value"] = "Zły termin", "inne"
		w.props["due.value"] = time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
		var user *run.UserError
		if err := w.in.Handle("Save", "action", save); !errors.As(err, &user) || user.Control != "Due" {
			t.Errorf("due before reported: %v", err)
		}
		w.props["due.value"] = nil
		w.props["title.value"] = "Test" // the same title is allowed, the number must be the next one
		w.must("Save", "action", save)
	}
	list.must("New", "click", nil)
	if got := a.text(`select max("Number"), (select "Value" from "Counters") from "Issues"`); got != "NC/2026/005|5" {
		t.Errorf("numbers after a refused save: %v", got)
	}
	// closing requires a cause and an action
	rows, _, _ := list.in.Rows("Issues", run.RowsQuery{Filters: []run.Filter{{Column: "Number", Op: "equals", Value: "NC/2026/002"}}})
	list.next = func(w *window) {
		var user *run.UserError
		if err := w.in.Handle("CloseIssue", "click", nil); !errors.As(err, &user) || user.Control != "RootCause" {
			t.Errorf("close without a cause: %v", err)
		}
		w.props["rootcause.value"], w.props["correction.value"] = "x", "y"
		w.must("CloseIssue", "click", nil)
		if !w.closed {
			t.Error("the window stays open after closing the issue")
		}
	}
	list.must("Issues", "open", map[string]any{"row": rows[0].Key})
	if got := a.text(`select "Status", "Closed" from "Issues" where "Number" = 'NC/2026/002'`); got != "zamknięta|2026-12-20" {
		t.Errorf("closed issue: %v", got)
	}
	if list.props["overduecount.value"] != int64(0) {
		t.Errorf("overdue after closing: %v", list.props["overduecount.value"])
	}
}

// TestProducts: a lookup field is a key in the script and a record in the window; a column of the record it points to in a
// rule; a grid on a query with a join and a computed column.
// REQ: RUN-011, RUN-014, RUN-017, RUN-018, RUN-020
func TestProducts(t *testing.T) {
	a := load(t, "products")
	list, err := a.open("ProductsWindow", nil)
	if err != nil {
		t.Fatal(err)
	}
	// an empty search field and check boxes that are not set do not narrow the list (point 135)
	if got := text(list.props["stockvalue.value"]); got != "3949.8" {
		t.Errorf("stock value: %v", got)
	}
	rows, total, err := list.in.Rows("Products", run.RowsQuery{Sort: []run.Sort{{Column: "Gross", Desc: true}}})
	if err != nil || total != 4 || rows[0].Values["Category"] != "Elektronika" || text(rows[0].Values["Gross"]) != "306.27" {
		t.Fatalf("list: %d %v %v", total, rows, err)
	}
	list.next = func(w *window) {
		chosen, ok := w.props["categoryid.value"].(run.Lookup)
		if !ok || chosen.Values["Name"] != "Elektronika" || w.props["vat.value"] != int64(23) || text(w.props["gross.value"]) != "306.27" {
			t.Errorf("loaded product: %v", w.props)
		}
		// upper and lower case do not matter for Polish letters either (point 139)
		found, err := w.in.Find("CategoryId", "ż")
		if len(found) != 2 {
			t.Errorf("find ż: %v", found)
		}
		found, err = w.in.Find("CategoryId", "ŻYW")
		if err != nil || len(found) != 1 || found[0].Values["Name"] != "Żywność" {
			t.Fatalf("find: %v %v", found, err)
		}
		if all, _ := w.in.Find("CategoryId", ""); len(all) != 4 || all[0].Values["Name"] != "Biuro" {
			t.Errorf("find all: %v", all)
		}
		w.props["categoryid.value"] = found[0]
		w.must("CategoryId", "change", nil)
		if w.props["vat.value"] != int64(8) || text(w.props["gross.value"]) != "268.92" {
			t.Errorf("after choosing a category: %v %v", w.props["vat.value"], w.props["gross.value"])
		}
		w.must("Save", "action", save)
	}
	list.must("Products", "open", map[string]any{"row": rows[0].Key})
	if got := a.scalar(`select "CategoryId" from "Products" where "Code" = 'E-010'`); got != int64(3) {
		t.Errorf("saved category: %v", got)
	}
}

func text(v any) string {
	if d, ok := v.(run.Decimal); ok {
		return d.String()
	}
	return ""
}

// TestLogin: passwordVerify checks the password against the record in the database; a message for the window on an error,
// the welcome window on success; changing the password saves a new record from passwordHash and the old password stops
// working.
// REQ: RUN-015, RUN-023
func TestLogin(t *testing.T) {
	a := load(t, "login")
	w, err := a.open("LoginWindow", nil)
	if err != nil {
		t.Fatal(err)
	}
	try := func(login, password string) error {
		w.props["login.value"], w.props["password.value"] = login, password
		return w.in.Handle("SignIn", "click", nil)
	}
	var user *run.UserError
	for _, c := range [][3]string{
		{"nikt", "tajne123", "Nieprawidłowy login lub hasło"},
		{"anna", "Tajne123", "Nieprawidłowy login lub hasło"},
		{"anna", "", "Nieprawidłowy login lub hasło"},
		{"tomasz", "dawne-haslo", "Konto jest wyłączone. Zgłoś się do administratora."},
	} {
		if err := try(c[0], c[1]); !errors.As(err, &user) || user.Text != c[2] || user.Control != "" {
			t.Errorf("%s/%s: %v", c[0], c[1], err)
		}
	}
	if a.userKey != nil || a.scalar(`select count(*) from "Users" where "LastLogin" is not null`) != int64(0) {
		t.Fatal("a refused login signed somebody in or left a trace")
	}
	// the login regardless of upper and lower case and spaces; a password with Polish letters
	if err := try(" Ewa ", "zażółć gęślą"); err != nil {
		t.Fatal(err)
	}
	if a.userName != "Ewa Dąbrowska" || a.userKey == nil || a.restarts != 1 || w.closed {
		t.Errorf("after signing in: %v %q, restarts %d, closed by the machine %v", a.userKey, a.userName, a.restarts, w.closed)
	}
	if got := a.scalar(`select "Login" from "Users" where "LastLogin" is not null`); got != "ewa" {
		t.Errorf("last login: %v", got)
	}
	// the start window reads the signed-in person; changing the password and signing out
	home, err := a.open("HomeWindow", nil)
	if err != nil {
		t.Fatal(err)
	}
	if home.props["fullname.value"] != "Ewa Dąbrowska" || home.props["lastlogin.value"] == nil {
		t.Errorf("home window: %v", home.props)
	}
	home.props["newpassword.value"], home.props["repeatpassword.value"] = "krótkie", "krótkie"
	if err := home.in.Handle("ChangePassword", "click", nil); !errors.As(err, &user) || user.Control != "NewPassword" {
		t.Errorf("short password: %v", err)
	}
	home.props["newpassword.value"], home.props["repeatpassword.value"] = "nowe-hasło-2027", "nowe-haslo-2027"
	if err := home.in.Handle("ChangePassword", "click", nil); !errors.As(err, &user) || user.Control != "RepeatPassword" {
		t.Errorf("different passwords: %v", err)
	}
	home.props["repeatpassword.value"] = "nowe-hasło-2027"
	home.must("ChangePassword", "click", nil)
	home.must("SignOut", "click", nil)
	if a.userKey != nil || a.restarts != 2 {
		t.Errorf("after signing out: %v, restarts %d", a.userKey, a.restarts)
	}
	stored, _ := a.scalar(`select "Password" from "Users" where "Login" = 'ewa'`).(string)
	if !strings.HasPrefix(stored, "pbkdf2-sha256$600000$") || strings.Contains(stored, "nowe") {
		t.Errorf("stored password: %v", stored)
	}
	if w, err = a.open("LoginWindow", nil); err != nil {
		t.Fatal(err)
	}
	if err := try("ewa", "zażółć gęślą"); !errors.As(err, &user) {
		t.Errorf("the old password still works: %v", err)
	}
	if err := try("ewa", "nowe-hasło-2027"); err != nil || a.userName != "Ewa Dąbrowska" {
		t.Errorf("the new password: %v, %q", err, a.userName)
	}
}

// TestRulesAskOnlyWhenDue: a rule with a query asks the database when the window opens, after a save and after a change
// of a field used in the query; an event that does not concern it sends no query.
// REQ: RUN-021
func TestRulesAskOnlyWhenDue(t *testing.T) {
	a := load(t, "issues")
	list, err := a.open("IssuesWindow", nil)
	if err != nil {
		t.Fatal(err)
	}
	if a.queries != 2 {
		t.Errorf("opening the window: %d queries, want one for each of the two rules", a.queries)
	}
	// typing in the search field does not concern the counters
	a.queries = 0
	for _, typed := range []string{"r", "re", "rek"} {
		list.props["search.value"] = typed
		list.must("Search", "change", nil)
	}
	list.must("OnlyOpen", "change", nil)
	if a.queries != 0 {
		t.Errorf("typing in the search field: %d queries, want 0", a.queries)
	}
	// the issue window closed without saving: the counters are computed once, because the window may have changed something
	list.next = func(w *window) { w.must("Cancel", "click", nil) }
	list.must("New", "click", nil)
	if a.queries != 2 {
		t.Errorf("after a window the block waited for: %d queries, want 2", a.queries)
	}
}

// TestOverwriteControl: saving and deleting refuse when somebody else has changed the record since it was read; the
// message names the changed fields, and the other person's change stays in the database.
// REQ: RUN-022
func TestOverwriteControl(t *testing.T) {
	a := load(t, "contacts")
	open := func() *window {
		w, err := a.open("CustomerForm", []any{int64(2)})
		if err != nil {
			t.Fatal(err)
		}
		return w
	}
	first, second, third := open(), open(), open()
	first.props["city.value"] = "Wrocław"
	first.must("Save", "action", save)

	// the second window read the record before this change
	second.props["discount.value"] = run.NewDecimal(99, 0)
	var user *run.UserError
	err := second.in.Handle("Save", "action", save)
	if !errors.As(err, &user) || user.Code != run.ErrConflict || len(user.Detail) != 1 || user.Detail[0] != "Miasto" {
		t.Fatalf("save over someone else's change: %v %+v", err, user)
	}
	if got := a.text(`select "City", "Discount" from "Customers" where "Id" = 2`); got != "Wrocław|0" {
		t.Errorf("the row after a refused save: %v", got)
	}
	if second.closed {
		t.Error("the window closed after a refused save")
	}
	err = second.in.Handle("Delete", "action", map[string]any{"action": "delete"})
	if !errors.As(err, &user) || user.Code != run.ErrConflict {
		t.Errorf("delete over someone else's change: %v", err)
	}
	if got := a.scalar(`select count(*) from "Customers" where "Id" = 2`); got != int64(1) {
		t.Errorf("the row was deleted: %v", got)
	}

	// a window opened after the change saves without obstacles; then the record disappears
	fresh := open()
	fresh.props["discount.value"] = run.NewDecimal(5, 0)
	fresh.must("Save", "action", save)
	gone := open()
	gone.must("Delete", "action", map[string]any{"action": "delete"})

	// the third window has a record that is no longer there: saving refuses, deleting simply closes the window
	err = third.in.Handle("Save", "action", save)
	if !errors.As(err, &user) || user.Code != run.ErrRecordGone {
		t.Errorf("save of a deleted record: %v", err)
	}
	third.must("Delete", "action", map[string]any{"action": "delete"})
	if !third.closed {
		t.Error("delete of a record that is gone leaves the window open")
	}
	if _, err := a.open("CustomerForm", []any{int64(2)}); !errors.As(err, &user) || user.Code != run.ErrRecordGone {
		t.Errorf("opening a deleted record: %v", err)
	}
}

// TestEmptyStoredValues: an empty field written directly by insert or update reaches the database the same way as with
// save: as null, and in a text column not null as an empty text; in a condition an empty text field is an empty text, and
// an empty check box is false (point 135).
// REQ: RUN-017
func TestEmptyStoredValues(t *testing.T) {
	a := loadDir(t, "testdata/stored", "stored")
	w, err := a.open("NotesWindow", nil)
	if err != nil {
		t.Fatal(err)
	}
	row := `select case when "Title" = '' then 'empty' else 'other' end, case when "Body" is null then 'null' else 'set' end, case when "Done" is null then 'null' else 'set' end from "Notes"`
	w.must("Add", "click", nil)
	if got := a.text(row); got != "empty|null|null" {
		t.Errorf("insert of empty fields: %v", got)
	}
	w.must("Count", "click", nil)
	if w.props["found.value"] != int64(1) {
		t.Errorf("empty fields in a condition: %v", w.props["found.value"])
	}
	w.props["title.value"], w.props["body.value"] = "a", "b"
	w.must("Change", "click", nil)
	w.props["title.value"], w.props["body.value"] = nil, nil
	w.must("Change", "click", nil)
	if got := a.text(row); got != "empty|null|null" {
		t.Errorf("update with empty fields: %v", got)
	}
}

// dec reads a decimal number in a test.
func dec(s string) run.Decimal {
	d, ok := run.ParseDecimal(s)
	if !ok {
		panic("not a number: " + s)
	}
	return d
}

// product is the value of a lookup column as the window sends it in a row.
func product(id int64) run.Lookup {
	return run.Lookup{Key: fmt.Sprint(id), Values: map[string]any{"Code": "x"}} // the window gives back the key and the fields shown
}

// TestOrders: an order with its lines. The rows of the detail grid wait in the window and go to the database on save,
// together with the record, in one transaction; a rule of the row computes a column that is not in the database; a change
// of the product suggests the price; cancelling leaves no trace.
// REQ: RUN-024, RUN-025, RUN-026
func TestOrders(t *testing.T) {
	a := load(t, "orders")
	list, err := a.open("OrdersWindow", nil)
	if err != nil {
		t.Fatal(err)
	}
	rows, total, err := list.in.Rows("Orders", run.RowsQuery{Limit: 50, Sort: []run.Sort{{Column: "Number"}}})
	if err != nil || total != 2 || fmt.Sprint(rows[0].Values["Total"]) != "2597" {
		t.Fatalf("orders: %d %v %v", total, rows, err)
	}
	// an existing order: lines from the database, a computed column, the product as the record pointed to
	list.next = func(w *window) {
		lines, n, err := w.in.Rows("Lines", run.RowsQuery{Sort: []run.Sort{{Column: "Price", Desc: true}}})
		if err != nil || n != 2 || fmt.Sprint(lines[0].Values["Value"]) != "2398" || fmt.Sprint(lines[1].Values["Value"]) != "199" {
			t.Fatalf("lines: %d %v %v", n, lines, err)
		}
		if chosen, ok := lines[0].Values["ProductId"].(run.Lookup); !ok || chosen.Key != "4" || chosen.Values["Code"] != "MON-04" {
			t.Errorf("the product of a line: %#v", lines[0].Values["ProductId"])
		}
		// a change of the quantity: the rule computes the value, and the machine writes it into the cell
		key := lines[0].Key
		w.must("Lines", "change", map[string]any{"row": key, "values": map[string]any{"ProductId": product(4), "Quantity": dec("3"), "Price": dec("1199"), "Value": dec("2398")}})
		if fmt.Sprint(w.cells[key]["Value"]) != "3597" {
			t.Errorf("the computed cell: %v", w.cells[key])
		}
		w.must("Lines", "post", map[string]any{"row": key, "values": map[string]any{"ProductId": product(4), "Quantity": dec("3"), "Price": dec("1199"), "Value": dec("3597")}})
		// a new row: a temporary key, the product suggests the price
		w.must("Lines", "newrow", map[string]any{"row": "", "values": map[string]any{"ProductId": nil, "Quantity": nil, "Price": nil, "Value": nil}})
		if len(w.rows) != 1 || w.rows[0] != `Lines ""->"new/1"` {
			t.Fatalf("the new row: %v", w.rows)
		}
		w.must("Lines", "change", map[string]any{"row": "new/1", "values": map[string]any{"ProductId": product(5), "Quantity": dec("2"), "Price": nil, "Value": nil}})
		if fmt.Sprint(w.cells["new/1"]["Price"]) != "259" || fmt.Sprint(w.cells["new/1"]["Value"]) != "518" {
			t.Errorf("the suggested price: %v", w.cells["new/1"])
		}
		w.must("Lines", "post", map[string]any{"row": "new/1", "values": map[string]any{"ProductId": product(5), "Quantity": dec("2"), "Price": dec("259"), "Value": dec("518")}})
		// deleting the second line from the database
		w.must("Lines", "delete", map[string]any{"row": lines[1].Key, "values": lines[1].Values})
		if _, n, _ = w.in.Rows("Lines", run.RowsQuery{}); n != 2 {
			t.Errorf("rows in the window: %d", n)
		}
		// until the save the database sees nothing
		if got := a.text(`select count(*), sum("Quantity") from "OrderLines" where "OrderId" = 1`); got != "2|12" {
			t.Errorf("before save: %v", got)
		}
		w.must("Save", "action", save)
		if !w.closed {
			t.Error("after save the window closes")
		}
	}
	list.must("Orders", "open", map[string]any{"row": rows[0].Key})
	if got := a.text(`select "ProductId", "Quantity", "Price" from "OrderLines" where "OrderId" = 1 order by "ProductId"`); got != "4|3|1199;5|2|259" {
		t.Errorf("after save: %v", got)
	}
	// a new order: without lines a refusal, the lines get the key of the new record
	list.next = func(w *window) {
		w.props["number.value"], w.props["customerid.value"] = "ZAM/2026/003", run.Lookup{Key: "3"}
		var user *run.UserError
		if refused := w.in.Handle("Save", "action", save); !errors.As(refused, &user) || !strings.Contains(user.Text, "pozycj") {
			t.Fatalf("an order without lines: %v", refused)
		}
		w.must("Lines", "newrow", map[string]any{"row": "", "values": map[string]any{}})
		key := w.rows[len(w.rows)-1]
		key = key[strings.LastIndex(key, `->"`)+3 : len(key)-1]
		w.must("Lines", "post", map[string]any{"row": key, "values": map[string]any{"ProductId": product(2), "Quantity": dec("4"), "Price": dec("89"), "Value": dec("356")}})
		w.must("Save", "action", save)
	}
	list.must("New", "click", nil)
	if got := a.text(`select o."Number", l."ProductId", l."Quantity" from "OrderLines" l join "Orders" o on o."Id" = l."OrderId" where o."CustomerId" = 3`); got != "ZAM/2026/003|2|4" {
		t.Errorf("the new order: %v", got)
	}
	// cancelling: the changes of rows are lost
	list.next = func(w *window) {
		lines, _, _ := w.in.Rows("Lines", run.RowsQuery{})
		w.must("Lines", "delete", map[string]any{"row": lines[0].Key, "values": lines[0].Values})
		w.must("Cancel", "action", map[string]any{"action": "cancel"})
	}
	list.must("Orders", "open", map[string]any{"row": rows[1].Key})
	if got := a.scalar(`select count(*) from "OrderLines" where "OrderId" = 2`); got != int64(1) {
		t.Errorf("after cancel: %v", got)
	}
}

// TestInvoices: a rule of the row calls a function from another file, fill copies the price and the rate from the product,
// the number of the invoice is made on save in the same transaction as the lines, and fail in before save rolls back
// everything.
// REQ: RUN-024, RUN-025, RUN-026, RUN-032
func TestInvoices(t *testing.T) {
	a := load(t, "invoices")
	w, err := a.open("InvoiceForm", []any{int64(2)})
	if err != nil {
		t.Fatal(err)
	}
	lines, n, err := w.in.Rows("Lines", run.RowsQuery{})
	if err != nil || n != 2 || fmt.Sprint(lines[0].Values["Net"], lines[0].Values["Gross"], lines[1].Values["Gross"]) != "99.5 122.39 84" {
		t.Fatalf("lines: %d %v %v", n, lines, err)
	}
	// a new invoice: fill takes the price and the rate from the product, the rules compute net and gross
	w, err = a.open("InvoiceForm", nil)
	if err != nil {
		t.Fatal(err)
	}
	// choosing a customer: fill writes their payment term into a field of the window and does not touch the key of the invoice
	w.props["customerid.value"] = run.Lookup{Key: "2"}
	w.must("CustomerId", "change", nil)
	if got := fmt.Sprint(w.props["paydays.value"]); got != "30" {
		t.Fatalf("pay days filled from the customer: %v", got)
	}
	w.props["customerid.value"], w.props["paydays.value"] = run.Lookup{Key: "3"}, int64(7)
	empty := map[string]any{"ProductId": nil, "Quantity": nil, "Price": nil, "VatRate": nil, "Net": nil, "Gross": nil}
	w.must("Lines", "newrow", map[string]any{"row": "", "values": empty})
	w.must("Lines", "change", map[string]any{"row": "new/1", "values": map[string]any{"ProductId": product(3), "Quantity": dec("3"), "Price": nil, "VatRate": nil, "Net": nil, "Gross": nil}})
	if got := fmt.Sprint(w.cells["new/1"]["Price"], w.cells["new/1"]["VatRate"], w.cells["new/1"]["Net"], w.cells["new/1"]["Gross"]); got != "40 5 120 126" {
		t.Fatalf("the filled row: %v", got)
	}
	w.must("Lines", "post", map[string]any{"row": "new/1", "values": map[string]any{"ProductId": product(3), "Quantity": dec("3"), "Price": dec("40"), "VatRate": dec("5"), "Net": dec("120"), "Gross": dec("126")}})
	// a refusal in before save: the counter of numbers and the lines do not stay in the database
	w.props["paiddate.value"] = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	var user *run.UserError
	if refused := w.in.Handle("Save", "action", save); !errors.As(refused, &user) || user.Control != "PaidDate" {
		t.Fatalf("paid before issued: %v", refused)
	}
	if got := a.text(`select (select "Value" from "Counters"), (select count(*) from "InvoiceLines")`); got != "2|3" {
		t.Errorf("after a refused save: %v", got)
	}
	w.props["paiddate.value"] = nil
	w.must("Save", "action", save)
	if got := a.text(`select i."Number", i."DueDate", l."Quantity", l."Price", l."VatRate" from "Invoices" i join "InvoiceLines" l on l."InvoiceId" = i."Id" where i."CustomerId" = 3`); got != "FV/2026/3|2026-12-27|3|40|5" {
		t.Errorf("the saved invoice: %v", got)
	}
}

// TestInvoiceDelete: before delete asks for .old, the date in the database, and not for what the user has just typed.
// REQ: RUN-051
func TestInvoiceDelete(t *testing.T) {
	a := load(t, "invoices")
	del := map[string]any{"action": "delete"}
	paid := a.text(`select min("Id") from "Invoices" where "PaidDate" is not null`)
	unpaid := a.text(`select min("Id") from "Invoices" where "PaidDate" is null`)
	for _, c := range []struct {
		id      string
		typed   any
		refused bool
	}{{paid, nil, true}, {unpaid, time.Date(2026, 12, 28, 0, 0, 0, 0, time.UTC), false}} {
		id, err := strconv.ParseInt(c.id, 10, 64)
		if err != nil {
			t.Fatal(err)
		}
		w, err := a.open("InvoiceForm", []any{id})
		if err != nil {
			t.Fatal(err)
		}
		w.props["paiddate.value"] = c.typed
		err = w.in.Handle("Delete", "action", del)
		if refused := errors.As(err, new(*run.UserError)); refused != c.refused || !refused && err != nil {
			t.Errorf("deleting invoice %s: %v", c.id, err)
		}
		if left := a.text(`select count(*) from "Invoices" where "Id" = ` + c.id); (left == "1") != c.refused {
			t.Errorf("invoice %s: %s left", c.id, left)
		}
	}
}

// TestShopCategories: a grid bound directly to a table saves a row at once: a new one gets its key from the database,
// a change goes as an update, and before delete can refuse.
// REQ: RUN-027
func TestShopCategories(t *testing.T) {
	a := load(t, "shop")
	w, err := a.open("CategoriesWindow", nil)
	if err != nil {
		t.Fatal(err)
	}
	rows, n, err := w.in.Rows("Categories", run.RowsQuery{Sort: []run.Sort{{Column: "Name"}}})
	if err != nil || n != 3 || rows[0].Values["Name"] != "Akcesoria" {
		t.Fatalf("categories: %d %v %v", n, rows, err)
	}
	w.must("Categories", "newrow", map[string]any{"row": "", "values": map[string]any{"Name": "", "Active": false}})
	if w.cells["new/1"]["Active"] != true {
		t.Errorf("the default of the schema in a new row: %v", w.cells["new/1"])
	}
	w.must("Categories", "post", map[string]any{"row": "new/1", "values": map[string]any{"Name": "Kable", "Active": true}})
	if got := a.text(`select "Id", "Active" from "Categories" where "Name" = 'Kable'`); got != "4|1" {
		t.Errorf("the inserted row: %v", got)
	}
	if w.rows[len(w.rows)-1] != `Categories "new/1"->"4"` {
		t.Errorf("the key the database gave: %v", w.rows)
	}
	// a change of a row that has just been made, and of a row from the database
	w.must("Categories", "post", map[string]any{"row": "4", "values": map[string]any{"Name": "Kable i przewody", "Active": true}})
	w.must("Categories", "post", map[string]any{"row": rows[0].Key, "values": map[string]any{"Name": "Akcesoria", "Active": false}})
	if got := a.text(`select "Name", "Active" from "Categories" order by "Id"`); got != "Akcesoria|0;Monitory|1;Wyprzedaż|0;Kable i przewody|1" {
		t.Errorf("after the changes: %v", got)
	}
	var user *run.UserError
	if refused := w.in.Handle("Categories", "delete", map[string]any{"row": rows[0].Key, "values": rows[0].Values}); !errors.As(refused, &user) || !strings.Contains(user.Text, "2 towarów") {
		t.Fatalf("a category in use: %v", refused)
	}
	w.must("Categories", "delete", map[string]any{"row": "4", "values": map[string]any{"Name": "Kable i przewody", "Active": true}})
	if got := a.scalar(`select count(*) from "Categories"`); got != int64(3) {
		t.Errorf("after the delete: %v", got)
	}
}

// TestSchemaChecksAndIndexes: the check conditions, the unique of a table and the indexes from the schema file reach the
// SQLite database, and the database enforces them.
// REQ: SCH-007
func TestSchemaChecksAndIndexes(t *testing.T) {
	s, errs := schema.Parse([]byte(`schema for sqlite;
create table Lines (
    Id       int primary key auto,
    Code     text not null,
    Part     int not null,
    Quantity decimal(12,3) not null check (Quantity > 0),
    State    text constraint LinesState check (State in ('new', 'it''s') or State is null),
    Paid     bool not null default false,
    unique (Code, Part),
    check (not (Paid = true and Quantity not between 1 and 10))
);
create index LinesByState on Lines (State);
create unique index LinesByPart on Lines (Part, Code);
`), schema.Options{})
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.SetMaxOpenConns(1)
	for _, stmt := range sqldb.CreateSQLite(s) {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
	}
	insert := `insert into "Lines" ("Code", "Part", "Quantity", "State", "Paid") values (?, ?, ?, ?, ?)`
	cases := []struct {
		name string
		args []any
		ok   bool
	}{
		{"a good row", []any{"A", 1, 2.5, "new", 1}, true},
		{"an empty state", []any{"A", 2, 0.5, nil, 0}, true},
		{"a text with an apostrophe", []any{"A", 3, 1, "it's", 0}, true},
		{"quantity not above zero", []any{"B", 1, 0, "new", 0}, false},
		{"a state outside the list", []any{"B", 2, 1, "old", 0}, false},
		{"paid and outside the range", []any{"B", 3, 11, "new", 1}, false},
		{"the same code and part twice", []any{"A", 1, 1, "new", 0}, false},
	}
	for _, c := range cases {
		if _, err := db.Exec(insert, c.args...); (err == nil) != c.ok {
			t.Errorf("%s: %v", c.name, err)
		}
	}
	var n int
	if err := db.QueryRow(`select count(*) from sqlite_master where type = 'index' and name in ('LinesByState', 'LinesByPart')`).Scan(&n); err != nil || n != 2 {
		t.Errorf("indexes in the database: %d, %v", n, err)
	}
	if _, err := db.Exec(insert, "B", 4, 1, "nope", 0); err == nil || !strings.Contains(err.Error(), "LinesState") {
		t.Errorf("the error of a named check should carry its name: %v", err)
	}
}

// TestSeedHoldsOnlyRows: seed.sql is rows and nothing else; everything else, also added after a semicolon, is rejected
// and does not reach the database.
func TestSeedHoldsOnlyRows(t *testing.T) {
	db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "s.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`create table "T" ("Id" integer primary key, "Name" text, "Price" real, "On" integer)`); err != nil {
		t.Fatal(err)
	}
	good := "-- wiersze\ninsert into T (Name, Price, \"On\") values ('It''s; ok', 1.5, true),\n  ('b -- nie komentarz', -2, null);\nINSERT INTO \"T\" values (9, 'c', 0, false)"
	if err := program.Seed(db, good); err != nil {
		t.Fatal(err)
	}
	var n int
	var name string
	if err := db.QueryRow(`select count(*), min("Name") from "T"`).Scan(&n, &name); err != nil || n != 3 || name != "It's; ok" {
		t.Fatalf("rows = %d, first name = %q, err = %v", n, name, err)
	}
	other := filepath.Join(t.TempDir(), "other.db")
	for _, bad := range []string{
		"attach database '" + other + "' as o;",
		"insert into T (Name) values ('x'); attach database '" + other + "' as o;",
		"insert into T (Name) values ('x') ; vacuum into '" + other + "';",
		"pragma writable_schema = 1;",
		"insert into T (Name) select 'x';",
		"insert into T (Name) values (lower('X'));",
		"insert into T (Name) values ('x', 'y');",
		"insert into T (Name) values ('x'",
		"update T set Name = 'x';",
	} {
		if err := program.Seed(db, bad); err == nil {
			t.Errorf("%s: no error", bad)
		}
		if _, err := os.Stat(other); err == nil {
			t.Fatalf("%s: wrote another file", bad)
		}
	}
}

// TestQueryLimit: a query longer than the limit is interrupted, a shorter one works as usual.
func TestQueryLimit(t *testing.T) {
	db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "q.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	tx, err := sqldb.NewLimited(db, 100*time.Millisecond).Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, rows, err := tx.Query("select 1", nil); err != nil || len(rows) != 1 {
		t.Fatalf("short query: %v %v", rows, err)
	}
	start := time.Now()
	_, _, err = tx.Query("with recursive c(x) as (select 1 union all select x + 1 from c) select count(*) from c", nil)
	if err == nil {
		t.Fatal("the endless query returned")
	}
	if took := time.Since(start); took > 5*time.Second {
		t.Errorf("interrupted after %v", took)
	}
}

// TestOpenRemovesUnfinishedDatabase: when seed.sql is rejected, the database file created a moment ago disappears, so the
// next opening reports the same error, and after a correction it creates a database with data.
func TestOpenRemovesUnfinishedDatabase(t *testing.T) {
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(filepath.Join("..", "..", "..", "examples", "contacts"))); err != nil {
		t.Fatal(err)
	}
	old, _ := filepath.Glob(filepath.Join(dir, "*.db*"))
	for _, f := range old {
		os.Remove(f)
	}
	loaded, _, err := check.Load(os.DirFS(dir), check.Options{Forms: sformbind.Read})
	if err != nil {
		t.Fatal(err)
	}
	seed := filepath.Join(dir, "seed.sql")
	good, err := os.ReadFile(seed)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(seed, append(good, []byte("\npragma writable_schema = 1;\n")...), 0o644); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if db, err := program.Open(dir, loaded); err == nil {
			db.Close()
			t.Fatal("a refused seed file gave a database")
		}
		if left, _ := filepath.Glob(filepath.Join(dir, "*.db*")); len(left) > 0 {
			t.Fatalf("left behind: %v", left)
		}
	}
	if err := os.WriteFile(seed, good, 0o644); err != nil {
		t.Fatal(err)
	}
	db, err := program.Open(dir, loaded)
	if err != nil {
		t.Fatal(err)
	}
	db.Close()
}

// TestEveryBrowser: at the request of the tool a program without signing in also tells browsers apart: each gets a cookie
// and windows of its own. Without this request there is no cookie.
func TestEveryBrowser(t *testing.T) {
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(filepath.Join("..", "..", "..", "examples", "contacts"))); err != nil {
		t.Fatal(err)
	}
	for _, every := range []bool{false, true} {
		store := program.NewSessions("/run/")
		p := &program.Program{Dir: dir, Owner: store.Owner, Sessions: store.Use, EveryBrowser: every}
		h, err := p.Build()
		if err != nil {
			t.Fatal(err)
		}
		h = store.Wrap(h)
		open := func(cookie *http.Cookie) (*http.Cookie, string) {
			r := httptest.NewRequest("GET", "/", nil)
			if cookie != nil {
				r.AddCookie(cookie)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, r)
			for _, c := range rec.Result().Cookies() {
				cookie = c
			}
			return cookie, rec.Header().Get("Location")
		}
		first, _ := open(nil)
		second, _ := open(nil)
		p.Close()
		if !every {
			if first != nil {
				t.Errorf("a cookie without EveryBrowser: %v", first)
			}
			continue
		}
		if first == nil || second == nil || first.Value == second.Value || first.Path != "/run/" {
			t.Fatalf("cookies: %v and %v", first, second)
		}
		if again, _ := open(first); again.Value != first.Value {
			t.Errorf("the browser got another session: %v", again)
		}
	}
}

// TestGridOrder: without sorting in the grid the order from the author's query applies; when the user sorts, ties are
// settled by the primary key, so pages neither lose nor repeat rows; the filter works with both forms.
// REQ: RUN-033
func TestGridOrder(t *testing.T) {
	a := loadDir(t, "testdata/browse", "browse")
	list, err := a.open("ItemsWindow", nil)
	if err != nil {
		t.Fatal(err)
	}
	names := func(q run.RowsQuery) string {
		t.Helper()
		var out []string
		for {
			rows, total, err := list.in.Rows("Items", q)
			if err != nil || total == 0 {
				t.Fatalf("rows: %d %v", total, err)
			}
			for _, r := range rows {
				out = append(out, fmt.Sprint(r.Values["Name"]))
			}
			q.Offset += len(rows)
			if q.Limit == 0 || len(rows) == 0 || q.Offset >= total {
				return strings.Join(out, " ")
			}
		}
	}
	if got := names(run.RowsQuery{Limit: 2}); got != "Gamma Epsilon Delta Beta Alfa" {
		t.Errorf("the order of the author: %s", got)
	}
	if got := names(run.RowsQuery{Limit: 2, Sort: []run.Sort{{Column: "Grp"}}}); got != "Alfa Gamma Delta Beta Epsilon" {
		t.Errorf("sorted by the user, ties by the key: %s", got)
	}
	if got := names(run.RowsQuery{Limit: 2, Sort: []run.Sort{{Column: "Grp", Desc: true}}}); got != "Delta Beta Epsilon Alfa Gamma" {
		t.Errorf("sorted down, ties by the key: %s", got)
	}
	b := []run.Filter{{Column: "Grp", Value: "b"}}
	if got := names(run.RowsQuery{Filters: b}); got != "Epsilon Delta Beta" {
		t.Errorf("filter with the order of the author: %s", got)
	}
	if got := names(run.RowsQuery{Filters: b, Sort: []run.Sort{{Column: "Name"}}}); got != "Beta Delta Epsilon" {
		t.Errorf("filter with a sort: %s", got)
	}
}

// TestNavigation: first, prior, next and last walk through the table of the window in the order of the key; at the end the
// window stays on its record; before can stop it, after sees the new record; an unsaved change stops the move.
// REQ: RUN-034, RUN-035
func TestNavigation(t *testing.T) {
	a := loadDir(t, "testdata/browse", "browse")
	w, err := a.open("ItemForm", []any{int64(2)})
	if err != nil {
		t.Fatal(err)
	}
	move := func(action string) error { return w.in.Handle("", "action", map[string]any{"action": action}) }
	for _, step := range []struct{ action, want string }{
		{"next", "Beta"}, {"next", "Gamma"}, {"prior", "Beta"}, {"first", "Delta"}, {"prior", "Delta"},
		{"last", "Epsilon"}, {"next", "Epsilon"}, {"prior", "Gamma"},
	} {
		if err := move(step.action); err != nil || w.props["name.value"] != step.want {
			t.Fatalf("%s: %v, want %s (%v)", step.action, w.props["name.value"], step.want, err)
		}
	}
	// "after next" ran after every successful move forward, and not at the end of the table
	if got := fmt.Sprint(w.props["seen.value"]); got != "2" {
		t.Errorf("after next ran %s times, want 2", got)
	}
	w.props["seen.value"] = nil
	w.props["name.value"] = "Changed"
	var user *run.UserError
	if err := move("next"); !errors.As(err, &user) || user.Code != run.ErrUnsaved || w.props["name.value"] != "Changed" {
		t.Fatalf("a move with unsaved changes: %v", err)
	}
	w.props["name.value"] = "Stop"
	if err := move("next"); !errors.As(err, &user) || user.Code == run.ErrUnsaved {
		t.Fatalf("before next did not stop the move: %v", err)
	}
	w.must("", "action", save)
	if err := move("first"); err != nil || w.props["name.value"] != "Delta" {
		t.Fatalf("first after save: %v %v", w.props["name.value"], err)
	}
	// autosave: the move saves the change; a refusal in before save also stops the move
	auto, err := a.open("AutoForm", []any{int64(2)})
	if err != nil {
		t.Fatal(err)
	}
	next := map[string]any{"action": "next"}
	auto.props["name.value"] = "Alfa 2"
	auto.must("", "action", next)
	if got := a.scalar(`select "Name" from "Items" where "Id" = 2`); got != "Alfa 2" || auto.props["name.value"] != "Beta" {
		t.Fatalf("autosave: saved %v, now on %v", got, auto.props["name.value"])
	}
	auto.props["name.value"] = "Bad"
	if err := auto.in.Handle("", "action", next); !errors.As(err, &user) || user.Control != "Name" || a.scalar(`select "Name" from "Items" where "Id" = 3`) != "Beta" {
		t.Fatalf("autosave refused by before save: %v", err)
	}
	// a new record: "prior" goes to the last one
	fresh, err := a.open("ItemForm", nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := fresh.in.Handle("", "action", map[string]any{"action": "prior"}); err != nil || fresh.props["name.value"] != "Epsilon" {
		t.Fatalf("prior from a new record: %v %v", fresh.props["name.value"], err)
	}
	// a window with a lookup field, dates and lines: a record that was read does not pass for a changed one
	inv := load(t, "invoices")
	doc, err := inv.open("InvoiceForm", []any{int64(1)})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := doc.in.Rows("Lines", run.RowsQuery{}); err != nil {
		t.Fatal(err)
	}
	if err := doc.in.Handle("", "action", map[string]any{"action": "next"}); err != nil || doc.props["number.value"] != "FV/2026/2" {
		t.Fatalf("next invoice: %v %v", doc.props["number.value"], err)
	}
	if lines, n, err := doc.in.Rows("Lines", run.RowsQuery{}); err != nil || n != 2 {
		t.Fatalf("lines of the next invoice: %d %v %v", n, lines, err)
	}
}

// TestCards: the start window moves to the first card in "on show"; a move saves the changed card, and a refusal in
// "before save" stops it together with the save.
// REQ: RUN-034, RUN-035
func TestCards(t *testing.T) {
	a := load(t, "cards")
	w, err := a.open("CardForm", nil)
	if err != nil {
		t.Fatal(err)
	}
	w.must("", "show", nil)
	if w.props["title.value"] != "Lalka" || w.props["position.value"] != "Karta 1 z 5" {
		t.Fatalf("the first card: %v, %v", w.props["title.value"], w.props["position.value"])
	}
	next := map[string]any{"action": "next"}
	w.props["shelf.value"] = "Z9"
	w.must("", "action", next)
	if got := a.scalar(`select "Shelf" from "Books" where "Id" = 1`); got != "Z9" || w.props["title.value"] != "Solaris" {
		t.Fatalf("autosave on the way: shelf %v, now on %v", got, w.props["title.value"])
	}
	// a non-modal caption: after save writes it into a field of the status bar, without a window
	// REQ: RUN-039
	if w.props["info.text"] != "Zapisano kartę Lalka" || w.props["info.tone"] != "success" || len(w.messages) != 0 {
		t.Errorf("the status bar after save: %v, %v; messages %+v", w.props["info.text"], w.props["info.tone"], w.messages)
	}
	// a message from after save: the text from the moment of the statement (the saved card), shown after the save
	// REQ: RUN-038
	w.props["year.value"] = nil
	w.must("", "action", next)
	want := run.Message{Kind: "warning", Text: "Karta Solaris nie ma roku wydania", Title: "Kartoteka", Skip: "CardForm: Karta {} nie ma roku wydania"}
	if len(w.messages) != 1 || w.messages[0] != want || w.props["title.value"] != "Ferdydurke" {
		t.Errorf("message after save: %+v, now on %v", w.messages, w.props["title.value"])
	}
	w.props["year.value"] = int64(2999)
	var user *run.UserError
	if err := w.in.Handle("", "action", next); !errors.As(err, &user) || user.Control != "Year" || w.props["title.value"] != "Ferdydurke" {
		t.Fatalf("a card that cannot be saved: %v", err)
	}
	if len(w.messages) != 1 {
		t.Errorf("a refused save showed a message: %+v", w.messages)
	}
}

// TestRanBlocks: the machine gives the blocks of the script that the last event ran, with the file and the line, and a
// message from fail carries the line of its statement.
// REQ: RUN-036
func TestRanBlocks(t *testing.T) {
	a := load(t, "contacts")
	list, err := a.open("CustomersWindow", nil)
	if err != nil {
		t.Fatal(err)
	}
	list.must("New", "click", nil)
	ran := list.in.Ran()
	if len(ran) != 1 || ran[0].Name != "on click [New]" || ran[0].File != "CustomersWindow.slogic" || ran[0].Line != 16 {
		t.Fatalf("blocks of the click: %+v", ran)
	}
	form := list.opened[0]
	form.props["name.value"], form.props["taxid.value"] = "Zeta", "123"
	var user *run.UserError
	err = form.in.Handle("Save", "action", map[string]any{"action": "save"})
	if !errors.As(err, &user) || user.File != "CustomerForm.slogic" || user.Line != 14 {
		t.Fatalf("fail without its place: %+v", user)
	}
	if ran := form.in.Ran(); len(ran) != 1 || ran[0].Name != "before save" || ran[0].Line != 12 {
		t.Errorf("blocks of the refused save: %+v", ran)
	}

	// rules of the window and rules of the row: every block once, although there are several rules
	h, err := load(t, "hello").open("Hello", nil)
	if err != nil {
		t.Fatal(err)
	}
	if ran := h.in.Ran(); len(ran) != 1 || ran[0].Name != "rules" || ran[0].File != "Hello.slogic" || ran[0].Line != 6 {
		t.Errorf("blocks of create: %+v", ran)
	}
}

// TestTrace: the tool gets the entries of the debugging log as data, also without -debug and without <debug> in the
// form: the introduction and the event create of the start window with the block of rules.
// REQ: RUN-036
func TestTrace(t *testing.T) {
	var mu sync.Mutex
	var got []sformbind.DebugEvent
	p := &program.Program{Dir: "../../../examples/hello", Trace: func(e sformbind.DebugEvent) {
		mu.Lock()
		got = append(got, e)
		mu.Unlock()
	}}
	defer p.Close()
	app, err := p.Build()
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(app)
	defer server.Close()
	res, err := http.Get(server.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(res.Body)
	res.Body.Close()
	mu.Lock()
	defer mu.Unlock()
	if len(got) < 2 || got[0].Kind != sformbind.DebugIntro || !strings.Contains(got[0].Text, "Hello.slogic") {
		t.Fatalf("entries: %+v", got)
	}
	e := got[1]
	if e.Kind != sformbind.DebugHandle || e.Window != "Hello" || e.Event != "create" || e.Time.IsZero() ||
		len(e.Blocks) != 1 || e.Blocks[0].Name != "rules" || e.Blocks[0].Line != 6 {
		t.Errorf("create: %+v", e)
	}
	if strings.Contains(string(body), "slogic: program") {
		t.Error("the log shows in the window without Debug")
	}
}

// TestLang: the language of the form library and of the messages of the machine is given by app.slogic, without the line
// language it is English, and Program.Lang takes precedence; English also works after Polish in the same process.
//
// REQ: NAME-006
func TestLang(t *testing.T) {
	old := sformbind.Language
	defer func() { sformbind.Language = old }()
	for _, c := range []struct{ file, lang, want string }{
		{"", "", "en"}, {"language pl;", "", "pl"}, {"language en;", "", "en"}, {"language pl;", "en", "en"}, {"", "pl", "pl"},
	} {
		dir := t.TempDir()
		if err := os.CopyFS(dir, os.DirFS("../../../examples/hello")); err != nil {
			t.Fatal(err)
		}
		if err := os.Remove(filepath.Join(dir, "app.slogic")); err != nil {
			t.Fatal(err)
		}
		if c.file != "" {
			if err := os.WriteFile(filepath.Join(dir, "app.slogic"), []byte(c.file+"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		p := &program.Program{Dir: dir, Lang: c.lang}
		app, err := p.Build()
		if err != nil {
			t.Fatal(err)
		}
		server := httptest.NewServer(app)
		res, err := http.Get(server.URL + "/")
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(res.Body)
		res.Body.Close()
		server.Close()
		p.Close()
		if !strings.Contains(string(body), `lang="`+c.want+`"`) || sformbind.Language != c.want {
			t.Errorf("%q, Lang %q: the messages are in %q, the page: %.300s", c.file, c.lang, sformbind.Language, body)
		}
	}
}

// TestNotes: a markdown note and a mermaid diagram in a form of the program reach the page as HTML and a drawing; the
// converter is connected by the package program (ADR 0001 point 174).
//
// REQ: RUN-040
func TestNotes(t *testing.T) {
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(filepath.Join("..", "..", "..", "examples", "hello"))); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "Hello.sform.xml")
	form, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	notes := "<note format=\"markdown\">\n    Tekst **mocny**.\n\n    ```mermaid\n    flowchart LR\n      A --> B\n    ```\n  </note>\n" +
		"  <note format=\"mermaid\">\n    flowchart LR\n      C --> D\n  </note>\n  <note format=\"mermaid\">to nie jest diagram</note>\n</form>"
	if err := os.WriteFile(file, []byte(strings.Replace(string(form), "</form>", notes, 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	p := &program.Program{Dir: dir}
	h, err := p.Build()
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	path := "/"
	var body string
	for range 3 {
		rec := httptest.NewRecorder()
		r := httptest.NewRequest("GET", path, nil)
		r.Host = "127.0.0.1:8770" // a program without signing in serves only its own machine
		h.ServeHTTP(rec, r)
		if next := rec.Header().Get("Location"); next != "" {
			path += next // an address relative to the current directory
			continue
		}
		body = rec.Body.String()
		break
	}
	if !strings.Contains(body, "<strong>mocny</strong>") || strings.Count(body, `<figure class="slogic-diagram"><svg`) != 2 {
		t.Errorf("the notes are not drawn:\n%s", body)
	}
	// a diagram with an error stays as code with a message and does not break the page
	if strings.Count(body, `class="slogic-diagram-error"`) != 1 || !strings.Contains(body, "to nie jest diagram") {
		t.Errorf("a wrong diagram is not shown as its source:\n%s", body)
	}
}

// small writes a program from the given files into a temporary directory and reads it like an example.
func small(t *testing.T, name string, files map[string]string) *app {
	t.Helper()
	dir := t.TempDir()
	for file, text := range files {
		if err := os.WriteFile(filepath.Join(dir, file), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return loadDir(t, dir, name)
}

// TestGridLoopOrder: a loop over a grid goes in the order of the page shown, and not in the order of the keys as texts
// (1, 10, 11, 12, 2, …).
//
// REQ: RUN-041
func TestGridLoopOrder(t *testing.T) {
	seed := ""
	for i := 1; i <= 12; i++ {
		seed += fmt.Sprintf("insert into \"Items\" (\"Id\", \"Name\") values (%d, 'n%02d');\n", i, i)
	}
	a := small(t, "looporder", map[string]string{
		"app.slogic":  "database \"loop.db\" schema \"schema.sql\";\nstart [W];\n",
		"schema.sql":  "schema for sqlite;\ncreate table Items (Id int primary key, Name text not null);\n",
		"seed.sql":    seed,
		"W.sform.xml": `<form name="W"><grid name="Items"><column field="Id"/><column field="Name"/></grid><edit name="Out"/><button name="Go" caption="go"/></form>`,
		"W.slogic": `form [W];
grid [Items] for sql(select Id, Name from Items);
on click in [Go] {
  let $all = "";
  for $row in [Items] { $all = "{$all}{$row.Id},"; }
  [Out] = $all;
}
`,
	})
	w, err := a.open("W", nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		sort run.Sort
		want string
	}{
		{run.Sort{Column: "Id"}, "1,2,3,4,5,6,7,8,9,10,11,12,"},
		{run.Sort{Column: "Name", Desc: true}, "12,11,10,9,8,7,6,5,4,3,2,1,"},
	} {
		if _, _, err := w.in.Rows("Items", run.RowsQuery{Sort: []run.Sort{c.sort}}); err != nil {
			t.Fatal(err)
		}
		w.must("Go", "click", nil)
		if got := w.props["out.value"]; got != c.want {
			t.Errorf("sorted by %v: %v, want %v", c.sort, got, c.want)
		}
	}
}

// TestGridDeleteOverwriteControl: deleting a row of a grid refuses when somebody else has changed it since it was shown,
// and a row that is no longer there is deleted as if it succeeded (point 142).
//
// REQ: RUN-022
func TestGridDeleteOverwriteControl(t *testing.T) {
	a := small(t, "griddelete", map[string]string{
		"app.slogic":  "database \"d.db\" schema \"schema.sql\";\nstart [W];\n",
		"schema.sql":  "schema for sqlite;\ncreate table Items (Id int primary key, Name text not null);\n",
		"seed.sql":    "insert into \"Items\" (\"Id\", \"Name\") values (1, 'a');\ninsert into \"Items\" (\"Id\", \"Name\") values (2, 'b');\ninsert into \"Items\" (\"Id\", \"Name\") values (3, 'c');\n",
		"W.sform.xml": `<form name="W"><grid name="Items" editable="true"><column field="Id"/><column field="Name"/></grid></form>`,
		"W.slogic":    "form [W];\ngrid [Items] for @Items;\n",
	})
	w, err := a.open("W", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := w.in.Rows("Items", run.RowsQuery{}); err != nil {
		t.Fatal(err)
	}
	for _, change := range []string{`update "Items" set "Name" = 'other' where "Id" = 1`, `delete from "Items" where "Id" = 2`} {
		if a.engine == "mysql" {
			change = strings.ReplaceAll(change, `"`, "`")
		}
		if _, err := a.db.Exec(change); err != nil {
			t.Fatal(err)
		}
	}
	var user *run.UserError
	if err := w.in.Handle("Items", "delete", map[string]any{"row": "1"}); !errors.As(err, &user) || user.Code != run.ErrConflict {
		t.Errorf("delete of a row someone else changed: %v", err)
	}
	if got := a.scalar(`select count(*) from "Items" where "Id" = 1`); got != int64(1) {
		t.Errorf("the changed row was deleted: %v", got)
	}
	w.must("Items", "delete", map[string]any{"row": "2"})
	w.must("Items", "delete", map[string]any{"row": "3"})
	if got := a.scalar(`select count(*) from "Items"`); got != int64(1) {
		t.Errorf("rows left: %v, want 1", got)
	}
}

// TestUnreadableNumber: a value from the database that cannot be read as the number of the column stops the event with
// a database error; the program does not go on computing with zero.
//
// REQ: RUN-042
func TestUnreadableNumber(t *testing.T) {
	if liveEngine() != "sqlite" {
		t.Skip("only SQLite stores a text in a number column")
	}
	a := small(t, "badnumber", map[string]string{
		"app.slogic":  "database \"d.db\" schema \"schema.sql\";\nstart [W];\n",
		"schema.sql":  "schema for sqlite;\ncreate table Items (Id int primary key, Count int, Price decimal(10,2));\n",
		"seed.sql":    "insert into \"Items\" (\"Id\", \"Count\", \"Price\") values (1, 3, 2.50);\n",
		"W.sform.xml": `<form name="W"><number name="Count"/><number name="Price"/><button name="Go" caption="go"/></form>`,
		"W.slogic": `form [W];
on click in [Go] {
  [Count] = sql(select Count from Items where Id = 1);
  [Price] = sql(select Price from Items where Id = 1);
}
`,
	})
	w, err := a.open("W", nil)
	if err != nil {
		t.Fatal(err)
	}
	w.must("Go", "click", nil)
	if w.props["count.value"] != int64(3) || text(w.props["price.value"]) != "2.5" {
		t.Fatalf("numbers: %v %v", w.props["count.value"], w.props["price.value"])
	}
	for _, change := range []string{`update "Items" set "Count" = 'many'`, `update "Items" set "Count" = 3, "Price" = 'cheap'`, `update "Items" set "Price" = 1, "Count" = 2.5`} {
		if _, err := a.db.Exec(change); err != nil {
			t.Fatal(err)
		}
		var failed *run.Error
		if err := w.in.Handle("Go", "click", nil); !errors.As(err, &failed) || failed.Code != run.ErrDatabase {
			t.Errorf("%s: %v, want an error of the database", change, err)
		}
	}
}

// TestFilterTextIsLiteral: the characters % and _ in a text the user looks for in a column mean themselves, and the
// search still ignores upper and lower case.
//
// REQ: RUN-043
func TestFilterTextIsLiteral(t *testing.T) {
	a := load(t, "contacts")
	list, err := a.open("CustomersWindow", nil)
	if err != nil {
		t.Fatal(err)
	}
	_, all, err := list.in.Rows("Customers", run.RowsQuery{})
	if err != nil || all < 3 {
		t.Fatalf("rows: %d %v", all, err)
	}
	for typed, want := range map[string]int{"%": 0, "_": 0, "a%a": 0, "!": 0, "ALFA": 1, "łódź": 1} {
		column := "Name"
		if typed == "łódź" {
			column = "City"
		}
		_, n, err := list.in.Rows("Customers", run.RowsQuery{Filters: []run.Filter{{Column: column, Op: "contains", Value: typed}}})
		if err != nil || n != want {
			t.Errorf("contains %q: %d rows, want %d (%v)", typed, n, want, err)
		}
	}
}

// TestSchemaChangesEngine: a schema that changed its engine between builds does not get the database opened for the
// previous one; a tool without servers refuses explicitly.
//
// REQ: RUN-044
func TestSchemaChangesEngine(t *testing.T) {
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(filepath.Join("..", "..", "..", "examples", "contacts"))); err != nil {
		t.Fatal(err)
	}
	p := &program.Program{Dir: dir}
	if _, err := p.Build(); err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	file := filepath.Join(dir, "schema.sql")
	schema, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(strings.Replace(string(schema), "schema for sqlite;", "schema for postgresql;", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Build(); err == nil || !strings.Contains(err.Error(), "postgresql") {
		t.Fatalf("a build after the schema changed its engine: %v", err)
	}
	// after the return to SQLite the program starts on its own database
	if err := os.WriteFile(file, schema, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Build(); err != nil {
		t.Fatalf("a build after the schema came back: %v", err)
	}
}

// TestExactDecimals: a number with a fraction reaches MySQL and PostgreSQL exactly, also when it has more digits than a
// floating-point number holds; in a condition of a query it compares like a number.
//
// REQ: RUN-045
func TestExactDecimals(t *testing.T) {
	a := small(t, "exactdecimals", map[string]string{
		"app.slogic":  "database \"d.db\" schema \"schema.sql\";\nstart [W];\n",
		"schema.sql":  "schema for sqlite;\ncreate table Rates (Id int primary key, Rate decimal(20,8), Small decimal(10,2));\n",
		"seed.sql":    "insert into \"Rates\" (\"Id\", \"Rate\", \"Small\") values (1, 0, 0);\n",
		"W.sform.xml": `<form name="W"><number name="Back" decimals="8"/><number name="Found"/><button name="Go" caption="go"/></form>`,
		"W.slogic": `form [W];
on click in [Go] {
  let $rate: decimal = 1234567890.12345678;
  let $small: decimal = 0.1 + 0.2;
  sql(update Rates set Rate = $rate, Small = $small where Id = 1);
  [Back] = sql(select Rate from Rates where Id = 1);
  [Found] = sql(select count(*) from Rates where Small = $small and Rate > $rate - 0.5 and Rate < $rate + 0.5);
}
`,
	})
	w, err := a.open("W", nil)
	if err != nil {
		t.Fatal(err)
	}
	w.must("Go", "click", nil)
	if w.props["found.value"] != int64(1) {
		t.Errorf("the row is not found by its decimal values: %v", w.props["found.value"])
	}
	if a.engine == "sqlite" {
		return // SQLite stores a number with a fraction in binary
	}
	if got := a.scalar(`select count(*) from "Rates" where "Rate" = 1234567890.12345678 and "Small" = 0.3`); got != int64(1) {
		t.Errorf("the stored numbers are not exact: %v", a.text(`select "Rate", "Small" from "Rates"`))
	}
	if got := text(w.props["back.value"]); got != "1234567890.12345678" {
		t.Errorf("read back: %v", got)
	}
}

// TestCastAgrees: a cast to bool and to date gives the same on every engine: a negative number is true, and a date with
// a time loses the time.
//
// REQ: SQLT-005
func TestCastAgrees(t *testing.T) {
	a := small(t, "castagrees", map[string]string{
		"app.slogic":  "database \"d.db\" schema \"schema.sql\";\nstart [W];\n",
		"schema.sql":  "schema for sqlite;\ncreate table Events (Id int primary key, Delta int, At datetime);\n",
		"seed.sql":    "insert into \"Events\" (\"Id\", \"Delta\", \"At\") values (1, -1, '2024-01-05 10:00:00');\ninsert into \"Events\" (\"Id\", \"Delta\", \"At\") values (2, 0, '2024-01-06 00:00:00');\n",
		"W.sform.xml": `<form name="W"><number name="Yes"/><number name="Same"/><button name="Go" caption="go"/></form>`,
		"W.slogic": `form [W];
on click in [Go] {
  [Yes] = sql(select count(*) from Events where cast(Delta as bool) = true);
  [Same] = sql(select count(*) from Events where cast(At as date) = date(2024, 1, 5));
}
`,
	})
	w, err := a.open("W", nil)
	if err != nil {
		t.Fatal(err)
	}
	w.must("Go", "click", nil)
	if w.props["yes.value"] != int64(1) || w.props["same.value"] != int64(1) {
		t.Errorf("cast as bool finds %v rows and cast as date %v, want 1 and 1", w.props["yes.value"], w.props["same.value"])
	}
}

// TestDivisionByZeroInQuery: division by zero in a query gives an empty value on every engine, also in div, in mod and in
// a write; it does not interrupt the query.
//
// REQ: SQLT-006
func TestDivisionByZeroInQuery(t *testing.T) {
	a := small(t, "divzero", map[string]string{
		"app.slogic":  "database \"d.db\" schema \"schema.sql\";\nstart [W];\n",
		"schema.sql":  "schema for sqlite;\ncreate table Lines (Id int primary key, Total decimal(10,2), Qty int, Price decimal(10,2), Part int);\n",
		"seed.sql":    "insert into \"Lines\" (\"Id\", \"Total\", \"Qty\") values (1, 10, 4);\ninsert into \"Lines\" (\"Id\", \"Total\", \"Qty\") values (2, 10, 0);\n",
		"W.sform.xml": `<form name="W"><number name="Empty"/><number name="Whole"/><number name="Rest"/><number name="Saved"/><number name="One" decimals="2"/><button name="Go" caption="go"/></form>`,
		"W.slogic": `form [W];
on click in [Go] {
  let $zero = 0;
  [Empty] = sql(select count(*) from Lines where Total / Qty is null);
  [Whole] = sql(select count(*) from Lines where div(10, Qty) is null);
  [Rest] = sql(select count(*) from Lines where mod(10, Qty) is null and Total / $zero is null);
  sql(update Lines set Price = Total / Qty, Part = div(10, Qty) where true);
  [Saved] = sql(select count(*) from Lines where Price is null and Part is null);
  [One] = sql(select Price from Lines where Id = 1);
}
`,
	})
	w, err := a.open("W", nil)
	if err != nil {
		t.Fatal(err)
	}
	w.must("Go", "click", nil)
	for _, name := range []string{"empty", "whole", "rest", "saved"} {
		if w.props[name+".value"] != int64(1) {
			t.Errorf("%s: %v rows, want 1", name, w.props[name+".value"])
		}
	}
	if got := text(w.props["one.value"]); got != "2.5" && got != "2.50" {
		t.Errorf("10 / 4 saved as %v", got)
	}
}

// TestRowLimit: a query that returns more rows than the limit stops the event; a result equal to the limit passes.
//
// REQ: RUN-046
func TestRowLimit(t *testing.T) {
	if liveEngine() != "sqlite" {
		t.Skip("the rows are made by a recursive query of SQLite")
	}
	a := small(t, "rowlimit", map[string]string{
		"app.slogic":  "database \"d.db\" schema \"schema.sql\";\nstart [W];\n",
		"schema.sql":  "schema for sqlite;\ncreate table Log (Id int primary key);\n",
		"W.sform.xml": `<form name="W"><number name="Count"/><button name="Go" caption="go"/><button name="Over" caption="over"/></form>`,
		"W.slogic": fmt.Sprintf(`form [W];
on click in [Go] {
  let $rows = sql(select Id from Log where Id <= %d);
  [Count] = 1;
}
on click in [Over] {
  let $rows = sql(select Id from Log);
  [Count] = 2;
}
`, run.MaxRows),
	})
	fill := fmt.Sprintf(`with recursive n(i) as (select 1 union all select i + 1 from n where i < %d) insert into "Log" ("Id") select i from n`, run.MaxRows+1)
	if _, err := a.db.Exec(fill); err != nil {
		t.Fatal(err)
	}
	w, err := a.open("W", nil)
	if err != nil {
		t.Fatal(err)
	}
	w.must("Go", "click", nil)
	if w.props["count.value"] != int64(1) {
		t.Fatalf("a result as long as the limit did not pass: %v", w.props["count.value"])
	}
	var failed *run.Error
	if err := w.in.Handle("Over", "click", nil); !errors.As(err, &failed) || failed.Code != run.ErrLimit {
		t.Errorf("a result longer than the limit: %v, want run.limit", err)
	}
}

// TestDecimalParameters: two decimal numbers from the script compared in a query compare like numbers, also when neither
// side is a column, and a number compared with a column matches it exactly.
//
// REQ: RUN-045
func TestDecimalParameters(t *testing.T) {
	a := small(t, "decimalparams", map[string]string{
		"app.slogic":  "database \"d.db\" schema \"schema.sql\";\nstart [W];\n",
		"schema.sql":  "schema for sqlite;\ncreate table Rates (Id int primary key, Rate decimal(20,8));\n",
		"seed.sql":    "insert into \"Rates\" (\"Id\", \"Rate\") values (1, 0);\n",
		"W.sform.xml": `<form name="W"><number name="Less"/><number name="Between"/><number name="Picked"/><number name="Exact"/><edit name="Joined"/><number name="Long"/><button name="Go" caption="go"/></form>`,
		"W.slogic": `form [W];
on click in [Go] {
  let $p: decimal = 2.5;
  [Joined] = sql(select upper($p) || 'x' || $p from Rates where Id = 1);
  [Long] = sql(select length($p) + $p from Rates where Id = 1);
  let $q: decimal = 10.1;
  let $rate: decimal = 1234567890.12345678;
  [Less] = sql(select count(*) from Rates where $p < $q);
  [Between] = sql(select count(*) from Rates where $p between 1.5 and $q and $q in (10.1, $p));
  [Picked] = sql(select count(*) from Rates where case when $p > $q then 1 else 2 end = 2);
  sql(update Rates set Rate = $rate where Id = 1);
  [Exact] = sql(select count(*) from Rates where Rate = $rate);
}
`,
	})
	w, err := a.open("W", nil)
	if err != nil {
		t.Fatal(err)
	}
	w.must("Go", "click", nil)
	if got := w.props["joined.value"]; got != "2.5x2.5" {
		t.Errorf("a decimal where the query wants a text: %v, want 2.5x2.5", got)
	}
	if got := text(w.props["long.value"]); got != "5.5" {
		t.Errorf("length of a decimal plus the decimal: %v, want 5.5", got)
	}
	for _, name := range []string{"less", "between", "picked", "exact"} {
		if name == "exact" && a.engine == "sqlite" {
			continue // SQLite stores a number with a fraction in binary
		}
		if w.props[name+".value"] != int64(1) {
			t.Errorf("%s: %v rows, want 1", name, w.props[name+".value"])
		}
	}
}

// TestNewRecordDefaults: an empty field of a new record leaves the column to the database, also a text field of a column
// not null with a default value; without a default value such a text goes as an empty one. The record window and the grid
// do the same.
//
// REQ: RUN-047
func TestNewRecordDefaults(t *testing.T) {
	a := small(t, "recorddefaults", map[string]string{
		"app.slogic":  "database \"d.db\" schema \"schema.sql\";\nstart [W];\n",
		"schema.sql":  "schema for sqlite;\ncreate table Orders (Id int primary key auto, Status text not null default 'new', Note text not null, Qty int default 3, Extra text);\n",
		"W.sform.xml": `<form name="W"><edit name="Status"/><edit name="Note"/><number name="Qty"/><edit name="Extra"/><button name="Save" caption="save"/></form>`,
		"W.slogic":    "form [W] for @Orders as $rec;\non click in [Save] { save; }\n",
	})
	w, err := a.open("W", nil)
	if err != nil {
		t.Fatal(err)
	}
	w.must("Save", "click", nil)
	if got := a.text(`select "Status", "Note", "Qty", coalesce("Extra", 'null') from "Orders"`); got != "new||3|null" {
		t.Errorf("a new record left empty is stored as %q, want new||3|null", got)
	}
}

// TestColumnPlaces: a decimal number has in a column at most as many places as the column, on every engine and by every
// way of writing: a value of the script and an expression in insert and update, save of a new and of a changed record, also
// in a column without a field in the window.
//
// REQ: RUN-049
func TestColumnPlaces(t *testing.T) {
	a := small(t, "columnplaces", map[string]string{
		"app.slogic":  "database \"d.db\" schema \"schema.sql\";\nstart [W];\n",
		"schema.sql":  "schema for sqlite;\ncreate table Prices (Id int primary key auto, A decimal(12,2), B decimal(12,2));\n",
		"W.sform.xml": `<form name="W"><number name="A"/><button name="Go" caption="go"/><button name="Save" caption="save"/></form>`,
		"W.slogic": `form [W] for @Prices as $rec;
on click in [Go] {
  let $x = 10 / 3;
  sql(insert into Prices (A, B) values ($x, $x * 2 + 0.001));
  sql(insert into Prices (A, B) values (-1.006, null));
  sql(update Prices set A = $x * 2, B = $x * 1.111 where Id = 1);
}
on click in [Save] { [A] = 20 / 3; $rec.B = 0.125; save; }
`,
	})
	w, err := a.open("W", nil)
	if err != nil {
		t.Fatal(err)
	}
	w.must("Go", "click", nil)
	if got := a.text(`select "A", "B" from "Prices" where "Id" = 1`); got != "6.67|3.7" {
		t.Errorf("update: %s, want 6.67|3.7", got)
	}
	if got := a.text(`select "A", "B" from "Prices" where "Id" = 2`); got != "-1.01|null" {
		t.Errorf("insert of a literal: %s, want -1.01|null", got)
	}
	for range 2 { // a new record, then the same one changed
		w.must("Save", "click", nil)
		if got := a.text(`select "A", "B" from "Prices" where "Id" = 3`); got != "6.67|0.13" {
			t.Errorf("save: %s, want 6.67|0.13", got)
		}
	}
}
