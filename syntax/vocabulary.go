package syntax

import "strings"

// Cursor marks, in a Word's Insert pattern, the place where an editor puts the caret after inserting it.
const Cursor = "|"

// Next marks, in an Insert pattern, a further place to fill in, after Cursor and in the order of the text. An editor
// goes from one to the next, or removes the marks. The sign does not occur in the language.
const Next = "‸"

// The kinds of a Word.
const (
	WordStatement   = "statement"   // a command inside a block or a function
	WordBlock       = "block"       // the header of a block: rules, on, before, after, function
	WordDeclaration = "declaration" // a line at the top of a window file: form, detail, grid
	WordProgram     = "program"     // a line of app.slogic
	WordAction      = "action"      // a data action: save, delete, new, cancel, first, prior, next, last
	WordType        = "type"        // a type name
	WordOperator    = "operator"    // and, or, not
	WordValue       = "value"       // a value or an expression that starts with a word
	WordClause      = "clause"      // a word that has a meaning only inside one construct
)

// The places a Word, an Event or a Function may stand in.
const (
	InWindow  = "window"  // the script of a window
	InShared  = "shared"  // a shared file, which holds functions only
	InProgram = "program" // app.slogic
)

// Word describes one word of the language for a tool that completes or explains source code.
type Word struct {
	Name     string   // as written in source code, in lower case
	Kind     string   // one of the Word… constants
	Reserved bool     // a keyword: it cannot name a function; other words mean something in one place only
	Files    []string // where the word may stand: InWindow, InShared, InProgram
	Insert   string   // what an editor inserts for the construct the word starts, with Cursor and Next; empty: the word itself
	Doc      string   // one or two sentences
}

// Function describes one built-in function.
type Function struct {
	Name      string // in the spelling of the specification, such as addDays; names are found without regard to case
	Signature string // the call with the names of its arguments, such as round(n, places)
	Result    string // a type name, or a description when the type follows from the arguments
	MinArgs   int
	MaxArgs   int  // below zero: no upper limit
	Code      bool // may be called in code
	Query     bool // may be called inside sql( … )
	Aggregate bool // count, sum, min, max, avg
	Doc       string
}

// Event describes a block a script may have that does not come from a control of the form: the events of the
// window and the interceptions of data actions. The events of controls come from the vocabulary of the form
// library.
type Event struct {
	Name   string   // the header without its block, such as "before save"
	Grid   bool     // may also be written for a grid: before delete in [Lines] as $row
	Files  []string // where the block may stand
	Insert string   // what an editor inserts, with Cursor
	Doc    string
}

// Property describes a word written after a dot that comes neither from the schema nor from the form file.
type Property struct {
	Name   string // in the spelling of the specification, such as isEmpty
	Owner  string // what stands before the dot, in words
	Result string // a type name, or a description
	Doc    string
}

// Vocabulary is everything a tool needs to complete and explain source code that does not come from the program
// itself: the words of the language, the built-in functions, the events of a window and the properties of the
// language. Names of controls, tables and columns come from the form files and the schema.
type Vocabulary struct {
	Words      []Word
	Functions  []Function
	Events     []Event
	Properties []Property
	// SQLMeta lists the functions of sqlmeta, which a program may call as sqlmeta.name( … ) after the line
	// library sqlmeta; in app.slogic. The result "rows" goes to a grid or a for loop.
	SQLMeta []Function
}

// Vocab returns the vocabulary of the language. Every reserved word, action, type and built-in function is in it;
// the tests of the package keep it in step with the parser. The caller may change what it gets.
func Vocab() Vocabulary {
	v := Vocabulary{
		Words:      append([]Word(nil), words...),
		Functions:  append([]Function(nil), functions...),
		Events:     append([]Event(nil), events...),
		Properties: append([]Property(nil), properties...),
		SQLMeta:    append([]Function(nil), sqlMeta...),
	}
	for i := range v.Words {
		v.Words[i].Reserved = keywords[v.Words[i].Name]
		v.Words[i].Files = append([]string(nil), v.Words[i].Files...)
	}
	for i := range v.Events {
		v.Events[i].Files = append([]string(nil), v.Events[i].Files...)
	}
	return v
}

var (
	inCode   = []string{InWindow, InShared}
	inWindow = []string{InWindow}
	inApp    = []string{InProgram}
	inAny    = []string{InWindow, InShared, InProgram}
)

