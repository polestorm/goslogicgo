package schema

import (
	"flag"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/polestorm/goslogicgo/internal/ebnf"
	"github.com/polestorm/goslogicgo/syntax"
)

const grammarFile = "../docs/grammar.ebnf"

func mustGrammar(t testing.TB) *ebnf.Grammar {
	t.Helper()
	src, err := os.ReadFile(grammarFile)
	if err != nil {
		t.Fatal(err)
	}
	g, err := ebnf.Parse(string(src))
	if err != nil {
		t.Fatalf("%s: %v", grammarFile, err)
	}
	return g
}

// grammarTokens turns the tokens of the lexer into those of the grammar; ok is false after an error of the lexer.
func grammarTokens(src string) (out []ebnf.Token, ok bool) {
	toks, errs := syntax.Tokens([]byte(src), true, 1)
	for _, t := range toks[:len(toks)-1] {
		var e ebnf.Token
		switch t.Kind {
		case syntax.Ident, syntax.Keyword:
			e = ebnf.Token{Lit: t.Word, Classes: []string{"Word"}}
		case syntax.Int:
			e.Classes = []string{"Integer"}
		case syntax.Decimal:
			e.Classes = []string{"Decimal"}
		case syntax.SQLString:
			e.Classes = []string{"QueryText"}
		case syntax.String:
			if syntax.QuotedName(t) {
				e.Classes = []string{"QuotedName"}
			}
		case syntax.Var, syntax.Table: // the schema file has none
		default:
			e.Lit = t.Kind.String()
		}
		out = append(out, e)
	}
	return out, len(errs) == 0
}

func lexSchema(src string) []ebnf.Token { toks, _ := grammarTokens(src); return toks }

// beyondGrammar are the errors about what a right notation says: names, keys and sizes.
var beyondGrammar = []string{ErrDuplicate, ErrPrimaryKey, ErrUnknownReference, ErrAuto, ErrDecimal, ErrOnDelete, ErrCheck}

// compare checks that the grammar and the reader of the schema give the same answer about a file, and returns that answer.
func compare(t *testing.T, g *ebnf.Grammar, src string) bool {
	t.Helper()
	_, errs := Parse([]byte(src), Options{MaxErrors: 1000})
	toks, ok := grammarTokens(src)
	accepted := ok && g.Accepts("SchemaFile", toks, nil)
	for _, e := range errs {
		tooDeep := strings.HasSuffix(e.Msg, "nested too deep")
		if (e.Code == ErrDecimal || tooDeep) && !accepted {
			return false // the size of decimal is missing, which the grammar sees too, or the parser skipped the rest and did not see what is wrong there
		}
		if tooDeep || strings.HasSuffix(e.Msg, "is too large") || slices.Contains(beyondGrammar, e.Code) {
			continue
		}
		if accepted {
			t.Errorf("the grammar describes this file, and the parser refuses it: %v\n%s", e, src)
		}
		return false
	}
	if !accepted {
		t.Errorf("the parser reads the notation of this file, and the grammar does not describe it: %v\n%s", errs, src)
	}
	return accepted
}

// schemaTexts returns the schema files of the examples and every string of the tests that may be a piece of one.
func schemaTexts(t *testing.T) []string {
	t.Helper()
	var out []string
	for _, pattern := range []string{"../examples/*/schema.sql", "*_test.go", "../check/*_test.go", "../sqldb/*_test.go", "../sqlimport/*_test.go"} {
		files, err := filepath.Glob(pattern)
		if err != nil || len(files) == 0 {
			t.Fatalf("%s: no files: %v", pattern, err)
		}
		for _, name := range files {
			src, err := os.ReadFile(name)
			if err != nil {
				t.Fatal(err)
			}
			if strings.HasSuffix(name, ".sql") {
				out = append(out, string(src))
				continue
			}
			for _, piece := range ebnf.StringsIn(src) {
				out = append(out, piece, head+piece, head+"create table T ("+piece+");", head+"create table T (A int, check ("+piece+"));")
			}
		}
	}
	return out
}

// TestGrammarLists: the lists of the grammar are the lists of the parser.
// REQ: SCH-008
func TestGrammarLists(t *testing.T) {
	g := mustGrammar(t)
	var types, dialects []string
	for word := range typeWords {
		types = append(types, word)
	}
	for _, word := range g.Literals("Engine") {
		if slices.Contains([]string{"schema", "for", ";"}, word) {
			continue
		}
		dialects = append(dialects, word)
	}
	inGrammar := append(g.Literals("PlainType"), "varchar", "decimal", "numeric") // these three take numbers and stand in ColumnType
	slices.Sort(types)
	slices.Sort(inGrammar)
	if !slices.Equal(types, inGrammar) {
		t.Errorf("types: the grammar has %v, the parser %v", inGrammar, types)
	}
	if !slices.Equal(dialects, Dialects) {
		t.Errorf("engines: the grammar has %v, the parser %v", dialects, Dialects)
	}
}

var (
	grammarRounds = flag.Int("grammar.rounds", 600, "how many schema files TestGrammarAgreesWithParser makes up")
	grammarSeed   = flag.Uint64("grammar.seed", 1, "the seed of these files")
)

// TestGrammarAgreesWithParser: the grammar and the parser give the same answer about the examples, the texts of the tests, files made up
// from the grammar, and all of these with one token changed.
// REQ: SCH-008
func TestGrammarAgreesWithParser(t *testing.T) {
	g := mustGrammar(t)
	var right []string
	for _, src := range schemaTexts(t) {
		if compare(t, g, src) {
			right = append(right, src)
		}
	}
	w := ebnf.NewWriter(g, *grammarSeed, lexSchema)
	words := g.Words()
	written, changed, stillGood := 0, 0, 0
	for i := range *grammarRounds {
		if t.Failed() {
			break
		}
		src := right[w.Intn(len(right))]
		if i%2 == 0 {
			src = w.Text("SchemaFile") + " " + w.Text("Table") + " " + w.Text("Table")
			if compare(t, g, src) {
				written++
			}
		}
		toks, _ := syntax.Tokens([]byte(src), true, 0)
		if len(toks) < 2 || len(toks) > 1500 {
			continue
		}
		var texts []string
		for _, tok := range toks[:len(toks)-1] {
			texts = append(texts, src[tok.Pos.Offset:tok.End])
		}
		for range 5 {
			changed++
			if compare(t, g, w.Change(texts, words)) {
				stillGood++
			}
		}
	}
	t.Logf("%d right texts, %d files written; %d changed, %d still good", len(right), written, changed, stillGood)
	if len(right) < 50 || written < *grammarRounds*4/10 || stillGood < changed/20 {
		t.Error("the files are too much alike to check anything")
	}
	if *grammarRounds < 5000 {
		return
	}
	if missing := w.NotWritten("SchemaFile"); len(missing) > 0 {
		t.Errorf("no file was written with %s", strings.Join(missing, ", "))
	}
}

// FuzzGrammar: the grammar and the parser give the same answer about any text.
// REQ: SCH-008
func FuzzGrammar(f *testing.F) {
	g := mustGrammar(f)
	files, _ := filepath.Glob("../examples/*/schema.sql")
	for _, name := range files {
		if src, err := os.ReadFile(name); err == nil && len(src) < 3000 {
			f.Add(string(src))
		}
	}
	for seed := range uint64(40) {
		f.Add(ebnf.NewWriter(g, seed, lexSchema).Text("SchemaFile"))
	}
	f.Fuzz(func(t *testing.T, src string) {
		if len(src) <= 4000 {
			compare(t, g, src)
		}
	})
}
