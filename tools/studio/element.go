package main

import (
	"strings"
	"unicode/utf8"

	"github.com/polestorm/gosformgo/sform"
)

// Lista właściwości działa na tekście pliku, nie na drzewie: znajduje znacznik pod kursorem i zmienia w nim
// jeden atrybut, a reszty pliku (wcięć, komentarzy, kolejności) nie dotyka. Dzięki temu plik pisany ręcznie
// i plik klikany to ten sam plik.

// attribute to atrybut zapisany w znaczniku; Start i End obejmują nazwę, znak równości i wartość w cudzysłowie.
type attribute struct {
	Name, Value string
	Start, End  int
}

// element to znacznik otwierający w tekście pliku; pozycje są w bajtach.
type element struct {
	Name       string
	Start, End int // od "<" do znaku za ">"
	Close      int // miejsce ">" albo "/>", przed którym dopisuje się atrybut
	Attrs      []attribute
}

// elements czyta znaczniki otwierające pliku. Jest wyrozumiały: plik w trakcie pisania bywa niepoprawny, więc
// znacznik, którego nie da się doczytać, kończy listę bez błędu.
func elements(text string) []element {
	var out []element
	skip := func(i int, open, close string) int {
		end := strings.Index(text[i+len(open):], close)
		if end < 0 {
			return len(text)
		}
		return i + len(open) + end + len(close)
	}
	for i := 0; i < len(text); {
		at := strings.IndexByte(text[i:], '<')
		if at < 0 {
			break
		}
		i += at
		rest := text[i:]
		switch {
		case strings.HasPrefix(rest, "<!--"):
			i = skip(i, "<!--", "-->")
		case strings.HasPrefix(rest, "<![CDATA["):
			i = skip(i, "<![CDATA[", "]]>")
		case strings.HasPrefix(rest, "<?"):
			i = skip(i, "<?", "?>")
		case strings.HasPrefix(rest, "</"), strings.HasPrefix(rest, "<!"):
			i = skip(i, "<", ">")
		default:
			e, ok := startTag(text, i)
			if !ok {
				return out
			}
			out = append(out, e)
			i = e.End
		}
	}
	return out
}

func space(c byte) bool { return c == ' ' || c == '\t' || c == '\n' || c == '\r' }

func startTag(text string, start int) (element, bool) {
	e := element{Start: start}
	i := start + 1
	for i < len(text) && !space(text[i]) && text[i] != '/' && text[i] != '>' && text[i] != '<' {
		i++
	}
	if e.Name = text[start+1 : i]; e.Name == "" {
		return e, false
	}
	for {
		for i < len(text) && space(text[i]) {
			i++
		}
		switch {
		case i >= len(text) || text[i] == '<':
			return e, false
		case text[i] == '>':
			e.Close, e.End = i, i+1
			return e, true
		case strings.HasPrefix(text[i:], "/>"):
			e.Close, e.End = i, i+2
			return e, true
		}
		a := attribute{Start: i}
		for i < len(text) && !space(text[i]) && text[i] != '=' && text[i] != '>' && text[i] != '/' && text[i] != '<' {
			i++
		}
		if a.Name = text[a.Start:i]; a.Name == "" {
			return e, false
		}
		for i < len(text) && space(text[i]) {
			i++
		}
		if i >= len(text) || text[i] != '=' {
			return e, false
		}
		for i++; i < len(text) && space(text[i]); i++ {
		}
		if i >= len(text) || (text[i] != '"' && text[i] != '\'') {
			return e, false
		}
		end := strings.IndexByte(text[i+1:], text[i])
		if end < 0 {
			return e, false
		}
		a.Value = unescape.Replace(text[i+1 : i+1+end])
		i += end + 2
		a.End = i
		e.Attrs = append(e.Attrs, a)
	}
}

var (
	unescape = strings.NewReplacer("&lt;", "<", "&gt;", ">", "&quot;", `"`, "&apos;", "'", "&amp;", "&")
	escape   = strings.NewReplacer("&", "&amp;", "<", "&lt;", `"`, "&quot;")
)