var words = []Word{
	// statements
	{Name: "let", Kind: WordStatement, Files: inCode, Insert: "let $| = ‸;",
		Doc: "Declares a variable. At the top of a window file, outside blocks, it is a variable of the window."},
	{Name: "if", Kind: WordStatement, Files: inCode, Insert: "if | {\n  ‸\n}",
		Doc: "Runs the block when the condition is true; else gives the other branch. As an expression it gives a value: if $a { $x } else { $y }."},
	{Name: "else", Kind: WordClause, Files: inCode, Insert: "else {\n  |\n}",
		Doc: "The branch of if that runs when the condition is false; else if continues the chain."},
	{Name: "for", Kind: WordStatement, Files: inCode, Insert: "for $row in | {\n  ‸\n}",
		Doc: "Repeats the block for every row of a grid or a query, for every control of a container or for every element of an array; for $i = 1 to 10 { … } counts. In form, detail and grid lines it joins the thing on the screen with its data."},
	{Name: "to", Kind: WordClause, Files: inCode,
		Doc: "In a counting loop, the last number: for $i = 1 to 10 { … }. In add, the array: add $name to $names;."},
	{Name: "step", Kind: WordClause, Files: inCode,
		Doc: "In a counting loop, how far each turn moves: for $i = 10 to 1 step -1 { … }. Without it, by 1."},
	{Name: "break", Kind: WordStatement, Files: inCode, Insert: "break;|", Doc: "Leaves the nearest loop."},
	{Name: "continue", Kind: WordStatement, Files: inCode, Insert: "continue;|", Doc: "Goes to the next turn of the nearest loop."},
	{Name: "add", Kind: WordStatement, Files: inCode, Insert: "add | to $‸;",
		Doc: "Adds an element at the end of an array: add $row.Name to $names;."},
	{Name: "in", Kind: WordClause, Files: inCode,
		Doc: "Names what a loop goes through (for $row in [Lines]) or the control an event belongs to (on click in [Save])."},
	{Name: "while", Kind: WordStatement, Files: inCode, Insert: "while | {\n  ‸\n}",
		Doc: "Repeats the block as long as the condition is true."},
	{Name: "return", Kind: WordStatement, Files: inCode, Insert: "return |;",
		Doc: "Ends the function and gives its result; in a block it ends the block."},
	{Name: "log", Kind: WordStatement, Files: inCode, Insert: "log \"|\";",
		Doc: "Writes a line to the debugging log: log \"price = {$row.Price}\";. A run without debugging shows nothing, so the line may stay in the code."},
	{Name: "fail", Kind: WordStatement, Files: inCode, Insert: "fail \"|\";",
		Doc: "Stops what is running and shows the message. With a control first (fail [Price], \"…\";) the message stands at that field. In a before block it stops the action."},
	{Name: "open", Kind: WordStatement, Files: inWindow, Insert: "open [|];",
		Doc: "Opens a window; the key of the record goes in parentheses: open [ProductForm]($row.Id). As an expression it waits until the window closes and gives its result."},
	{Name: "close", Kind: WordStatement, Files: inWindow, Insert: "close;|",
		Doc: "Closes the window. A value after the word is the result the opening window receives: close $row.Id;."},
	{Name: "fill", Kind: WordStatement, Files: inCode, Insert: "fill | from ‸;",
		Doc: "Copies values by name from a row into a row, a group, a panel or the window: fill $row from sql(select Price, Unit …);."},
	{Name: "ask", Kind: WordValue, Files: inWindow, Insert: "ask \"|\"",
		Doc: "Asks the user a question in a modal window and gives true or false: if ask \"Delete?\" { … }. A kind may stand before the text (info, warning, error, question); title, answers, yes, no, cancel and skip change the window. With three answers the value is empty when the user cancels."},
	{Name: "message", Kind: WordStatement, Files: inWindow, Insert: "message \"|\";",
		Doc: "Tells the user something in a modal window with one button: message \"Saved {$n} lines\";. A kind may stand before the text (info, warning, error, question); title, ok and skip change the window. The window shows when the event has finished and its data is saved; after fail it does not show."},
	{Name: "sql", Kind: WordValue, Files: inCode, Insert: "sql(|)",
		Doc: "A query in plain SQL, checked against the schema. A select gives rows, one row or one value; insert, update and delete stand as a statement of their own."},
	{Name: "login", Kind: WordStatement, Files: inAny, Insert: "login | as ‸;",
		Doc: "Records who is signed in: login $u.Id as $u.Name;. In app.slogic, login [LoginWindow]; names the window that asks for it."},
	{Name: "logout", Kind: WordStatement, Files: inWindow, Insert: "logout;|",
		Doc: "Signs the user out; after it user.isEmpty is true."},

	// blocks and declarations
	{Name: "function", Kind: WordBlock, Files: inCode, Insert: "function |(‸): ‸ {\n  ‸\n}",
		Doc: "Declares a function: function gross($net: decimal, $rate: decimal): decimal { … }. A function without a result has no type after the parentheses."},
	{Name: "rules", Kind: WordBlock, Files: inWindow, Insert: "rules {\n  |\n}",
		Doc: "Assignments that hold all the time, counted again after every event: [Rate].visible = [Currency] != \"PLN\";. For the rows of a grid: rules in [Lines] as $row { … }."},
	{Name: "on", Kind: WordBlock, Files: inWindow, Insert: "on | in [‸] {\n  ‸\n}",
		Doc: "Handles an event of a control (on click in [Save] { … }) or, without in, of the window (on show { … })."},
	{Name: "before", Kind: WordBlock, Files: inWindow, Insert: "before | {\n  ‸\n}",
		Doc: "Runs before a data action; fail inside it stops the action."},
	{Name: "after", Kind: WordBlock, Files: inWindow, Insert: "after | {\n  ‸\n}",
		Doc: "Runs after a data action that succeeded."},
	{Name: "form", Kind: WordDeclaration, Files: inWindow, Insert: "form [|] for @‸ as $record;",
		Doc: "The first line of a window file: names the window and, with for, the table whose record it shows. A window without data is form [Name];."},
	{Name: "detail", Kind: WordDeclaration, Files: inWindow, Insert: "detail [|] for @‸;",
		Doc: "Binds a grid to the rows of a table that belong to the record of the window; the foreign key of the schema joins them. The rows are saved with the record."},
	{Name: "grid", Kind: WordDeclaration, Files: inWindow, Insert: "grid [|] for ‸;",
		Doc: "Binds a grid to a whole table (for @Products) or to a query (for sql(select …))."},
	{Name: "as", Kind: WordClause, Files: inCode,
		Doc: "Gives a name: to the record of the window (form … as $record), to the row or control of an event (as $row), to the window being opened (open … as $w { … })."},

	// actions on data
	{Name: "save", Kind: WordAction, Files: inWindow, Insert: "save;|",
		Doc: "Saves the record of the window and the waiting rows of its detail grids in one transaction. It runs only when the form is valid and does not close the window."},
	{Name: "delete", Kind: WordAction, Files: inWindow, Insert: "delete;|",
		Doc: "Deletes the record of the window."},
	{Name: "new", Kind: WordAction, Files: inWindow, Insert: "new;|",
		Doc: "Starts a new record in the window. With a window name it opens that window on a new record: new [ProductForm];."},
	{Name: "cancel", Kind: WordAction, Files: inWindow, Insert: "cancel;|",
		Doc: "Drops the changes that were not saved."},
	{Name: "first", Kind: WordAction, Files: inWindow, Insert: "first;|",
		Doc: "Goes to the first record of the table of the window, in the order of the primary key."},
	{Name: "prior", Kind: WordAction, Files: inWindow, Insert: "prior;|",
		Doc: "Goes to the record before this one, in the order of the primary key; at the first record the window stays."},
	{Name: "next", Kind: WordAction, Files: inWindow, Insert: "next;|",
		Doc: "Goes to the record after this one, in the order of the primary key; at the last record the window stays."},
	{Name: "last", Kind: WordAction, Files: inWindow, Insert: "last;|",
		Doc: "Goes to the last record of the table of the window, in the order of the primary key."},

	// operators and values
	{Name: "and", Kind: WordOperator, Files: inCode, Doc: "True when both sides are true."},
	{Name: "or", Kind: WordOperator, Files: inCode, Doc: "True when at least one side is true."},
	{Name: "not", Kind: WordOperator, Files: inCode, Doc: "Turns true into false and false into true."},
	{Name: "null", Kind: WordValue, Files: inCode,
		Doc: "The empty value. It equals only null, and arithmetic with it gives null."},
	{Name: "true", Kind: WordValue, Files: inCode, Doc: "The bool value true."},
	{Name: "false", Kind: WordValue, Files: inCode, Doc: "The bool value false."},
	{Name: "user", Kind: WordValue, Files: inCode, Insert: "user.|",
		Doc: "The person who is signed in: user.id, user.name, user.isSet, user.isEmpty."},

	// types
	{Name: "text", Kind: WordType, Files: inCode, Doc: "A text of any length."},
	{Name: "int", Kind: WordType, Files: inCode, Doc: "A whole number."},
	{Name: "decimal", Kind: WordType, Files: inCode, Doc: "An exact decimal number, for money and quantities."},
	{Name: "bool", Kind: WordType, Files: inCode, Doc: "True or false."},
	{Name: "date", Kind: WordType, Files: inCode, Doc: "A calendar day."},
	{Name: "datetime", Kind: WordType, Files: inCode, Doc: "A day with the time of day."},
	{Name: "file", Kind: WordType, Files: inCode,
		Doc: "A document or a picture: a name and a content. It comes from a file field or a library and goes to a file field, a viewer or a library."},

	// words with a meaning in one place
	{Name: "from", Kind: WordClause, Files: []string{InWindow, InShared, InProgram},
		Doc: "In fill: the row the values come from. In a library line of app.slogic: where its Go package is, so that slogic can compile it in: library barcode from \"example.com/go/barcode\" version \"v1.0.0\"; or a directory: from \"../go/qms\"."},
	{Name: "matching", Kind: WordClause, Files: inCode,
		Doc: "In fill: copy only the names both sides have, without an error for the rest: fill matching [Address] from @Customers([CustomerId]);."},
	{Name: "readonly", Kind: WordClause, Files: inWindow,
		Doc: "After open: the window shows the record without letting the user change it."},
	{Name: "autosave", Kind: WordClause, Files: inWindow,
		Doc: "At the end of the form line: going to another record saves a changed record first, instead of refusing to leave it."},
	{Name: "by", Kind: WordClause, Files: inWindow,
		Doc: "In a detail line: the foreign key column that joins the rows with the record, when the schema has more than one."},
	{Name: "of", Kind: WordClause, Files: inWindow,
		Doc: "In a detail line: the grid whose current row the rows belong to. The parser reads it; the second level of details does not run yet."},
	{Name: "answers", Kind: WordClause, Files: inWindow,
		Doc: "In ask: the set of buttons, yesno, okcancel or yesnocancel."},
	{Name: "yesnocancel", Kind: WordClause, Files: inWindow,
		Doc: "In ask … answers: the buttons Yes, No and Cancel; the value is empty when the user cancels."},
	{Name: "title", Kind: WordClause, Files: inWindow, Doc: "In ask and message: the title of the window: title \"Stock\"."},
	{Name: "ok", Kind: WordClause, Files: inWindow, Doc: "In message: the caption of the button: ok \"Got it\"."},
	{Name: "info", Kind: WordClause, Files: inWindow, Doc: "Before the text of ask or message: a window that informs. The default of message."},
	{Name: "warning", Kind: WordClause, Files: inWindow, Doc: "Before the text of ask or message: a window that warns."},
	{Name: "error", Kind: WordClause, Files: inWindow, Doc: "Before the text of ask or message: a window that reports an error."},
	{Name: "question", Kind: WordClause, Files: inWindow, Doc: "Before the text of ask or message: a window that asks. The default of ask."},
	{Name: "yesno", Kind: WordClause, Files: inWindow, Doc: "In ask … answers: the buttons Yes and No."},
	{Name: "okcancel", Kind: WordClause, Files: inWindow, Doc: "In ask … answers: the buttons OK and Cancel."},
	{Name: "yes", Kind: WordClause, Files: inWindow, Doc: "In ask: the caption of the confirming button: yes \"Delete\"."},
	{Name: "no", Kind: WordClause, Files: inWindow, Doc: "In ask: the caption of the refusing button: no \"Keep\"."},
	{Name: "skip", Kind: WordClause, Files: inWindow,
		Doc: "In ask and message: offer the user not to be shown this window again."},

	// app.slogic
	{Name: "program", Kind: WordProgram, Files: inApp, Insert: "program \"|\" version \"1.0\";",
		Doc: "The name of the program and, optionally, its version, shown in the bar of the application."},
	{Name: "version", Kind: WordClause, Files: inApp, Doc: "In the program line: the version of the program. In a library line: the version of its Go module."},
	{Name: "language", Kind: WordProgram, Files: inApp, Insert: "language |;",
		Doc: "The language of the texts the program does not write itself (buttons of questions, messages about errors) and of numbers and dates: en or pl. Without this line it is en."},
	{Name: "en", Kind: WordClause, Files: inApp, Doc: "In language: English."},
	{Name: "pl", Kind: WordClause, Files: inApp, Doc: "In language: Polish."},
	{Name: "database", Kind: WordProgram, Files: inApp, Insert: "database \"|\" schema \"schema.sql\";",
		Doc: "The database of the program and the file with its schema. Required when a script uses @ or sql( … ). A program on a database server names no database here (database schema \"schema.sql\";): connection.ini does."},
	{Name: "schema", Kind: WordClause, Files: inApp, Doc: "In the database line: the file with the schema."},
	{Name: "library", Kind: WordProgram, Files: inApp, Insert: "library |;",
		Doc: "A library of functions the program needs: library barcode; and then barcode.qr(…). The program that runs the scripts must have been built with it. library sqlmeta; is always there: it lets the program read the structure of its database."},
	{Name: "binary", Kind: WordProgram, Files: inApp, Insert: "binary \"|\";",
		Doc: "The name of the file that runs the program in a package: binary \"qms\"; gives qms.exe on Windows. Without it the file is called slrun."},
	{Name: "start", Kind: WordProgram, Files: inApp, Insert: "start [|];",
		Doc: "The window the program opens first. Required when the program has more than one window."},
	{Name: "runmode", Kind: WordProgram, Files: inApp, Insert: "runmode |;",
		Doc: "How the program shows itself when started: browser (a tab), window (an application window) or server (it only listens)."},
	{Name: "browser", Kind: WordClause, Files: inApp, Doc: "In runmode: a tab of the default browser."},
	{Name: "window", Kind: WordClause, Files: inApp, Doc: "In runmode: an application window without tabs and bars."},
	{Name: "server", Kind: WordClause, Files: inApp, Doc: "In runmode: no window; the program only listens."},
}

