package run

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/polestorm/goslogicgo/check"
	"github.com/polestorm/goslogicgo/form"
)

// fakeWindow trzyma właściwości kontrolek jak biblioteka formularzy.
type fakeWindow struct {
	props   map[string]any // "kontrolka.właściwość" małymi literami
	closed  bool
	result  any
	refuse  string // właściwość, której ustawienie okno odrzuca
	asked   []Question
	answers []Answer // odpowiedzi na kolejne pytania
	// shown: komunikaty w kolejności pokazania, z tym, czy okno było już wtedy zamknięte
	shown []Message
}

func (w *fakeWindow) Message(m Message) error {
	w.shown = append(w.shown, m)
	return nil
}

func (w *fakeWindow) Get(control, property string) (any, error) {
	return w.props[strings.ToLower(control+"."+property)], nil
}

func (w *fakeWindow) Set(control, property string, value any) error {
	if property == w.refuse {
		return errors.New("refused")
	}
	w.props[strings.ToLower(control+"."+property)] = value
	return nil
}

func (w *fakeWindow) Open(window string, arg []any, prepare func(Window) error, wait bool) (any, error) {
	return nil, errors.New("the test window opens no windows")
}

func (w *fakeWindow) Refresh(grid string) error { return nil }

// Ask zapamiętuje pytanie i odpowiada kolejną wartością z answers; bez niej odmawia.
func (w *fakeWindow) Ask(q Question) (Answer, error) {
	w.asked = append(w.asked, q)
	if len(w.answers) == 0 {
		return No, nil
	}
	agreed := w.answers[0]
	w.answers = w.answers[1:]
	return agreed, nil
}

func (w *fakeWindow) Close(value any) error {
	w.closed, w.result = true, value
	return nil
}

