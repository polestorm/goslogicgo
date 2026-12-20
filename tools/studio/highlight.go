package main

import (
	"strings"

	"github.com/polestorm/gohighlightgo/highlight"
	"github.com/polestorm/goslogicgo/syntax"
)

// slogicDefinition to opis języka slogic dla gohighlightgo. Słowa bierze z pakietu syntax, więc nowe słowo
// języka koloruje się bez zmiany tutaj. Słowa pliku programu (database, start, …) nie są zastrzeżone w języku,
// ale w edytorze wyglądają jak słowa kluczowe.
func slogicDefinition() string {
	var b strings.Builder
	b.WriteString("name slogic\n")
	var keywords, constants []string
	for _, word := range syntax.Keywords() {
		switch word {
		case "true", "false", "null":
			constants = append(constants, word)
		default:
			keywords = append(keywords, word)
		}
	}
	b.WriteString("keyword " + strings.Join(keywords, " ") + "\n")
	b.WriteString("keyword program version database schema start readonly from matching by of\n")
	b.WriteString("type " + strings.Join(syntax.Types, " ") + "\n")
	b.WriteString("builtin " + strings.Join(constants, " ") + "\n")
	b.WriteString("sigil $ : attr\n")
	b.WriteString("sigil @ : type\n")
	b.WriteString("line-comment //\n")
	b.WriteString("block-comment /* */\n")
	b.WriteString("string \" \" : escapes interp=braces\n")
	b.WriteString("string ' ' : doubled\n")
	b.WriteString("operators +-*/%<>=!?:\n")
	b.WriteString("calls\n")
	return b.String()
}

func init() {
	if err := highlight.Register([]byte(slogicDefinition())); err != nil {
		panic(err)
	}
}

// language nazywa język podświetlania pliku projektu po jego nazwie.
func language(name string) string {
	switch {
	case strings.HasSuffix(name, ".slogic"):
		return "slogic"
	case strings.HasSuffix(name, ".sform.xml"):
		return "xml"
	case strings.HasSuffix(name, ".sql"):
		return "sql"
	}
	return ""
}