var functions = []Function{
	{Name: "coalesce", Signature: "coalesce(a, b, …)", Result: "the type of a", MinArgs: 2, MaxArgs: -1, Code: true, Query: true,
		Doc: "The first argument that is not null."},
	{Name: "nullif", Signature: "nullif(a, b)", Result: "the type of a", MinArgs: 2, MaxArgs: 2, Code: true, Query: true,
		Doc: "Null when a equals b, otherwise a."},
	{Name: "upper", Signature: "upper(t)", Result: "text", MinArgs: 1, MaxArgs: 1, Code: true, Query: true,
		Doc: "The text in upper case."},
	{Name: "lower", Signature: "lower(t)", Result: "text", MinArgs: 1, MaxArgs: 1, Code: true, Query: true,
		Doc: "The text in lower case."},
	{Name: "trim", Signature: "trim(t)", Result: "text", MinArgs: 1, MaxArgs: 1, Code: true, Query: true,
		Doc: "The text without spaces at its start and end."},
	{Name: "length", Signature: "length(t)", Result: "int", MinArgs: 1, MaxArgs: 1, Code: true, Query: true,
		Doc: "The number of characters of the text."},
	{Name: "replace", Signature: "replace(t, old, new)", Result: "text", MinArgs: 3, MaxArgs: 3, Code: true, Query: true,
		Doc: "The text with every occurrence of old replaced by new."},
	{Name: "substring", Signature: "substring(t, start, count)", Result: "text", MinArgs: 2, MaxArgs: 3, Code: true, Query: true,
		Doc: "A part of the text: count characters from position start, counted from 1; without count, to the end. In a query also substring(t from start for count)."},
	{Name: "position", Signature: "position(t, searched)", Result: "int", MinArgs: 2, MaxArgs: 2, Code: true, Query: true,
		Doc: "The place of the first occurrence of searched in the text, counted from 1; 0 when it is not there."},
	{Name: "split", Signature: "split(t, separator)", Result: "text[]", MinArgs: 2, MaxArgs: 2, Code: true,
		Doc: "The pieces of the text between the separators, as an array. Empty pieces stay; an empty text gives an empty array."},
	{Name: "join", Signature: "join(texts, separator)", Result: "text", MinArgs: 2, MaxArgs: 2, Code: true,
		Doc: "One text made of the elements of an array, with the separator between them."},
	{Name: "list", Signature: "list(a, b, …)", Result: "an array of the type of a", MinArgs: 0, MaxArgs: -1, Code: true,
		Doc: "An array of the given values: list(\"pn\", \"wt\"). An empty one is let $names: text[];."},
	{Name: "repeated", Signature: "repeated(value, count)", Result: "an array of the type of value", MinArgs: 2, MaxArgs: 2, Code: true,
		Doc: "An array of count equal values: repeated(0.00, 12) is twelve zeros."},
	{Name: "abs", Signature: "abs(n)", Result: "the type of n", MinArgs: 1, MaxArgs: 1, Code: true, Query: true,
		Doc: "The number without its sign."},
	{Name: "round", Signature: "round(n, places)", Result: "decimal; int without places", MinArgs: 1, MaxArgs: 2, Code: true, Query: true,
		Doc: "The number rounded to the given count of decimal places, half away from zero; without places, to a whole number."},
	{Name: "div", Signature: "div(a, b)", Result: "int", MinArgs: 2, MaxArgs: 2, Code: true, Query: true,
		Doc: "Whole-number division of whole numbers; round(…) makes a whole number of a decimal. The operator / always gives a decimal."},
	{Name: "mod", Signature: "mod(a, b)", Result: "int", MinArgs: 2, MaxArgs: 2, Code: true, Query: true,
		Doc: "The remainder of whole-number division of whole numbers."},
	{Name: "today", Signature: "today()", Result: "date", MinArgs: 0, MaxArgs: 0, Code: true, Query: true,
		Doc: "The current day."},
	{Name: "date", Signature: "date(year, month, day)", Result: "date", MinArgs: 3, MaxArgs: 3, Code: true, Query: true,
		Doc: "The day made of three numbers."},
	{Name: "weekday", Signature: "weekday(d)", Result: "int", MinArgs: 1, MaxArgs: 1, Code: true, Query: true,
		Doc: "The day of the week: 1 is Monday, 7 is Sunday."},
	{Name: "year", Signature: "year(d)", Result: "int", MinArgs: 1, MaxArgs: 1, Code: true, Query: true,
		Doc: "The year of the date."},
	{Name: "month", Signature: "month(d)", Result: "int", MinArgs: 1, MaxArgs: 1, Code: true, Query: true,
		Doc: "The month of the date, 1 to 12."},
	{Name: "day", Signature: "day(d)", Result: "int", MinArgs: 1, MaxArgs: 1, Code: true, Query: true,
		Doc: "The day of the month, 1 to 31."},
	{Name: "addDays", Signature: "addDays(d, n)", Result: "the type of d", MinArgs: 2, MaxArgs: 2, Code: true, Query: true,
		Doc: "The date n days later; a negative n goes back."},
	{Name: "addMonths", Signature: "addMonths(d, n)", Result: "the type of d", MinArgs: 2, MaxArgs: 2, Code: true, Query: true,
		Doc: "The date n months later. When the target month has no such day, its last day: 31 January plus one month is the last day of February."},
	{Name: "addYears", Signature: "addYears(d, n)", Result: "the type of d", MinArgs: 2, MaxArgs: 2, Code: true, Query: true,
		Doc: "The date n years later. 29 February plus one year is 28 February."},
	{Name: "daysBetween", Signature: "daysBetween(a, b)", Result: "int", MinArgs: 2, MaxArgs: 2, Code: true, Query: true,
		Doc: "The number of calendar days from a to b; negative when b is earlier."},
	{Name: "passwordHash", Signature: "passwordHash(password)", Result: "text", MinArgs: 1, MaxArgs: 1, Code: true,
		Doc: "The form of a password that is safe to store in a column. Every call gives a different text."},
	{Name: "passwordVerify", Signature: "passwordVerify(password, stored)", Result: "bool", MinArgs: 2, MaxArgs: 2, Code: true,
		Doc: "Whether the password matches the text passwordHash made."},
	{Name: "sha256", Signature: "sha256(t)", Result: "text", MinArgs: 1, MaxArgs: 1, Code: true,
		Doc: "The SHA-256 digest of the text in UTF-8, as 64 lower-case hexadecimal digits. For checksums and old databases, not for passwords."},
	{Name: "md5", Signature: "md5(t)", Result: "text", MinArgs: 1, MaxArgs: 1, Code: true,
		Doc: "The MD5 digest of the text, as 32 hexadecimal digits. Only for reading old databases."},
	{Name: "current_date", Signature: "current_date", Result: "date", MinArgs: 0, MaxArgs: 0, Query: true,
		Doc: "The current day, in the notation of SQL; the same as today()."},
	{Name: "current_timestamp", Signature: "current_timestamp", Result: "datetime", MinArgs: 0, MaxArgs: 0, Query: true,
		Doc: "The current day and time."},
	{Name: "extract", Signature: "extract(part from d)", Result: "int", MinArgs: 2, MaxArgs: 2, Query: true,
		Doc: "A part of a date in the notation of SQL: extract(year from OrderDate)."},
	{Name: "cast", Signature: "cast(x as type)", Result: "the named type", MinArgs: 2, MaxArgs: 2, Query: true,
		Doc: "The value converted to the named type."},
	{Name: "count", Signature: "count(x)", Result: "int", MinArgs: 1, MaxArgs: 1, Query: true, Aggregate: true,
		Doc: "The number of rows: count(*), or the rows where x is not null."},
	{Name: "sum", Signature: "sum(x)", Result: "the type of x", MinArgs: 1, MaxArgs: 1, Query: true, Aggregate: true,
		Doc: "The sum of x over the rows."},
	{Name: "min", Signature: "min(x)", Result: "the type of x", MinArgs: 1, MaxArgs: 1, Query: true, Aggregate: true,
		Doc: "The smallest x of the rows."},
	{Name: "max", Signature: "max(x)", Result: "the type of x", MinArgs: 1, MaxArgs: 1, Query: true, Aggregate: true,
		Doc: "The largest x of the rows."},
	{Name: "avg", Signature: "avg(x)", Result: "decimal", MinArgs: 1, MaxArgs: 1, Query: true, Aggregate: true,
		Doc: "The average of x over the rows."},
}