// elementAt zwraca znacznik, w którym stoi kursor, a gdy kursor stoi poza znacznikiem: pierwszy znacznik
// zaczynający się w tym samym wierszu.
func elementAt(text string, offset int) (element, bool) {
	all := elements(text)
	for _, e := range all {
		if e.Start <= offset && offset <= e.End {
			return e, true
		}
	}
	lineStart := strings.LastIndexByte(text[:min(offset, len(text))], '\n') + 1
	lineEnd := len(text)
	if at := strings.IndexByte(text[lineStart:], '\n'); at >= 0 {
		lineEnd = lineStart + at
	}
	for _, e := range all {
		if e.Start >= lineStart && e.Start < lineEnd {
			return e, true
		}
	}
	return element{}, false
}

// withAttribute zwraca tekst znacznika po zmianie jednego atrybutu. Pusta wartość usuwa atrybut; nowy
// atrybut staje na końcu znacznika.
func withAttribute(text string, e element, name, value string) string {
	tag := text[e.Start:e.End]
	written := name + `="` + escape.Replace(value) + `"`
	for _, a := range e.Attrs {
		if a.Name != name {
			continue
		}
		from, to := a.Start-e.Start, a.End-e.Start
		if value != "" {
			return tag[:from] + written + tag[to:]
		}
		for from > 0 && space(tag[from-1]) {
			from--
		}
		return tag[:from] + tag[to:]
	}
	if value == "" {
		return tag
	}
	at := e.Close - e.Start
	for at > 0 && space(tag[at-1]) {
		at--
	}
	return tag[:at] + " " + written + tag[at:]
}

// Strona liczy pozycje w jednostkach UTF-16, Go w bajtach: „ż” to jedna jednostka i dwa bajty.

func toBytes(text string, units int) int {
	at := 0
	for at < len(text) && units > 0 {
		r, size := utf8.DecodeRuneInString(text[at:])
		if units--; r > 0xFFFF {
			units--
		}
		at += size
	}
	return at
}

func toUnits(text string, offset int) int {
	units := 0
	for _, r := range text[:offset] {
		if units++; r > 0xFFFF {
			units++
		}
	}
	return units
}

// property to jeden wiersz listy właściwości: atrybut ze słownika formatu i jego wartość w pliku.
type property struct {
	Name     string   `json:"name"`
	Value    string   `json:"value"`
	Set      bool     `json:"set"`
	Type     string   `json:"type"`
	Values   []string `json:"values,omitempty"`
	Default  string   `json:"default,omitempty"`
	Required bool     `json:"required,omitempty"`
}

// selection to znacznik pod kursorem razem z listą właściwości; pozycje w jednostkach strony.
type selection struct {
	Found bool   `json:"found"`
	Name  string `json:"name"`
	Start int    `json:"start"`
	End   int    `json:"end"`
	Known bool   `json:"known"` // element jest w słowniku formatu
	// Control to nazwa kontrolki (atrybut name), a Events zdarzenia, które skrypt może dla niej obsłużyć
	// blokiem on … in [Nazwa]; puste dla znacznika bez nazwy.
	Control    string     `json:"control,omitempty"`
	Events     []string   `json:"events,omitempty"`
	Properties []property `json:"properties"`
}

// selectionAt opisuje znacznik pod kursorem. Atrybuty daje słownik biblioteki (sform.Vocabulary): te, które
// zależą od innego atrybutu, pokazują się dopiero wtedy, gdy ten ma wymaganą wartość. Nazwy procedur zdarzeń
// (onclick i inne) pomijamy, bo w programie slogic zdarzenia wiąże skrypt.
func selectionAt(text string, units int) selection {
	e, ok := elementAt(text, toBytes(text, units))
	if !ok {
		return selection{}
	}
	out := selection{Found: true, Name: e.Name, Start: toUnits(text, e.Start), End: toUnits(text, e.End), Properties: []property{}}
	written := map[string]string{}
	for _, a := range e.Attrs {
		written[a.Name] = a.Value
	}
	listed := map[string]bool{}
	for _, info := range sform.Vocabulary() {
		if info.Name != e.Name {
			continue
		}
		out.Known = true
		if out.Control = written["name"]; out.Control != "" && !info.Root {
			for _, ev := range info.Events {
				out.Events = append(out.Events, ev.Name)
			}
		}
		for _, a := range info.Attributes {
			value, set := written[a.Name]
			if listed[a.Name] || a.Type == "event" || (!set && !allowed(a.When, written)) {
				continue
			}
			listed[a.Name] = true
			out.Properties = append(out.Properties, property{a.Name, value, set, a.Type, a.Values, a.Default, a.Required})
		}
	}
	// atrybut, którego słownik nie zna, też jest w pliku: pokazujemy go, żeby dało się go poprawić
	for _, a := range e.Attrs {
		if !listed[a.Name] {
			out.Properties = append(out.Properties, property{Name: a.Name, Value: a.Value, Set: true, Type: "text"})
		}
	}
	return out
}

