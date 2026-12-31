package syntax

import "unicode"

// FileKind says what a source file is.
type FileKind int

// File kinds.
const (
	WindowFile FileKind = iota // starts with form [Name] …;
	SharedFile                 // holds functions only
	AppFile                    // names the database and the start window
)

// File is the syntax tree of one source file.
type File struct {
	Kind  FileKind
	Decls []Decl
}

// Name is a name with its place in the file: a form control, a window, a table, a variable or a function.
type Name struct {
	Text string
	Pos  Pos
	// Quoted is true for a name written in double quotes, as in $row."Count" or select "Order": it is always
	// a column or a table, never a word of the language.
	Quoted bool
}

// QuotedName reports whether the token is a name written in double quotes: a text that holds one plain
// identifier and nothing else.
func QuotedName(t Token) bool {
	if t.Kind != String || t.Text == "" {
		return false
	}
	for i, r := range t.Text {
		letter := r == '_' || unicode.IsLetter(r)
		if !letter && (i == 0 || !unicode.IsDigit(r)) {
			return false
		}
	}
	return true
}

// Decl is a top-level part of a file.
type Decl interface{ declNode() }

// Stmt is a command inside a block.
type Stmt interface{ stmtNode() }

// Expr is an expression.
type Expr interface{ exprNode() }

// Source is the data a window, a detail grid or a grid is bound to: a table, a query, a table parameter or a
// function that gives rows, such as sqlmeta.tables(). Exactly one field is set.
type Source struct {
	Table *Name
	SQL   *SQLExpr
	Var   *Name
	Call  *CallExpr
}

// Param is a parameter of a function.
type Param struct {
	Name    Name
	Type    Name // a simple type in lower case, or "@Table" for a row of a table
	Default Expr // nil when the parameter has no default value
}

// FormDecl is the first line of a window file: form [Name] for source as $record autosave;
type FormDecl struct {
	Pos    Pos
	Name   Name
	Source *Source // nil for a window without data
	Record *Name   // the name given to the current record, or nil
	// Autosave is true with the word autosave: first, prior, next and last save a changed record before they move.
	Autosave bool
}

// BindDecl binds a grid to its data: detail [Lines] for @OrderLines; or grid [Products] for sql( … );
type BindDecl struct {
	Pos    Pos
	Detail bool // true for detail, false for grid
	Name   Name
	Source Source
	By     *Name // detail … by Column
	Of     *Name // detail … of [Grid]
}

// FuncDecl is a function written by the author.
type FuncDecl struct {
	Pos    Pos
	Name   Name
	Params []Param
	Result *Name // the result type, or nil
	Body   *Block
}

// RulesDecl is a rules block, for the window or for every row of a grid.
type RulesDecl struct {
	Pos   Pos
	In    *Name // the grid of a row rule, or nil
	Row   *Name // the name given to the row, or nil
	Rules []*AssignStmt
}

// Target says which controls a handler listens to.
type Target struct {
	Name Name
	All  bool  // [Box].*: every control inside the container
	Kind *Name // [Box].button: controls of one kind inside the container
}

// HandlerDecl is an event handler (on) or an interception of a data action (before, after).
type HandlerDecl struct {
	Pos   Pos
	When  string  // "on", "before" or "after"
	Event Name    // the event or the action
	In    *Target // nil when the handler belongs to the window
	Arg   *Name   // the name given to the row or to the sender, or nil
	Body  *Block
}

// DatabaseDecl names the database of a program: database "file" schema "file"; for a program on SQLite, and
// database schema "file"; for a program whose connection file names a database server.
type DatabaseDecl struct {
	Pos    Pos
	Path   *StringLit // nil when the line names no database file
	Schema *StringLit
}

// LibraryDecl names a library the program needs: library barcode; in app.slogic. The program that runs the
// scripts brings its functions (package library).
type LibraryDecl struct {
	Pos  Pos
	Name Name
	// From says where the Go package of the library is: a path in a Go module, or a directory that starts with
	// "./" or "../". Nil when the program that runs the scripts is built by hand.
	From *StringLit
	// Version is the version of the Go module; nil for a directory.
	Version *StringLit
}

// BinaryDecl names the file that runs the program: binary "qms"; gives qms, and qms.exe on Windows.
type BinaryDecl struct {
	Pos  Pos
	Name *StringLit
}

// StartDecl names the window a program starts with.
type StartDecl struct {
	Pos    Pos
	Window Name
}

// LoginDecl names the window where a person signs in: login [LoginWindow]; in app.slogic. A program that has
// it shows every other window only to a person who is signed in.
type LoginDecl struct {
	Pos    Pos
	Window Name
}

// ProgramDecl names the program and, when it has one, its version: program "Invoices" version "1.0";
type ProgramDecl struct {
	Pos     Pos
	Name    *StringLit
	Version *StringLit // nil without a version
}

// RunModeDecl says how the program wants to be shown when whoever starts it does not say: runmode window;
type RunModeDecl struct {
	Pos  Pos
	Mode Name // browser, window or server; the check reports another word
}

// LanguageDecl says in which language the texts are that the program does not write itself: language pl;
type LanguageDecl struct {
	Pos  Pos
	Lang Name // en or pl; the check reports another word
}