var events = []Event{
	{Name: "on create", Files: inWindow, Insert: "on create {\n  |\n}",
		Doc: "Runs once when the window is made; the variables of the window are set and its record is loaded."},
	{Name: "on show", Files: inWindow, Insert: "on show {\n  |\n}",
		Doc: "Runs when the window appears on the screen, with its record already loaded."},
	{Name: "after new", Grid: true, Files: inWindow, Insert: "after new {\n  |\n}",
		Doc: "Runs when a new record has started: the place for initial values."},
	{Name: "before new", Grid: true, Files: inWindow, Insert: "before new {\n  |\n}",
		Doc: "Runs before a new record starts; fail stops it."},
	{Name: "before save", Grid: true, Files: inWindow, Insert: "before save {\n  |\n}",
		Doc: "Runs before the record is saved, with the form already valid; fail stops the save."},
	{Name: "after save", Grid: true, Files: inWindow, Insert: "after save {\n  |\n}",
		Doc: "Runs after the record was saved; close here closes the window."},
	{Name: "before delete", Grid: true, Files: inWindow, Insert: "before delete {\n  |\n}",
		Doc: "Runs before the record is deleted; fail stops it."},
	{Name: "after delete", Grid: true, Files: inWindow, Insert: "after delete {\n  |\n}",
		Doc: "Runs after the record was deleted."},
	{Name: "before cancel", Grid: true, Files: inWindow, Insert: "before cancel {\n  |\n}",
		Doc: "Runs before the changes are dropped; fail keeps them."},
	{Name: "after cancel", Grid: true, Files: inWindow, Insert: "after cancel {\n  |\n}",
		Doc: "Runs after the changes were dropped."},
	{Name: "before first", Files: inWindow, Insert: "before first {\n  |\n}",
		Doc: "Runs before the window goes to the first record; fail keeps it where it is."},
	{Name: "after first", Files: inWindow, Insert: "after first {\n  |\n}",
		Doc: "Runs after the window went to the first record and sees that record."},
	{Name: "before prior", Files: inWindow, Insert: "before prior {\n  |\n}",
		Doc: "Runs before the window goes to the record before; fail keeps it where it is."},
	{Name: "after prior", Files: inWindow, Insert: "after prior {\n  |\n}",
		Doc: "Runs after the window went to the record before and sees that record. It does not run at the first record."},
	{Name: "before next", Files: inWindow, Insert: "before next {\n  |\n}",
		Doc: "Runs before the window goes to the record after; fail keeps it where it is."},
	{Name: "after next", Files: inWindow, Insert: "after next {\n  |\n}",
		Doc: "Runs after the window went to the record after and sees that record. It does not run at the last record."},
	{Name: "before last", Files: inWindow, Insert: "before last {\n  |\n}",
		Doc: "Runs before the window goes to the last record; fail keeps it where it is."},
	{Name: "after last", Files: inWindow, Insert: "after last {\n  |\n}",
		Doc: "Runs after the window went to the last record and sees that record."},
}