// dump: wartości okna w stałej kolejności, do porównań.
func (w *fakeWindow) dump() string {
	var keys []string
	for k := range w.props {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for _, k := range keys {
		fmt.Fprintf(&b, "%s=%s ", k, text(w.props[k]))
	}
	return strings.TrimSpace(b.String())
}

func testReader(name string, src []byte) (*form.Form, error) {
	input := []string{"change", "click", "enter", "exit"}
	return &form.Form{
		Name: "W",
		Kinds: map[string]form.Kind{
			"form":   {Window: true, Events: []string{"create", "show"}},
			"edit":   {Value: true, Events: input, Attributes: []string{"name", "caption", "visible", "readonly"}},
			"number": {Value: true, Events: input, Attributes: []string{"name", "caption", "visible", "readonly"}},
			"date":   {Value: true, Events: input, Attributes: []string{"name", "caption", "visible", "readonly"}},
			"button": {Clickable: true, Events: []string{"click"}, Attributes: []string{"name", "caption", "visible", "enabled"}},
			"group":  {Events: []string{"enter", "exit"}, Attributes: []string{"name", "caption", "visible"}},
		},
		Controls: []form.Control{
			{Name: "Box", Kind: "group"},
			{Name: "A", Kind: "number", Parent: "Box"},
			{Name: "B", Kind: "number", Parent: "Box"},
			{Name: "Inner", Kind: "group", Parent: "Box"},
			{Name: "C", Kind: "number", Parent: "Inner"},
			{Name: "Name", Kind: "edit", Parent: "Inner", Variable: []string{"visible"}},
			{Name: "Day", Kind: "date"},
			{Name: "Sum", Kind: "number", Set: map[string]string{"readonly": "true"}},
			{Name: "Twice", Kind: "number", Set: map[string]string{"readonly": "true"}},
			{Name: "Out", Kind: "edit", Set: map[string]string{"readonly": "true"}},
			{Name: "Go", Kind: "button", Variable: []string{"caption"}},
			{Name: "Other", Kind: "button"},
		},
	}, nil
}

// start czyta program z jednego okna W i otwiera je.
func start(t *testing.T, script string, opts Options) (*Instance, *fakeWindow, *Machine) {
	t.Helper()
	fsys := fstest.MapFS{
		"W.sform.xml": &fstest.MapFile{Data: []byte("<form/>")},
		"W.slogic":    &fstest.MapFile{Data: []byte("form [W];\n" + script + "\n")},
		"Lib.slogic":  &fstest.MapFile{Data: []byte("function twice($n: int): int { return $n * 2; }\nfunction fact($n: int): int { if $n <= 1 { return 1; } return $n * fact($n - 1); }\nfunction forever($n: int): int { return forever($n + 1); }\n")},
	}
	loaded, problems, err := check.Load(fsys, check.Options{Forms: testReader})
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range problems {
		if !p.Warning {
			t.Fatalf("the test program has an error: %v", p)
		}
	}
	if opts.Today == nil {
		opts.Today = func() time.Time { return time.Date(2026, 12, 20, 15, 4, 5, 0, time.UTC) }
	}
	m := New(loaded, opts)
	w := &fakeWindow{props: map[string]any{}}
	in, err := m.Open("w", w)
	if err != nil {
		t.Fatal(err)
	}
	return in, w, m
}

// click otwiera okno ze skryptem „on click in [Go] { … }” i klika.
func click(t *testing.T, body string) (*fakeWindow, error) {
	t.Helper()
	in, w, _ := start(t, "on click in [Go] { "+body+" }", Options{})
	if err := in.Handle("W", "create", nil); err != nil {
		t.Fatal(err)
	}
	return w, in.Handle("Go", "click", nil)
}

// TestAsk: pytanie trafia do okna z wypełnionymi wstawkami i opcjami, a blok idzie dalej według odpowiedzi.
// REQ: RUN-030
func TestAsk(t *testing.T) {
	in, w, _ := start(t, `on click in [Go] {
    let $n = 7;
    if ask "Delete {$n} rows?" { [A] = 1; } else { [A] = 2; }
    if ask "Close {$n}?" answers okcancel yes "Close" no "Stay" skip { [B] = 1; }
}`, Options{})
	if err := in.Handle("W", "create", nil); err != nil {
		t.Fatal(err)
	}
	w.answers = []Answer{No, Yes}
	if err := in.Handle("Go", "click", nil); err != nil {
		t.Fatal(err)
	}
	if got := w.dump(); got != "a.value=2 b.value=1" {
		t.Errorf("window: %s", got)
	}
	want := []Question{
		{Kind: "question", Text: "Delete 7 rows?", Answers: "yesno"},
		{Kind: "question", Text: "Close 7?", Answers: "okcancel", Yes: "Close", No: "Stay", Skip: "W: Close {}?"},
	}
	if len(w.asked) != 2 || w.asked[0] != want[0] || w.asked[1] != want[1] {
		t.Errorf("asked %+v, want %+v", w.asked, want)
	}
}

// TestAskThree: pytanie z trzema odpowiedziami daje prawdę, fałsz albo wartość pustą przy anulowaniu; rodzaj
// i tytuł trafiają do okna. Anulowanie pytania z dwiema odpowiedziami to odmowa.
// REQ: RUN-038
func TestAskThree(t *testing.T) {
	in, w, _ := start(t, `on click in [Go] {
    let $a = ask warning "Save {1 + 1}?" title "Changes" answers yesnocancel;
    [Name] = if $a.isEmpty { "cancel" } else { if $a { "yes" } else { "no" } };
    let $b = ask "Keep?" yes "Keep" no "Drop" cancel "Back";
    [B] = if $b.isEmpty { 1 } else { 0 };
    [C] = if ask "Sure?" { 1 } else { 0 };
}`, Options{})
	if err := in.Handle("W", "create", nil); err != nil {
		t.Fatal(err)
	}
	w.answers = []Answer{Cancel, No, Cancel}
	if err := in.Handle("Go", "click", nil); err != nil {
		t.Fatal(err)
	}
	if got := w.dump(); got != "b.value=0 c.value=0 name.value=cancel" {
		t.Errorf("window: %s", got)
	}
	want := []Question{
		{Kind: "warning", Text: "Save 2?", Title: "Changes", Answers: "yesnocancel"},
		{Kind: "question", Text: "Keep?", Answers: "yesnocancel", Yes: "Keep", No: "Drop", Cancel: "Back"},
		{Kind: "question", Text: "Sure?", Answers: "yesno"},
	}
	for i := range want {
		if i >= len(w.asked) || w.asked[i] != want[i] {
			t.Errorf("asked %+v, want %+v", w.asked, want)
			break
		}
	}
}

// TestMessage: komunikaty pokazują się po zakończeniu zdarzenia, w kolejności instrukcji, z rodzajem, tytułem,
// własnym przyciskiem i kluczem „nie pokazuj więcej”; po fail nie pokazuje się żaden.
// REQ: RUN-038
func TestMessage(t *testing.T) {
	in, w, _ := start(t, `on click in [Go] {
    message "Saved {2 + 1} lines";
    [A] = 1;
    message error "Not sent" title "Mail" ok "Got it" skip;
    [B] = 1;
}
on click in [Other] {
    message "Saved";
    fail "no";
}
function message($n: int): int { return $n + 1; }
on change in [Name] { [A] = message(1); }`, Options{})
	if err := in.Handle("W", "create", nil); err != nil {
		t.Fatal(err)
	}
	if err := in.Handle("Go", "click", nil); err != nil {
		t.Fatal(err)
	}
	want := []Message{
		{Kind: "info", Text: "Saved 3 lines"},
		{Kind: "error", Text: "Not sent", Title: "Mail", OK: "Got it", Skip: "W: Not sent"},
	}
	if len(w.shown) != 2 || w.shown[0] != want[0] || w.shown[1] != want[1] || w.props["b.value"] != int64(1) {
		t.Errorf("shown %+v, want %+v", w.shown, want)
	}
	w.shown = nil
	var user *UserError
	if err := in.Handle("Other", "click", nil); !errors.As(err, &user) || len(w.shown) != 0 {
		t.Errorf("after fail: %v, shown %+v", err, w.shown)
	}
	// słowo message nie jest zastrzeżone: funkcja może się tak nazywać
	if err := in.Handle("Name", "change", nil); err != nil || w.props["a.value"] != int64(2) {
		t.Errorf("a function named message: %v %v", err, w.props["a.value"])
	}
}

// TestExpressions: rachunek, teksty, daty, puste wartości i funkcje wbudowane dają wynik ze specyfikacji.
// REQ: RUN-002, RUN-003
func TestExpressions(t *testing.T) {
	for expr, want := range map[string]string{
		`"{1 + 2 * 3}"`: "7",
		`"{7 / 2}"`:     "3.5",
		`"{1 / 3}"`:     "0.3333333333",
		`"{div(7, 2)} {mod(7, 2)} {div(-7, 2)} {mod(-7, 2)}"`:                                     "3 1 -3 -1",
		`"{round(2.5)} {round(-2.5)} {round(2.345, 2)}"`:                                          "3 -3 2.35",
		`"{0.1 + 0.2 == 0.3} {1 == 1.0} {2 > 1.5}"`:                                               "true true true",
		`"{abs(-3)} {abs(2.5 - 4)} {-(2 + 3)}"`:                                                   "3 1.5 -5",
		`"a" + "b"`:                                                                               "ab",
		`"{upper("aż")}{lower("ĄB")}{trim("  x ")}{length("żółw")}"`:                              "AŻąbx4",
		`replace("a-b-c", "-", "+")`:                                                              "a+b+c",
		`"{[A] + 1}|{[A] ?? 5}|{[A] == null}|{[A] > 1}|{[A] < 1}|{[A].isEmpty}|{[A].isSet}"`:      "|5|true|false|false|true|false",
		`"{null == null} {1 != null} {not [A] > 1}"`:                                              "true true true",
		`"{true and not false} {false or [A].isSet} {if 2 > 1 { "y" } else { "n" }}"`:             "true false y",
		`"{coalesce([A], [B], 7)} {nullif(3, 3) ?? 9} {nullif(3, 4)}"`:                            "7 9 3",
		`"{today()} {year(today())}-{month(today())}-{day(today())}"`:                             "2026-12-20 2026-12-20",
		`"{addDays(today(), 12)} {addMonths(addDays(today(), 11), 2)} {addMonths(today(), -10)}"`: "2027-01-01 2027-02-28 2026-02-20",
		`"{addYears(addMonths(addDays(today(), 11), 14), 1)} {daysBetween(today(), addDays(today(), 40))} {daysBetween(addDays(today(), 1), today())}"`: "2029-02-28 40 -1",
		`"{today() < addDays(today(), 1)} {today() == today()}"`: "true true",
		`"{Lib.twice(4)} {Lib.fact(10)} {local(3)}"`:             "8 3628800 4.5",
		`"{"a" < "b"} {length(null)} {upper(null) ?? "none"}"`:   "true  none",
	} {
		script := "function local($n: decimal): decimal { return $n * 1.5; }\non click in [Go] { [Out] = " + expr + "; }"
		in, w, _ := start(t, script, Options{})
		if err := in.Handle("Go", "click", nil); err != nil {
			t.Errorf("%s: %v", expr, err)
			continue
		}
		if got := text(w.props["out.value"]); got != want {
			t.Errorf("%s:\n  got  %q\n  want %q", expr, got, want)
		}
	}
}

// TestStatements: zmienne, pętle, warunki, pętla po kontrolkach, nadawca zdarzenia, zamknięcie okna.
// REQ: RUN-004
func TestStatements(t *testing.T) {
	// date i weekday (pkt 137): 20 grudnia 2026 to niedziela, 29 lutego 2024 istnieje, 30 lutego nie
	w0, err0 := click(t, `let $d = date(2026, 12, 20); [Out] = "{year($d)}-{month($d)}-{day($d)} {weekday($d)} {weekday(date(2026, 12, 21))} {day(date(2024, 2, 29))}";`)
	if err0 != nil || w0.props["out.value"] != "2026-12-20 7 1 29" {
		t.Errorf("date and weekday: %v %v", w0.props["out.value"], err0)
	}
	// md5: wektory z RFC 1321 („abc” i „message digest”)
	for in, want := range map[string]string{
		`"abc"`:            "900150983cd24fb0d6963f7d28e17f72",
		`"message digest"`: "f96b697d7cb7938d525a2f31aaf161d0",
	} {
		if w, err := click(t, `[Out] = md5(`+in+`);`); err != nil || w.props["out.value"] != want {
			t.Errorf("md5(%s): %v %v", in, w.props["out.value"], err)
		}
	}
	// sha256: wektory z FIPS 180-4 („abc” i pusty tekst) oraz tekst spoza ASCII w UTF-8
	for in, want := range map[string]string{
		`"abc"`:  "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad",
		`""`:     "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
		`"żółć"`: "",
	} {
		w, err := click(t, `[Out] = sha256(`+in+`);`)
		got, _ := w.props["out.value"].(string)
		if err != nil || len(got) != 64 || want != "" && got != want {
			t.Errorf("sha256(%s): %v %v", in, got, err)
		}
	}
	w, err := click(t, `let $n = 0; let $s = ""; while $n < 5 { $n = $n + 1; if mod($n, 2) == 0 { $s = "{$s}{$n}"; } else { let $n2 = $n * 10; $s = "{$s}[{$n2}]"; } } [Out] = $s;`)
	if err != nil || w.props["out.value"] != "[10]2[30]4[50]" {
		t.Errorf("while and if: %v %v", w.props["out.value"], err)
	}
	// pętla po kontrolkach obejmuje zagnieżdżone, w kolejności formularza (pkt 128)
	w, err = click(t, `let $names = ""; for $c in [Box].* { $names = "{$names}{$c.name},"; } for $f in [Box].number { $f.value = 7; } [Out] = $names; [Name].visible = false; [Go].caption = "x";`)
	if got := w.dump(); err != nil || got != "a.value=7 b.value=7 c.value=7 go.caption=x name.visible=false out.value=A,B,Inner,C,Name," {
		t.Errorf("loop over controls: %q %v", got, err)
	}
	// zmienna okna żyje między zdarzeniami; nadawca zdarzenia zbiorczego to kontrolka
	in, win, m := start(t, `let $clicks: decimal = 0;
on click in [W].button as $b { $clicks = $clicks + 1; if $b == [Other] { [Out] = "other {$clicks}"; } else { [Out] = "{$b.name} {$clicks}"; } }
on show { [Name] = "shown"; }
on change in [Name] { close [Name]; }`, Options{})
	for _, e := range [][2]string{{"W", "create"}, {"W", "show"}, {"Go", "click"}, {"Other", "click"}} {
		if err := in.Handle(e[0], e[1], nil); err != nil {
			t.Fatal(err)
		}
	}
	if got := win.dump(); got != "name.value=shown out.value=other 2" {
		t.Errorf("window variable and sender: %q", got)
	}
	var listens []string
	for _, l := range m.Listens("W") {
		listens = append(listens, l.Element+"."+l.Event)
	}
	if got := strings.Join(listens, " "); got != "Go.click Other.click W.show Name.change" {
		t.Errorf("Listens: %q", got)
	}
	if err := in.Handle("Name", "change", nil); err != nil || !win.closed || win.result != "shown" {
		t.Errorf("close with a value: %v %v %v", win.closed, win.result, err)
	}
	if err := in.Handle("Go", "click", nil); err != nil || win.props["out.value"] != "other 2" {
		t.Error("a closed window still runs events")
	}
}

// TestRules: reguły liczą się po każdym zdarzeniu, w kolejności zależności, bez względu na kolejność zapisu.
// REQ: RUN-005
func TestRules(t *testing.T) {
	in, w, m := start(t, `rules { [Twice] = [Sum] * 2; [Sum] = ([A] ?? 0) + ([B] ?? 0); [Name].visible = [Sum] > 10; }
on click in [Go] { [A] = 100; }`, Options{})
	if err := in.Handle("W", "create", nil); err != nil {
		t.Fatal(err)
	}
	if got := w.dump(); got != "name.visible=false sum.value=0 twice.value=0" {
		t.Errorf("after create: %q", got)
	}
	w.props["a.value"], w.props["b.value"] = int64(4), NewDecimal(25, 1)
	if err := in.Handle("A", "change", nil); err != nil {
		t.Fatal(err)
	}
	if got := w.dump(); got != "a.value=4 b.value=2.5 name.visible=false sum.value=6.5 twice.value=13" {
		t.Errorf("after change: %q", got)
	}
	if err := in.Handle("Go", "click", nil); err != nil {
		t.Fatal(err)
	}
	if got := w.dump(); got != "a.value=100 b.value=2.5 name.visible=true sum.value=102.5 twice.value=205" {
		t.Errorf("after click: %q", got)
	}
	// fail zostawia zmiany bloku, a reguły liczą się mimo przerwania
	in2, w2, _ := start(t, `rules { [Sum] = ([A] ?? 0) + 1; } on click in [Go] { [A] = 5; fail "no"; }`, Options{})
	var user *UserError
	if err := in2.Handle("Go", "click", nil); !errors.As(err, &user) || w2.dump() != "a.value=5 sum.value=6" {
		t.Errorf("rules after fail: %q %v", w2.dump(), err)
	}
	var listens []string
	for _, l := range m.Listens("W") {
		listens = append(listens, l.Element+"."+l.Event)
	}
	if got := strings.Join(listens, " "); got != "Sum.change A.change B.change Go.click" {
		t.Errorf("Listens: %q", got)
	}
}

// TestErrors: fail daje komunikat dla użytkownika, a błędy wykonania mają stały kod i miejsce w źródle.
// REQ: RUN-006
func TestErrors(t *testing.T) {
	_, err := click(t, `if [A].isEmpty { fail [A], "Podaj {"A"}"; }`)
	var user *UserError
	if !errors.As(err, &user) || user.Text != "Podaj A" || user.Control != "A" {
		t.Errorf("fail with a field: %#v", err)
	}
	_, err = click(t, `fail "stop";`)
	if !errors.As(err, &user) || user.Text != "stop" || user.Control != "" {
		t.Errorf("fail: %#v", err)
	}
	for body, want := range map[string]string{
		`[Out] = "{1 / 0}";`:                          ErrDivideByZero,
		`[Out] = "{div(1, 0)}";`:                      ErrDivideByZero,
		`[Out] = "{mod(1, [A] ?? 0)}";`:               ErrDivideByZero,
		`let $n = 9223372036854775807; $n = $n + 1;`:  ErrOverflow,
		`let $n = 3037000500; $n = $n * $n;`:          ErrOverflow,
		`let $n = -9223372036854775807; $n = $n - 2;`: ErrOverflow,
		`[A] = round(99999999999999999999.5);`:        ErrOverflow,
		`[Day] = addYears(today(), 9000);`:            ErrOverflow,
		`[Day] = date(2026, 2, 30);`:                  ErrOverflow,
		`[Day] = date(2026, 13, 1);`:                  ErrOverflow,
	} {
		_, err := click(t, body)
		var e *Error
		if !errors.As(err, &e) || e.Code != want || e.File != "W.slogic" || e.Pos.Line != 2 {
			t.Errorf("%s: got %v, want %s on line 2", body, err, want)
		}
	}
	// okno odmawia ustawienia właściwości
	in, w, _ := start(t, `on click in [Go] { [Name].visible = false; }`, Options{})
	w.refuse = "visible"
	var e *Error
	if err := in.Handle("Go", "click", nil); !errors.As(err, &e) || e.Code != ErrHost {
		t.Errorf("refused Set: %v", err)
	}
}

// TestFailedCreate: gdy pierwsza wartość zmiennej okna się nie policzy, zmienne są puste, a następne zdarzenie działa.
// REQ: SAFE-004
func TestFailedCreate(t *testing.T) {
	in, w, _ := start(t, `let $a = 1 / 0;
let $b = 2;
on click in [Go] { [A] = $a; [B] = $b; [Name] = "ran"; }`, Options{})
	var e *Error
	if err := in.Handle("W", "create", nil); !errors.As(err, &e) || e.Code != ErrDivideByZero || e.Pos.Line != 2 {
		t.Fatalf("create: %v", err)
	}
	if err := in.Handle("Go", "click", nil); err != nil {
		t.Fatal(err)
	}
	if w.props["name.value"] != "ran" || w.props["a.value"] != nil || w.props["b.value"] != nil {
		t.Errorf("%v", w.props)
	}
}

// TestLimits: pętla bez końca, rekurencja bez końca i rosnące wartości zatrzymują się na liczonym limicie,
// zawsze w tym samym miejscu (ADR 0002 K7).
// REQ: RUN-007
func TestLimits(t *testing.T) {
	for body, want := range map[string]string{
		`while true { }`: "the event took more than 5000 steps",
		`let $n = 0; while true { $n = $n + 1; }`:                                  "the event took more than 5000 steps",
		`[A] = Lib.forever(1);`:                                                    "functions call each other more than 200 deep",
		`let $s = "aaaaaaaaaaaaaaaa"; while true { $s = $s + $s; }`:                "a text longer than 1048576 bytes",
		`let $s = "aaaaaaaaaaaaaaaa"; while true { $s = "{$s}{$s}"; }`:             "a text longer than 1048576 bytes",
		`let $s = "aaaaaaaaaaaaaaaa"; while true { $s = replace($s, "a", "aa"); }`: "a text longer than 1048576 bytes",
		`let $d = 1.5; while true { $d = $d * $d; }`:                               "a number longer than 200 digits",
	} {
		var first string
		for run := 0; run < 3; run++ {
			in, _, _ := start(t, "on click in [Go] { "+body+" }", Options{MaxSteps: 5000})
			err := in.Handle("Go", "click", nil)
			var e *Error
			if !errors.As(err, &e) || e.Code != ErrLimit || e.Msg != want {
				t.Errorf("%s: %v", body, err)
				break
			}
			if run == 0 {
				first = e.Error()
			} else if e.Error() != first {
				t.Errorf("%s: stopped at %q and then at %q", body, first, e.Error())
			}
		}
	}
	// limit nie zostawia okna w stanie, w którym dalsze zdarzenia nie działają
	in, w, _ := start(t, `on click in [Go] { while true { } } on click in [Other] { [Out] = "ok"; }`, Options{MaxSteps: 100})
	if err := in.Handle("Go", "click", nil); err == nil {
		t.Error("no limit")
	}
	if err := in.Handle("Other", "click", nil); err != nil || w.props["out.value"] != "ok" {
		t.Errorf("after the limit: %v", err)
	}
}

// sessionWindow to okno gospodarza, który wie, kto jest zalogowany.
type sessionWindow struct {
	*fakeWindow
	key  any
	name string
	outs int
}

func (w *sessionWindow) Login(key any, name string) error { w.key, w.name = key, name; return nil }
func (w *sessionWindow) Logout() error                    { w.key, w.name, w.outs = nil, "", w.outs+1; return nil }
func (w *sessionWindow) User() (any, string)              { return w.key, w.name }

// TestLogin: login podaje gospodarzowi osobę, user.* ją czytają, logout wylogowuje i kończy blok; gospodarz bez
// osób odmawia.
// REQ: RUN-031
func TestLogin(t *testing.T) {
	in, _, m := start(t, `on click in [Go] { [C] = 1; login 7 as "Anna {1 + 1}"; [C] = 2; }
on click in [Other] { [A] = user.id; [Name] = user.name; if user.isSet { [B] = 1; logout; [B] = 2; } }`, Options{})
	if err := in.Handle("Go", "click", nil); err == nil || !strings.Contains(err.Error(), ErrNotSupported) {
		t.Errorf("a host without sessions: %v", err)
	}
	w := &sessionWindow{fakeWindow: &fakeWindow{props: map[string]any{}}}
	in, err := m.Open("w", w)
	if err != nil {
		t.Fatal(err)
	}
	if err := in.Handle("Go", "click", nil); err != nil {
		t.Fatal(err)
	}
	if got := w.dump(); got != "c.value=1" || w.key != int64(7) || w.name != "Anna 2" || w.closed {
		t.Errorf("after login: %s, key %v, name %q, closed by the machine %v", got, w.key, w.name, w.closed)
	}
	if in, err = m.Open("w", w); err != nil {
		t.Fatal(err)
	}
	if err := in.Handle("Other", "click", nil); err != nil {
		t.Fatal(err)
	}
	if got := w.dump(); got != "a.value=7 b.value=1 c.value=1 name.value=Anna 2" || w.outs != 1 || w.key != nil || w.closed {
		t.Errorf("after logout: %s, outs %d, key %v, closed by the machine %v", got, w.outs, w.key, w.closed)
	}

	_, _, m = start(t, `on click in [Go] { if user.isEmpty { [C] = 5; } [Name] = user.name ?? "none"; }
on click in [Other] { let $k: int = null; login $k as "x"; }`, Options{})
	w = &sessionWindow{fakeWindow: &fakeWindow{props: map[string]any{}}}
	if in, err = m.Open("w", w); err != nil {
		t.Fatal(err)
	}
	if err := in.Handle("Go", "click", nil); err != nil {
		t.Fatal(err)
	}
	if got := w.dump(); got != "c.value=5 name.value=none" {
		t.Errorf("nobody signed in: %s", got)
	}
	if err := in.Handle("Other", "click", nil); err == nil || !strings.Contains(err.Error(), ErrLogin) {
		t.Errorf("login with an empty key: %v", err)
	}
}