func (*LanguageDecl) declNode() {}
func (*RunModeDecl) declNode()  {}
func (*FormDecl) declNode()     {}
func (*BindDecl) declNode()     {}
func (*FuncDecl) declNode()     {}
func (*RulesDecl) declNode()    {}
func (*HandlerDecl) declNode()  {}
func (*DatabaseDecl) declNode() {}
func (*StartDecl) declNode()    {}
func (*LibraryDecl) declNode()  {}
func (*BinaryDecl) declNode()   {}
func (*LoginDecl) declNode()    {}
func (*ProgramDecl) declNode()  {}
func (*LetStmt) declNode()      {}

// Block is a list of commands in braces.
type Block struct {
	Pos   Pos
	Stmts []Stmt
}

// LetStmt introduces a variable. At the top level of a window file it is a variable of the window.
type LetStmt struct {
	Pos   Pos
	Name  Name
	Type  *Name // the declared type, or nil
	Value Expr
}

// AssignStmt gives a value to a variable, a field or a property.
type AssignStmt struct {
	Pos    Pos
	Target Expr
	Value  Expr
}

// IfStmt is a condition. Else is nil, a *Block or another *IfStmt.
type IfStmt struct {
	Pos  Pos
	Cond Expr
	Then *Block
	Else Stmt
}

// ForStmt is a loop over rows or over the controls of a container: for $e in [Box].edit, for $e in [Box].*
// (the latter is a MemberExpr with the name "*").
type ForStmt struct {
	Pos  Pos
	Var  Name
	In   Expr
	Body *Block
}

// CountStmt is a counting loop: for $i = 1 to 10 step 2 { … } (ADR 0001 point 184). Step is nil when it is not written.
type CountStmt struct {
	Pos            Pos
	Var            Name
	From, To, Step Expr
	Body           *Block
}

// BreakStmt leaves the nearest loop: break;
type BreakStmt struct{ Pos Pos }

// ContinueStmt goes to the next turn of the nearest loop: continue;
type ContinueStmt struct{ Pos Pos }

// AddStmt adds an element at the end of an array: add "x" to $names;
type AddStmt struct {
	Pos    Pos
	Value  Expr
	Target Expr
}

// WhileStmt is a loop with a condition.
type WhileStmt struct {
	Pos  Pos
	Cond Expr
	Body *Block
}

// ReturnStmt ends a function. Value is nil in a function without a result.
type ReturnStmt struct {
	Pos   Pos
	Value Expr
}

// LogStmt writes a line to the debugging log: log "price = {$row.Price}";
type LogStmt struct {
	Pos     Pos
	Message Expr
}

// FailStmt stops the run with a message, optionally shown at a field.
type FailStmt struct {
	Pos     Pos
	Field   Expr // nil when the message belongs to the window
	Message Expr
}

// CloseStmt closes the window, optionally with a result.
type CloseStmt struct {
	Pos   Pos
	Value Expr
}

// LoginStmt signs a person in: login $user.Id as $user.Name; Key tells people apart, Name is shown to them.
type LoginStmt struct {
	Pos  Pos
	Key  Expr
	Name Expr
}

// LogoutStmt signs the person out and ends the block: logout;
type LogoutStmt struct {
	Pos Pos
}

// ActionStmt runs a data action of the current window: save; delete; new; …
type ActionStmt struct {
	Pos    Pos
	Action string
}

// FillStmt copies values by name: fill $row from sql( … ); fill matching [Address] from @Customers($id);
type FillStmt struct {
	Pos      Pos
	Matching bool
	Target   Expr
	Source   Expr
}

// ExprStmt is a call, open, new or a data-changing sql( … ) used as a command.
type ExprStmt struct {
	Pos Pos
	X   Expr
}

func (*Block) stmtNode()        {}
func (*LetStmt) stmtNode()      {}
func (*AssignStmt) stmtNode()   {}
func (*IfStmt) stmtNode()       {}
func (*ForStmt) stmtNode()      {}
func (*CountStmt) stmtNode()    {}
func (*BreakStmt) stmtNode()    {}
func (*ContinueStmt) stmtNode() {}
func (*AddStmt) stmtNode()      {}
func (*WhileStmt) stmtNode()    {}
func (*ReturnStmt) stmtNode()   {}
func (*FailStmt) stmtNode()     {}
func (*LogStmt) stmtNode()      {}
func (*MessageStmt) stmtNode()  {}
func (*CloseStmt) stmtNode()    {}
func (*LoginStmt) stmtNode()    {}
func (*LogoutStmt) stmtNode()   {}
func (*ActionStmt) stmtNode()   {}
func (*FillStmt) stmtNode()     {}
func (*ExprStmt) stmtNode()     {}

// NumberLit is a number as written. Decimal is true when it has a fraction part.
type NumberLit struct {
	Pos     Pos
	Text    string
	Decimal bool
}

// StringPart is a piece of a text: literal characters or an inserted expression.
type StringPart struct {
	Text string
	Expr Expr // nil for literal characters
}