var properties = []Property{
	{Name: "isSet", Owner: "a field, a column of a row, a variable, user", Result: "bool",
		Doc: "True when there is a value: not null and not an empty text. Inside sql( … ) it works on a column."},
	{Name: "isEmpty", Owner: "a field, a column of a row, a variable, user", Result: "bool",
		Doc: "True when there is no value: null or an empty text. Inside sql( … ) it works on a column."},
	{Name: "old", Owner: "a field or a column of the record", Result: "the type of the value",
		Doc: "The value as it was loaded, before the user changed it."},
	{Name: "changed", Owner: "a field or a column of the record", Result: "bool",
		Doc: "True when the value differs from the one that was loaded."},
	{Name: "value", Owner: "a control that holds a value", Result: "the type of the value",
		Doc: "The value of the control, written out; [Price].value is the same as [Price]."},
	{Name: "count", Owner: "a grid, an array", Result: "int",
		Doc: "The number of rows of the grid or of elements of the array."},
	{Name: "name", Owner: "a control caught by an event or a loop", Result: "text",
		Doc: "The name of the control from the form file."},
	{Name: "caption", Owner: "a control caught by an event or a loop", Result: "text",
		Doc: "The caption of the control."},
	{Name: "name", Owner: "a variable that holds a file", Result: "text",
		Doc: "The name of the file, with its extension."},
	{Name: "size", Owner: "a variable that holds a file", Result: "int",
		Doc: "The length of the content of the file in bytes."},
	{Name: "id", Owner: "user", Result: "int or text, as given to login",
		Doc: "The key of the person who is signed in; null when nobody is."},
	{Name: "name", Owner: "user", Result: "text",
		Doc: "The name of the person who is signed in, as given to login."},
}

