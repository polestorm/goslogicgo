package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/polestorm/goslogicgo/schema"
)

// Okna z tabeli: lista z wyszukiwaniem i okno jednego rekordu, w układzie przykładu „contacts”. To punkt
// wyjścia do dalszej pracy w edytorze, nie ostateczny wygląd: powstają zwykłe pliki, które autor zmienia.

// caption robi z nazwy kolumny tytuł pola: „PayDays” daje „Pay days”, a klucz obcy „CategoryId” daje „Category”.
func caption(name string, foreign bool) string {
	if foreign && len(name) > 2 && strings.HasSuffix(name, "Id") {
		name = name[:len(name)-2]
	}
	var b strings.Builder
	runes := []rune(name)
	for i, r := range runes {
		if i > 0 && unicode.IsUpper(r) && (unicode.IsLower(runes[i-1]) || i+1 < len(runes) && unicode.IsLower(runes[i+1])) {
			b.WriteRune(' ')
			r = unicode.ToLower(r)
		}
		if r == '_' {
			r = ' '
		}
		b.WriteRune(r)
	}
	return b.String()
}

// singular zgaduje nazwę jednego rekordu z nazwy tabeli w liczbie mnogiej: Customers, Categories, Boxes.
func singular(table string) string {
	switch {
	case strings.HasSuffix(table, "ies") && len(table) > 3:
		return table[:len(table)-3] + "y"
	case strings.HasSuffix(table, "xes"), strings.HasSuffix(table, "ses"), strings.HasSuffix(table, "ches"):
		return table[:len(table)-2]
	case strings.HasSuffix(table, "s") && !strings.HasSuffix(table, "ss") && len(table) > 1:
		return table[:len(table)-1]
	}
	return table
}

var xmlEscape = strings.NewReplacer("&", "&amp;", "<", "&lt;", `"`, "&quot;")

// shown zwraca kolumnę tekstową, którą pokazuje się zamiast klucza rekordu: pierwszą tekstową spoza klucza.
func shown(t *schema.Table) *schema.Column {
	for _, c := range t.Columns {
		if c.Type.Kind == schema.Text && !c.PrimaryKey {
			return c
		}
	}
	return nil
}

// windowNames to nazwy okien, które powstają z tabeli.
func windowNames(table string) (list, record string) {
	return table + "Window", singular(table) + "Form"
}

// generated to treść czterech plików dwóch okien.
type generated struct {
	Names []string
	Texts []string
}