// StringLit is a text in double quotes, with its insertions.
type StringLit struct {
	Pos   Pos
	Parts []StringPart
}

// BoolLit is true or false.
type BoolLit struct {
	Pos   Pos
	Value bool
}

// NullLit is the empty value.
type NullLit struct{ Pos Pos }

// VarRef is a variable: $total.
type VarRef struct{ Name Name }

// FormRef is a name from the form file: [Price].
type FormRef struct{ Name Name }

// TableRef is a table, or a row of it by key: @Products, @Products($id).
type TableRef struct {
	Name Name
	Key  []Expr // nil when the table itself is meant
}

// CallExpr is a function call: gross($net), Pricing.gross($net).
type CallExpr struct {
	File    *Name // the shared file, or nil for a function of this file or a built-in one
	Name    Name
	Args    []Expr
	Builtin bool // the built-in function even when the file has its own of that name: the empty array of let $a: int[];
}

// SQLRef is a value from the script used inside a query.
type SQLRef struct {
	Name Name
	Form bool // true for [Name], false for $name
}

// SQLExpr is a query: sql( … ).
type SQLExpr struct {
	Pos    Pos
	Verb   string // select, insert, update or delete; empty after an error
	Text   string // the source text between the parentheses
	Tokens []Token
	Refs   []SQLRef
	Query  Query // the parsed query; nil after an error
}

// OpenExpr opens a window on an existing record (Args holds its key) or without one. As and Body are set
// together: the block gives values to the fields of the opened window before it is shown.
type OpenExpr struct {
	Pos      Pos
	Window   Name
	Args     []Expr
	Readonly bool
	As       *Name
	Body     *Block
}

// NewExpr opens a window on a new record. As and Body are set together: the block sets the first values.
type NewExpr struct {
	Pos    Pos
	Window Name
	As     *Name
	Body   *Block
}

// AskExpr asks the user a question and gives true when they agree:
// ask warning "…" title "…" answers yesnocancel yes "…" no "…" cancel "…" skip.
type AskExpr struct {
	Pos     Pos
	Kind    Name // info, warning, error or question; Text is empty when the script names none
	Text    *StringLit
	Title   *StringLit // the title of the window; nil for the default one
	Answers Name       // yesno, okcancel or yesnocancel; Text is empty when the script names no set
	Yes, No *StringLit // own texts of the two answers; nil when the script gives none
	Cancel  *StringLit // own text of the third answer; it makes the question one with three answers
	Skip    bool       // the question offers not to be asked again
}

// Three reports whether the question has three answers, so that its value may be empty.
func (x *AskExpr) Three() bool { return x.Cancel != nil || x.Answers.Text == "yesnocancel" }

// MessageStmt tells the user something in a modal window with one button:
// message warning "…" title "…" ok "…" skip.
type MessageStmt struct {
	Pos   Pos
	Kind  Name // info, warning, error or question; Text is empty when the script names none
	Text  *StringLit
	Title *StringLit // the title of the window; nil for the default one
	OK    *StringLit // own text of the button; nil for the default one
	Skip  bool       // the message offers not to be shown again
}

// MessageKinds lists the kinds of a message and of a question.
var MessageKinds = []string{"info", "warning", "error", "question"}

// UserExpr reads the person who is signed in: user.id, user.name, user.isEmpty, user.isSet. Field is the
// word after the dot, in lower case.
type UserExpr struct {
	Pos   Pos
	Field Name
}

// CondExpr is a conditional expression: if c { x } else { y }.
type CondExpr struct {
	Pos  Pos
	Cond Expr
	Then Expr
	Else Expr
}

// UnaryExpr is -x or not x.
type UnaryExpr struct {
	Pos Pos
	Op  string
	X   Expr
}

// BinaryExpr is x op y.
type BinaryExpr struct {
	Pos Pos
	Op  string
	X   Expr
	Y   Expr
}

// MemberExpr is x.name. Origin is "@" or "[" when the name is written with the mark of its source, as in
// $row.@count and $row.[count]; otherwise it is empty.
type MemberExpr struct {
	X      Expr
	Name   Name
	Origin string
}

// IndexExpr is x[i].
type IndexExpr struct {
	X     Expr
	Index Expr
}

// ParenExpr is an expression in parentheses.
type ParenExpr struct {
	Pos Pos
	X   Expr
}

func (*NumberLit) exprNode()  {}
func (*StringLit) exprNode()  {}
func (*BoolLit) exprNode()    {}
func (*NullLit) exprNode()    {}
func (*VarRef) exprNode()     {}
func (*FormRef) exprNode()    {}
func (*TableRef) exprNode()   {}
func (*CallExpr) exprNode()   {}
func (*SQLExpr) exprNode()    {}
func (*OpenExpr) exprNode()   {}
func (*AskExpr) exprNode()    {}
func (*UserExpr) exprNode()   {}
func (*NewExpr) exprNode()    {}
func (*CondExpr) exprNode()   {}
func (*UnaryExpr) exprNode()  {}
func (*BinaryExpr) exprNode() {}
func (*MemberExpr) exprNode() {}
func (*IndexExpr) exprNode()  {}
func (*ParenExpr) exprNode()  {}