// SQLMeta is the name of the library that is built in: library sqlmeta; (ADR 0001 points 192 to 198).
const SQLMeta = "sqlmeta"

// SQLMetaRows is the Result of a function of sqlmeta that gives rows.
const SQLMetaRows = "rows"

var sqlMeta = []Function{
	{Name: "tables", Signature: "tables()", Result: SQLMetaRows, Code: true,
		Doc: "The tables of the database, also those the schema of the program does not know. A row has Name."},
	{Name: "fields", Signature: "fields(table)", Result: SQLMetaRows, MinArgs: 1, MaxArgs: 1, Code: true,
		Doc: "The fields of a table. A row has Name, Type, Length, Scale, NativeType, Required, Key, Auto and RefTable. No rows for null."},
	{Name: "indexes", Signature: "indexes(table)", Result: SQLMetaRows, MinArgs: 1, MaxArgs: 1, Code: true,
		Doc: "The indexes of a table and its unique constraints. A row has Name, Fields (with commas) and Unique. No rows for null."},
	{Name: "rows", Signature: "rows(table)", Result: SQLMetaRows, MinArgs: 1, MaxArgs: 1, Code: true,
		Doc: "The rows of a table the program does not know. Only a grid with columns=\"program\" in the form file shows them; the code does not read them. No rows for null."},
	{Name: "tableExists", Signature: "tableExists(table)", Result: "bool", MinArgs: 1, MaxArgs: 1, Code: true,
		Doc: "Whether the database has the table. Letter case counts as in the database."},
	{Name: "fieldExists", Signature: "fieldExists(table, field)", Result: "bool", MinArgs: 2, MaxArgs: 2, Code: true,
		Doc: "Whether the table has the field; false also when there is no such table."},
}

// SQLMetaFunction finds a function of sqlmeta, whatever the case of the letters.
func SQLMetaFunction(name string) (Function, bool) {
	for _, f := range sqlMeta {
		if strings.EqualFold(f.Name, name) {
			return f, true
		}
	}
	return Function{}, false
}