// allowed mówi, czy atrybut z warunkiem ("type=number") pasuje do tego, co jest w znaczniku.
func allowed(when []string, written map[string]string) bool {
	if len(when) == 0 {
		return true
	}
	for _, condition := range when {
		name, value, _ := strings.Cut(condition, "=")
		if written[name] == value {
			return true
		}
	}
	return false
}

// elementEnd zwraca miejsce za elementem razem z jego zawartością: za "/>" albo za znacznikiem zamykającym.
// Gdy zamknięcia nie ma (plik w trakcie pisania), zwraca koniec znacznika otwierającego.
func elementEnd(text string, e element) int {
	if text[e.Close] == '/' {
		return e.End
	}
	depth := 1
	for i := e.End; i < len(text); {
		at := strings.IndexByte(text[i:], '<')
		if at < 0 {
			break
		}
		i += at
		rest := text[i:]
		skipTo := func(open, close string) int {
			end := strings.Index(text[i+len(open):], close)
			if end < 0 {
				return len(text)
			}
			return i + len(open) + end + len(close)
		}
		switch {
		case strings.HasPrefix(rest, "<!--"):
			i = skipTo("<!--", "-->")
		case strings.HasPrefix(rest, "<![CDATA["):
			i = skipTo("<![CDATA[", "]]>")
		case strings.HasPrefix(rest, "<?"):
			i = skipTo("<?", "?>")
		case strings.HasPrefix(rest, "</"):
			i = skipTo("</", ">")
			if depth--; depth == 0 {
				return i
			}
		case strings.HasPrefix(rest, "<!"):
			i = skipTo("<!", ">")
		default:
			inner, ok := startTag(text, i)
			if !ok {
				return e.End
			}
			if text[inner.Close] != '/' {
				depth++
			}
			i = inner.End
		}
	}
	return e.End
}

// insertion to zmiana tekstu po upuszczeniu kontrolki: co wstawić i gdzie (pozycja w bajtach).
type insertion struct {
	Offset int
	Text   string
	Caret  int // miejsce tuż za "<" wstawionego znacznika, liczone od Offset
}

// place wylicza wstawienie zapisu kontrolki względem elementu, którego znacznik zaczyna się w podanym wierszu:
// "before" i "after" stawiają ją obok, z tym samym wcięciem, a "inside" jako ostatnie dziecko, o jedno wcięcie
// głębiej. Element zapisany jednym znacznikiem ("<group/>") nie ma środka, więc "inside" znaczy wtedy "after".
func place(text string, line int, where, snippet string) (insertion, bool) {
	var target element
	found := false
	for _, e := range elements(text) {
		if strings.Count(text[:e.Start], "\n")+1 == line {
			target, found = e, true
			break
		}
	}
	if !found {
		return insertion{}, false
	}
	lineStart := strings.LastIndexByte(text[:target.Start], '\n') + 1
	indent := text[lineStart:target.Start]
	if strings.TrimSpace(indent) != "" {
		indent = indent[:len(indent)-len(strings.TrimLeft(indent, " \t"))] // znacznik nie zaczyna wiersza
	}
	end := elementEnd(text, target)
	switch {
	case where == "before":
		return insertion{lineStart, indent + snippet + "\n", len(indent) + 1}, true
	case where == "inside" && text[target.Close] != '/' && end > target.End:
		closing := strings.LastIndex(text[:end], "</")
		closeLine := strings.LastIndexByte(text[:closing], '\n') + 1
		if strings.TrimSpace(text[closeLine:closing]) != "" {
			// zamknięcie stoi w tym samym wierszu co treść: nowy element dostaje własny wiersz przed nim
			return insertion{closing, "\n" + indent + "  " + snippet + "\n" + indent, len(indent) + 4}, true
		}
		return insertion{closeLine, indent + "  " + snippet + "\n", len(indent) + 3}, true
	}
	lineEnd := len(text)
	if at := strings.IndexByte(text[end:], '\n'); at >= 0 {
		lineEnd = end + at
	}
	return insertion{lineEnd, "\n" + indent + snippet, len(indent) + 2}, true
}