// windowsFor pisze okna tabeli. Tabela musi mieć klucz z jednej kolumny, bo okno rekordu otwiera się kluczem.
func windowsFor(s *schema.Schema, t *schema.Table) (generated, error) {
	if len(t.PrimaryKey) != 1 {
		return generated{}, fmt.Errorf("tabela %s nie ma klucza głównego z jednej kolumny, a okno rekordu otwiera się kluczem", t.Name.Text)
	}
	key := t.PrimaryKey[0].Name.Text
	table := t.Name.Text
	listName, recordName := windowNames(table)

	// --- lista ---
	var columns, selects, joins, searched []string
	selects = append(selects, "t."+quoted(key))
	for _, c := range t.Columns {
		if c.PrimaryKey || len(columns) >= 8 {
			continue
		}
		name, field := c.Name.Text, c.Name.Text
		attrs := ""
		target := (*schema.Table)(nil)
		if c.References != nil {
			target = s.Table(c.References.Table.Text)
		}
		switch {
		case target != nil && shown(target) != nil && len(target.PrimaryKey) == 1:
			// zamiast klucza obcego lista pokazuje nazwę z tabeli, na którą wskazuje
			alias := fmt.Sprintf("r%d", len(joins)+1)
			kind := "left join"
			if c.NotNull {
				kind = "join"
			}
			joins = append(joins, fmt.Sprintf("    %s %s %s on %s.%s = t.%s", kind, quoted(target.Name.Text), alias,
				alias, quoted(target.PrimaryKey[0].Name.Text), quoted(name)))
			field = caption(name, true)
			field = strings.ReplaceAll(field, " ", "")
			if t.Column(field) != nil || !plainName(field) {
				field += "Name" // nazwa zajęta przez kolumnę albo będąca słowem SQL
			}
			selects = append(selects, fmt.Sprintf("%s.%s as %s", alias, quoted(shown(target).Name.Text), field))
		default:
			selects = append(selects, "t."+quoted(name))
			if c.Type.Kind == schema.Text {
				searched = append(searched, "t."+quoted(name)+" like '%' || [Search] || '%'")
			}
		}
		if c.Type.Kind == schema.Decimal && target == nil {
			attrs = fmt.Sprintf(` decimals="%d"`, c.Type.Scale)
		}
		if len(columns) == 0 {
			attrs += ` sorted="asc" grow="true"`
		}
		columns = append(columns, fmt.Sprintf(`    <column field="%s" caption="%s"%s/>`, field, xmlEscape.Replace(caption(name, c.References != nil)), attrs))
	}
	if len(columns) == 0 {
		return generated{}, fmt.Errorf("tabela %s nie ma kolumn poza kluczem, więc lista nie miałaby czego pokazać", table)
	}
	var listForm, listScript strings.Builder
	listForm.WriteString("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n")
	fmt.Fprintf(&listForm, "<form name=\"%s\" caption=\"%s\">\n", listName, xmlEscape.Replace(caption(table, false)))
	listForm.WriteString("  <appbar>\n    <user/>\n    <themes/>\n    <close/>\n  </appbar>\n")
	if len(searched) > 0 {
		listForm.WriteString("  <edit name=\"Search\" placeholder=\"Szukaj\" update=\"typing\"/>\n")
	}
	listForm.WriteString("  <grid name=\"List\" sortable=\"true\" pagesize=\"20\">\n" + strings.Join(columns, "\n") + "\n  </grid>\n")
	listForm.WriteString("  <buttons>\n    <button name=\"New\" caption=\"Nowy\"/>\n  </buttons>\n  <debug lines=\"8\"/>\n</form>\n")

	fmt.Fprintf(&listScript, "// Lista z tabeli %s. Okno powstało z tabeli w edytorze projektu; zmieniaj je dowolnie.\n\n", table)
	fmt.Fprintf(&listScript, "form [%s];\n\ngrid [List] for sql(\n    select %s\n    from %s t\n", listName, strings.Join(selects, ", "), quoted(table))
	if len(joins) > 0 {
		listScript.WriteString(strings.Join(joins, "\n") + "\n")
	}
	if len(searched) > 0 {
		listScript.WriteString("    where " + strings.Join(searched, "\n       or ") + "\n")
	}
	listScript.WriteString(");\n\n")
	fmt.Fprintf(&listScript, "on click in [New] { new [%s]; }\n\n// Dwuklik albo Enter na wierszu otwiera rekord; w nawiasie stoi jego klucz.\n", recordName)
	fmt.Fprintf(&listScript, "on open in [List] as $row { open [%s]($row.%s); }\n", recordName, key)

	// --- rekord ---
	var fields []string
	for _, c := range t.Columns {
		if c.Auto {
			continue // klucz nadaje baza
		}
		name := c.Name.Text
		attrs := fmt.Sprintf(`name="%s" caption="%s"`, name, xmlEscape.Replace(caption(name, c.References != nil)))
		if c.NotNull && c.Type.Kind != schema.Bool {
			attrs += ` required="true"`
		}
		target := (*schema.Table)(nil)
		if c.References != nil {
			target = s.Table(c.References.Table.Text)
		}
		switch {
		case target != nil && shown(target) != nil:
			// pole nazywa się jak kolumna z kluczem obcym, więc listę daje baza (ADR 0001 pkt 117)
			fields = append(fields, fmt.Sprintf("  <lookup %s>\n    <column field=\"%s\" caption=\"%s\"/>\n  </lookup>", attrs,
				shown(target).Name.Text, xmlEscape.Replace(caption(shown(target).Name.Text, false))))
		case c.Type.Kind == schema.Int:
			fields = append(fields, fmt.Sprintf(`  <number %s decimals="0"/>`, attrs))
		case c.Type.Kind == schema.Decimal:
			fields = append(fields, fmt.Sprintf(`  <number %s decimals="%d"/>`, attrs, c.Type.Scale))
		case c.Type.Kind == schema.Bool:
			fields = append(fields, fmt.Sprintf(`  <check %s/>`, attrs))
		case c.Type.Kind == schema.Date:
			fields = append(fields, fmt.Sprintf(`  <date %s/>`, attrs))
		case c.Type.Kind == schema.DateTime:
			fields = append(fields, fmt.Sprintf(`  <date %s as="datetime"/>`, attrs))
		case c.Type.MaxLength > 0:
			fields = append(fields, fmt.Sprintf(`  <edit %s maxlength="%d"/>`, attrs, c.Type.MaxLength))
		default:
			fields = append(fields, fmt.Sprintf(`  <edit %s/>`, attrs))
		}
	}
	if len(fields) == 0 {
		return generated{}, errors.New("tabela ma tylko klucz nadawany przez bazę, więc okno rekordu nie miałoby pól")
	}
	var recordForm, recordScript strings.Builder
	recordForm.WriteString("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n")
	fmt.Fprintf(&recordForm, "<form name=\"%s\" caption=\"%s\">\n", recordName, xmlEscape.Replace(caption(singular(table), false)))
	recordForm.WriteString("  <appbar>\n    <user/>\n    <themes/>\n  </appbar>\n" + strings.Join(fields, "\n") + "\n")
	recordForm.WriteString("  <buttons>\n    <button name=\"Save\" caption=\"Zapisz\" default=\"true\" type=\"save\"/>\n")
	recordForm.WriteString("    <button name=\"Delete\" caption=\"Usuń\" type=\"delete\" confirm=\"Usunąć rekord?\"/>\n")
	recordForm.WriteString("    <button name=\"Cancel\" caption=\"Anuluj\" cancel=\"true\"/>\n  </buttons>\n  <debug lines=\"8\"/>\n</form>\n")

	fmt.Fprintf(&recordScript, "// Jeden rekord tabeli %s. Pola o nazwach kolumn wypełniają się same, a przycisk type=\"save\" zapisuje rekord.\n\n", table)
	fmt.Fprintf(&recordScript, "form [%s] for @%s as $record;\n\n", recordName, quoted(table))
	fmt.Fprintf(&recordScript, "after save   { close $record.%s; }\nafter delete { close; }\n\non click in [Cancel] { close; }\n", key)

	return generated{
		Names: []string{listName + formSuffix, listName + scriptSuffix, recordName + formSuffix, recordName + scriptSuffix},
		Texts: []string{listForm.String(), listScript.String(), recordForm.String(), recordScript.String()},
	}, nil
}

// writeNew zapisuje nowe pliki; żaden nie może już istnieć, a gdy któregoś nie da się zapisać, zapisane znikają.
func writeNew(dir string, names, texts []string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		for _, name := range names {
			if strings.EqualFold(e.Name(), name) {
				return fmt.Errorf("plik %s już istnieje", e.Name())
			}
		}
	}
	var made []string // sprzątamy tylko to, co sami utworzyliśmy
	for i, name := range names {
		f, err := os.OpenFile(filepath.Join(dir, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if err == nil {
			made = append(made, name)
			_, err = f.WriteString(texts[i])
			if closeErr := f.Close(); err == nil {
				err = closeErr
			}
		}
		if err != nil {
			for _, name := range made {
				os.Remove(filepath.Join(dir, name))
			}
			return err
		}
	}
	return nil
}
