# The grammar of slogic

<!-- Written by a test from docs/grammar.ebnf. Do not edit: change that file and run
     go test ./syntax -run TestGrammarPage -grammar.update -->

This page gives the whole notation of a `.slogic` file: which characters make a word, which words make a statement and which statements make
a file. The source is [`grammar.ebnf`](grammar.ebnf), and the tests compare it with the parsers. What the notation
means is in the [specification](spec.md): the grammar does not say that types agree or that a field exists.

How to read a rule: `"let"` is written as it stands, `Expression` is another rule, `A | B` is one of the two, `[ A ]` may be left out, `{ A }` may
stand any number of times or not at all, `A - B` is an A that is not a B, and `? … ?` is described in words. How to read a diagram: go along
the line from the dot to the ring; rounded boxes are written as they stand, rectangles are other rules.

- [Files](#files): `File`, `WindowFile`, `SharedFile`, `ProgramFile`
- [The program file](#the-program-file): `ProgramLine`, `Program`, `Language`, `Database`, `Library`, `Binary`, `RunMode`, `LoginWindow`, `Start`
- [The window file](#the-window-file): `FormLine`, `WindowPart`, `Binding`, `Source`, `Rules`, `Handler`, `Target`, `Action`
- [Functions, variables and types](#functions-variables-and-types): `Function`, `Parameters`, `Parameter`, `Let`, `Type`, `ArrayType`, `SimpleType`
- [Statements](#statements): `Block`, `Statement`, `Assignment`, `Command`, `Add`, `Fill`, `Return`, `Fail`, `Close`, `Log`, `Login`, `Logout`, `DataAction`
- [Conditions and loops](#conditions-and-loops): `If`, `Loop`, `While`, `ForEach`, `Count`, `LoopJump`
- [Messages and questions](#messages-and-questions): `Message`, `MessageKind`, `MessageOptions`, `Ask`, `AskOptions`
- [Expressions](#expressions): `Expression`, `Conjunction`, `Negation`, `Comparison`, `Fallback`, `Sum`, `Product`, `Unary`
- [Values](#values): `Postfix`, `Place`, `Member`, `Index`, `Plain`, `Operand`, `TableRow`, `Call`, `LibraryCall`, `Arguments`, `User`, `Choice`, `Open`, `New`, `OpenWithBlock`, `NewWithBlock`, `FormName`
- [Queries](#queries): `SQL`, `Query`, `Insert`, `Update`, `Delete`, `Where`
- [Select](#select): `Select`, `SelectItem`, `From`, `SQLTable`, `Join`, `GroupBy`, `Having`, `OrderBy`, `OrderItem`, `Limit`
- [Expressions in a query](#expressions-in-a-query): `SQLExpression`, `SQLConjunction`, `SQLNegation`, `Predicate`, `Comparing`, `IsNull`, `Like`, `Between`, `In`, `SQLConcat`, `SQLSum`, `SQLProduct`, `SQLUnary`, `SQLList`
- [Values in a query](#values-in-a-query): `SQLValue`, `ScriptValue`, `Column`, `ColumnStart`, `ColumnName`, `SQLName`, `Case`, `When`, `Exists`, `Cast`, `CastType`, `Extract`
- [Functions in a query](#functions-in-a-query): `SQLCall`, `Now`, `Aggregate`, `OneValue`, `Round`, `TwoValues`, `ThreeValues`, `Coalesce`, `Substring`
- [The schema file](#the-schema-file): `SchemaFile`, `Engine`, `Table`, `TableIndex`, `TablePart`, `TableConstraint`, `ColumnList`, `SchemaName`
- [Columns of a table](#columns-of-a-table): `SchemaColumn`, `SchemaColumnName`, `ColumnType`, `PlainType`, `ColumnProperty`, `DefaultValue`, `Reference`, `NativeType`
- [Checks of a table](#checks-of-a-table): `Check`, `Condition`, `ConditionPart`, `ConditionTerm`, `CheckTest`, `CheckComparing`, `CheckIn`, `CheckBetween`, `CheckValue`
- [Tokens](#tokens): `Name`, `Word`, `Variable`, `TableName`, `QuotedName`, `Number`, `Integer`, `Decimal`, `Text`, `Insertion`, `Escape`, `QueryText`, `Comment`, `SchemaComment`
- [Characters](#characters): `Letter`, `Digit`, `OtherDigit`, `TextCharacter`, `QueryCharacter`
- [Reserved words](#reserved-words): `Keyword`, `SQLReserved`

## Files

A `.slogic` file is one of three kinds, and its first line decides which. A window file starts with its `form` line; a file of shared functions holds functions only; the program file is `app.slogic`.

```ebnf
File = WindowFile | SharedFile | ProgramFile ;
WindowFile = FormLine { WindowPart } ;
SharedFile = Function { Function } ;
ProgramFile = ProgramLine { ProgramLine } ;
```

Described elsewhere: [FormLine](#the-window-file), [WindowPart](#the-window-file), [Function](#functions-variables-and-types), [ProgramLine](#the-program-file).

![Syntax diagrams: Files](grammar/01-files.svg)

## The program file

The lines stand in any order, and each at most once; only `library` may stand several times, once for each library.

```ebnf
ProgramLine = Program | Language | Database | Library | Binary | RunMode | LoginWindow | Start ;
Program = "program" Text [ "version" Text ] ";" ;
Language = "language" Word ";" ;
Database = "database" [ Text ] "schema" Text ";" ;
Library = "library" Name [ "from" Text ] [ "version" Text ] ";" ;
Binary = "binary" Text ";" ;
RunMode = "runmode" Word ";" ;
LoginWindow = "login" FormName ";" ;
Start = "start" FormName ";" ;
```

Described elsewhere: [Text](#tokens), [Word](#tokens), [Name](#tokens), [FormName](#values).

![Syntax diagrams: The program file](grammar/02-the-program-file.svg)

## The window file

The parts after the `form` line may stand in any order. A rules block holds assignments only.

```ebnf
FormLine = "form" FormName [ "for" Source [ "as" Variable ] [ "autosave" ] ] ";" ;
WindowPart = Binding | Let | Function | Rules | Handler ;
Binding = ( "detail" | "grid" ) FormName "for" Source [ "by" Name ] [ "of" FormName ] ";" ;
Source = TableName | Variable | SQL | LibraryCall ;
Rules = "rules" [ "in" FormName "as" Variable ] "{" { Assignment } "}" ;
Handler = ( "on" Word | ( "before" | "after" ) Action ) [ "in" Target ] [ "as" Variable ] Block ;
Target = FormName [ "." ( "*" | Word ) ] ;
Action = "save" | "delete" | "new" | "cancel" | "first" | "prior" | "next" | "last" ;
```

Described elsewhere: [FormName](#values), [Variable](#tokens), [Let](#functions-variables-and-types), [Function](#functions-variables-and-types), [Name](#tokens), [TableName](#tokens), [SQL](#queries), [LibraryCall](#values), [Assignment](#statements), [Word](#tokens), [Block](#statements).

![Syntax diagrams: The window file](grammar/03-the-window-file.svg)

## Functions, variables and types

Only an array may be declared without a value: it begins empty.

```ebnf
Function = "function" Name Parameters [ ":" Type ] Block ;
Parameters = "(" [ Parameter { "," Parameter } [ "," ] ] ")" ;
Parameter = Variable ":" Type [ "=" Expression ] ;
Let = "let" Variable ( [ ":" Type ] "=" Expression | ":" ArrayType ) ";" ;
Type = SimpleType | ArrayType | TableName ;
ArrayType = SimpleType "[" "]" ;
SimpleType = "text" | "int" | "decimal" | "bool" | "date" | "datetime" | "file" ;
```

Described elsewhere: [Name](#tokens), [Block](#statements), [Variable](#tokens), [Expression](#expressions), [TableName](#tokens).

![Syntax diagrams: Functions, variables and types](grammar/04-functions-variables-and-types.svg)

## Statements

After a block of `open` or `new` the semicolon may be left out. An assignment needs a place that can hold a value: a variable, a field, an element or a property. The grammar allows more, and the parser reports the rest as `syntax.bad-target`.

```ebnf
Block = "{" { Statement } "}" ;
Statement = Let | Assignment | Command | If | Loop | LoopJump | Add | Fill | Return | Fail | Close | Message | Log | Login | Logout | DataAction ;
Assignment = Place "=" Expression ";" ;
Command = ( Call | LibraryCall | SQL | Open | New ) ";" | ( OpenWithBlock | NewWithBlock ) [ ";" ] ;
Add = "add" Expression "to" Expression ";" ;
Fill = "fill" [ "matching" ] Expression "from" Expression ";" ;
Return = "return" [ Expression ] ";" ;
Fail = "fail" Expression [ "," Expression ] ";" ;
Close = "close" [ Expression ] ";" ;
Log = "log" Expression ";" ;
Login = "login" Expression "as" Expression ";" ;
Logout = "logout" ";" ;
DataAction = Action ";" ;
```

Described elsewhere: [Let](#functions-variables-and-types), [If](#conditions-and-loops), [Loop](#conditions-and-loops), [LoopJump](#conditions-and-loops), [Message](#messages-and-questions), [Place](#values), [Expression](#expressions), [Call](#values), [LibraryCall](#values), [SQL](#queries), [Open](#values), [New](#values), [OpenWithBlock](#values), [NewWithBlock](#values), [Action](#the-window-file).

![Syntax diagrams: Statements](grammar/05-statements.svg)

## Conditions and loops

`break` and `continue` stand only in a loop; a block of `open` or `new` inside a loop does not belong to it.

```ebnf
If = "if" Expression Block [ "else" ( If | Block ) ] ;
Loop = While | ForEach | Count ;
While = "while" Expression Block ;
ForEach = "for" Variable "in" ( Expression | FormName "." "*" ) Block ;
Count = "for" Variable "=" Expression "to" Expression [ "step" Expression ] Block ;
LoopJump = ( "break" | "continue" ) ";" ;
```

Described elsewhere: [Expression](#expressions), [Block](#statements), [Variable](#tokens), [FormName](#values).

![Syntax diagrams: Conditions and loops](grammar/06-conditions-and-loops.svg)

## Messages and questions

The options stand in any order, each at most once. The answers `yesno` and `okcancel` have two buttons, so `cancel` with a text goes only with `yesnocancel` or without `answers`.

```ebnf
Message = "message" [ MessageKind ] Text MessageOptions ";" ;
MessageKind = "info" | "warning" | "error" | "question" ;
MessageOptions = { "title" Text | "ok" Text | "skip" } ;
Ask = "ask" [ MessageKind ] Text AskOptions ;
AskOptions = { "title" Text | "answers" ( "yesno" | "okcancel" | "yesnocancel" ) | ( "yes" | "no" | "cancel" ) Text | "skip" } ;
```

Described elsewhere: [Text](#tokens).

![Syntax diagrams: Messages and questions](grammar/07-messages-and-questions.svg)

## Expressions

The rules go from the weakest operator to the strongest.

```ebnf
Expression = Conjunction { "or" Conjunction } ;
Conjunction = Negation { "and" Negation } ;
Negation = "not" Negation | Comparison ;
Comparison = Fallback { ( "==" | "!=" | "<" | "<=" | ">" | ">=" ) Fallback } ;
Fallback = Sum { "??" Sum } ;
Sum = Product { ( "+" | "-" ) Product } ;
Product = Unary { ( "*" | "/" ) Unary } ;
Unary = "-" Unary | Postfix ;
```

Described elsewhere: [Postfix](#values).

![Syntax diagrams: Expressions](grammar/08-expressions.svg)

## Values

`[` after a number, a text, `true`, `false`, `null` or a block of `open` and `new` does not start an index. `as` after `open` or `new` always belongs to the window and needs its block.

```ebnf
Postfix = Place | Plain | Choice { Member | Index } ;
Place = Operand { Member | Index } | Plain Member { Member | Index } ;
Member = "." ( Word | QuotedName | TableName | FormName ) ;
Index = "[" Expression "]" ;
Plain = Number | Text | "true" | "false" | "null" | OpenWithBlock | NewWithBlock ;
Operand = Variable | FormName | TableRow | Call | LibraryCall | User | SQL | Open | New | Ask | "(" Expression ")" ;
TableRow = TableName [ Arguments ] ;
Call = Name Arguments ;
LibraryCall = Name "." Name Arguments ;
Arguments = "(" [ Expression { "," Expression } [ "," ] ] ")" ;
User = "user" "." ( "id" | "name" | "isEmpty" | "isSet" ) ;
Choice = "if" Expression "{" Expression "}" "else" ( Choice | "{" Expression "}" ) ;
Open = "open" FormName [ Arguments ] [ "readonly" ] ;
New = "new" FormName ;
OpenWithBlock = Open "as" Variable Block ;
NewWithBlock = New "as" Variable Block ;
FormName = "[" Word "]" ;
```

Described elsewhere: [Word](#tokens), [QuotedName](#tokens), [TableName](#tokens), [Expression](#expressions), [Number](#tokens), [Text](#tokens), [Variable](#tokens), [SQL](#queries), [Ask](#messages-and-questions), [Name](#tokens), [Block](#statements).

![Syntax diagrams: Values](grammar/09-values.svg)

## Queries

`update` and `delete` need `where`; to change every row write `where true`. `insert` needs its list of columns.

```ebnf
SQL = "sql" "(" Query ")" ;
Query = Select | Insert | Update | Delete ;
Insert = "insert" "into" SQLName "(" SQLName { "," SQLName } ")" "values" "(" SQLList ")" ;
Update = "update" SQLName "set" SQLName "=" SQLExpression { "," SQLName "=" SQLExpression } Where ;
Delete = "delete" "from" SQLName Where ;
Where = "where" SQLExpression ;
```

Described elsewhere: [Select](#select), [SQLName](#values-in-a-query), [SQLList](#expressions-in-a-query), [SQLExpression](#expressions-in-a-query).

![Syntax diagrams: Queries](grammar/10-queries.svg)

## Select

```ebnf
Select = "select" [ "distinct" ] SelectItem { "," SelectItem } [ From ] [ Where ] [ GroupBy ] [ Having ] [ OrderBy ] [ Limit ] ;
SelectItem = "*" | SQLName "." "*" | SQLExpression [ [ "as" ] SQLName ] ;
From = "from" SQLTable { Join } ;
SQLTable = SQLName [ [ "as" ] SQLName ] ;
Join = [ "inner" | "left" [ "outer" ] ] "join" SQLTable "on" SQLExpression ;
GroupBy = "group" "by" SQLList ;
Having = "having" SQLExpression ;
OrderBy = "order" "by" OrderItem { "," OrderItem } ;
OrderItem = SQLExpression [ "asc" | "desc" ] ;
Limit = "limit" SQLExpression ;
```

Described elsewhere: [Where](#queries), [SQLName](#values-in-a-query), [SQLExpression](#expressions-in-a-query), [SQLList](#expressions-in-a-query).

![Syntax diagrams: Select](grammar/11-select.svg)

## Expressions in a query

From the weakest operator to the strongest. A query compares with one `=`.

```ebnf
SQLExpression = SQLConjunction { "or" SQLConjunction } ;
SQLConjunction = SQLNegation { "and" SQLNegation } ;
SQLNegation = "not" SQLNegation | Predicate ;
Predicate = SQLConcat [ Comparing | IsNull | [ "not" ] ( Like | Between | In ) ] ;
Comparing = ( "=" | "<>" | "!=" | "<" | "<=" | ">" | ">=" ) SQLConcat ;
IsNull = "is" [ "not" ] "null" ;
Like = "like" SQLConcat ;
Between = "between" SQLConcat "and" SQLConcat ;
In = "in" "(" ( Select | SQLList ) ")" ;
SQLConcat = SQLSum { "||" SQLSum } ;
SQLSum = SQLProduct { ( "+" | "-" ) SQLProduct } ;
SQLProduct = SQLUnary { ( "*" | "/" ) SQLUnary } ;
SQLUnary = "-" SQLUnary | SQLValue ;
SQLList = SQLExpression { "," SQLExpression } ;
```

Described elsewhere: [Select](#select), [SQLValue](#values-in-a-query).

![Syntax diagrams: Expressions in a query](grammar/12-expressions-in-a-query.svg)

## Values in a query

`$variable` and `[Field]` come from the script and become parameters of the query.

```ebnf
SQLValue = Number | QueryText | "null" | "true" | "false" | ScriptValue | Column | Case | Exists | Cast | Extract | SQLCall | "(" ( Select | SQLExpression ) ")" ;
ScriptValue = ( Variable | FormName ) { "." ( Word | QuotedName ) } ;
Column = ColumnStart [ "." ColumnName ] [ "." ( "isEmpty" | "isSet" ) ] ;
ColumnStart = QuotedName | Word - ( SQLReserved | "current_date" | "current_timestamp" ) ;
ColumnName = QuotedName | Word - ( SQLReserved | "isEmpty" | "isSet" ) ;
SQLName = QuotedName | Word - SQLReserved ;
Case = "case" When { When } [ "else" SQLExpression ] "end" ;
When = "when" SQLExpression "then" SQLExpression ;
Exists = "exists" "(" Select ")" ;
Cast = "cast" "(" SQLExpression "as" CastType [ "(" Integer { "," Integer } ")" ] ")" ;
CastType = "text" | "int" | "decimal" | "bool" | "date" | "datetime" ;
Extract = "extract" "(" ( "year" | "month" | "day" ) "from" SQLExpression ")" ;
```

Described elsewhere: [Number](#tokens), [QueryText](#tokens), [SQLCall](#functions-in-a-query), [Select](#select), [SQLExpression](#expressions-in-a-query), [Variable](#tokens), [FormName](#values), [Word](#tokens), [QuotedName](#tokens), [SQLReserved](#reserved-words), [Integer](#tokens).

![Syntax diagrams: Values in a query](grammar/13-values-in-a-query.svg)

## Functions in a query

```ebnf
SQLCall = Now | Aggregate | OneValue | Round | TwoValues | ThreeValues | Coalesce | Substring ;
Now = "today" "(" ")" | "current_date" | "current_timestamp" ;
Aggregate = "count" "(" "*" ")" | ( "count" | "sum" | "min" | "max" | "avg" ) "(" [ "distinct" ] SQLExpression ")" ;
OneValue = ( "upper" | "lower" | "trim" | "length" | "abs" | "year" | "month" | "day" | "weekday" ) "(" SQLExpression ")" ;
Round = "round" "(" SQLExpression [ "," SQLExpression ] ")" ;
TwoValues = ( "nullif" | "position" | "div" | "mod" | "addDays" | "addMonths" | "addYears" | "daysBetween" ) "(" SQLExpression "," SQLExpression ")" ;
ThreeValues = ( "replace" | "date" ) "(" SQLExpression "," SQLExpression "," SQLExpression ")" ;
Coalesce = "coalesce" "(" SQLExpression "," SQLList ")" ;
Substring = "substring" "(" SQLExpression ( "from" SQLExpression [ "for" SQLExpression ] | "," SQLExpression [ "," SQLExpression ] ) ")" ;
```

Described elsewhere: [SQLExpression](#expressions-in-a-query), [SQLList](#expressions-in-a-query).

![Syntax diagrams: Functions in a query](grammar/14-functions-in-a-query.svg)

## The schema file

`schema.sql` describes the database and has a reader of its own. An index stands after its table.

```ebnf
SchemaFile = Engine { Table | TableIndex } ;
Engine = "schema" "for" ( "sqlite" | "mysql" | "postgresql" ) ";" ;
Table = "create" "table" SchemaName "(" TablePart { "," TablePart } ")" ";" ;
TableIndex = "create" [ "unique" ] "index" SchemaName "on" SchemaName ColumnList ";" ;
TablePart = SchemaColumn | [ "constraint" SchemaName ] TableConstraint ;
TableConstraint = ( "primary" "key" | "unique" ) ColumnList | "foreign" "key" "(" SchemaName ")" Reference | Check ;
ColumnList = "(" SchemaName { "," SchemaName } ")" ;
SchemaName = QuotedName | Word ;
```

Described elsewhere: [SchemaColumn](#columns-of-a-table), [Reference](#columns-of-a-table), [Check](#checks-of-a-table), [QuotedName](#tokens), [Word](#tokens).

![Syntax diagrams: The schema file](grammar/15-the-schema-file.svg)

## Columns of a table

The properties of a column stand in any order. The name after `constraint` counts only before `check`. `native` gives the type the engine itself uses.

```ebnf
SchemaColumn = SchemaColumnName ColumnType { ColumnProperty } ;
SchemaColumnName = QuotedName | Word - ( "check" | "constraint" | "foreign" | "index" | "key" | "primary" ) ;
ColumnType = PlainType | "varchar" [ "(" Integer ")" ] | ( "decimal" | "numeric" ) "(" Integer [ "," Integer ] ")" ;
PlainType = "text" | "int" | "integer" | "bool" | "boolean" | "date" | "datetime" | "timestamp" ;
ColumnProperty = "primary" "key" | "auto" | [ "not" ] "null" | "unique" | "default" DefaultValue | Reference | "native" NativeType | "constraint" SchemaName | Check ;
DefaultValue = [ "-" ] Number | QueryText | "true" | "false" | "null" | "current_date" | "current_timestamp" ;
Reference = "references" SchemaName [ "(" SchemaName ")" ] [ "on" "delete" ( "cascade" | "restrict" | "set" "null" ) ] ;
NativeType = Word [ "(" Integer { "," Integer } ")" ] ;
```

Described elsewhere: [QuotedName](#tokens), [Word](#tokens), [Integer](#tokens), [SchemaName](#the-schema-file), [Check](#checks-of-a-table), [Number](#tokens), [QueryText](#tokens).

![Syntax diagrams: Columns of a table](grammar/16-columns-of-a-table.svg)

## Checks of a table

A check compares columns and values, without functions and arithmetic.

```ebnf
Check = "check" "(" Condition ")" ;
Condition = ConditionPart { "or" ConditionPart } ;
ConditionPart = ConditionTerm { "and" ConditionTerm } ;
ConditionTerm = "not" ConditionTerm | "(" Condition ")" | CheckTest ;
CheckTest = CheckValue ( CheckComparing | IsNull | [ "not" ] ( CheckIn | CheckBetween ) ) ;
CheckComparing = ( "=" | "==" | "<>" | "!=" | "<" | "<=" | ">" | ">=" ) CheckValue ;
CheckIn = "in" "(" CheckValue { "," CheckValue } ")" ;
CheckBetween = "between" CheckValue "and" CheckValue ;
CheckValue = [ "-" ] Number | QueryText | QuotedName | Word - ( "null" | "not" ) ;
```

Described elsewhere: [IsNull](#expressions-in-a-query), [Number](#tokens), [QueryText](#tokens), [QuotedName](#tokens), [Word](#tokens).

![Syntax diagrams: Checks of a table](grammar/17-checks-of-a-table.svg)

## Tokens

From here on the rules describe characters, not words: there are no spaces between the parts of a token. Between tokens spaces, line breaks and comments may stand anywhere; in the schema file a comment may also begin with `--`. Words of the language and names are the same in upper and lower case.

```ebnf
Name = Word - Keyword ;
Word = Letter { Letter | Digit | OtherDigit } ;
Variable = "$" Word ;
TableName = "@" Word ;
QuotedName = '"' Word '"' ;
Number = Integer | Decimal ;
Integer = Digit { Digit } ;
Decimal = Digit { Digit } "." Digit { Digit } ;
Text = '"' { TextCharacter | Escape | Insertion } '"' ;
Insertion = "{" Expression "}" ;
Escape = "\" ? any character except a line break ? ;
QueryText = "'" { QueryCharacter | "''" } "'" ;
Comment = "//" { ? any character except a line break ? } | "/" "*" ? any characters before the closing mark ? "*" "/" ;
SchemaComment = Comment | "--" { ? any character except a line break ? } ;
```

Described elsewhere: [Keyword](#reserved-words), [Letter](#characters), [Digit](#characters), [OtherDigit](#characters), [TextCharacter](#characters), [Expression](#expressions), [QueryCharacter](#characters).

![Syntax diagrams: Tokens](grammar/18-tokens.svg)

## Characters

```ebnf
Letter = "_" | ? any Unicode letter ? ;
Digit = "0" | "1" | "2" | "3" | "4" | "5" | "6" | "7" | "8" | "9" ;
OtherDigit = ? any other Unicode decimal digit ? ;
TextCharacter = ? any character except " \ { and a line break ? ;
QueryCharacter = ? any character except ' and a line break ? ;
```

![Syntax diagrams: Characters](grammar/19-characters.svg)

## Reserved words

`Keyword` holds the words that cannot name a function. `SQLReserved` holds the words that cannot name a table, a column or an alias in a query unless they stand in double quotes; some of them are there only because SQL uses them for things slogic does not support.

```ebnf
Keyword = "after" | "and" | "as" | "ask" | "before" | "cancel" | "close" | "delete" | "detail" | "else" | "fail" | "false" | "fill" | "first" | "for" | "form" | "function" | "grid" | "if" | "in" | "last" | "let" | "log" | "login" | "logout" | "new" | "next" | "not" | "null" | "on" | "open" | "or" | "prior" | "return" | "rules" | "save" | "sql" | "true" | "while" ;
SQLReserved = "all" | "alter" | "and" | "any" | "as" | "asc" | "between" | "by" | "case" | "create" | "cross" | "delete" | "desc" | "distinct" | "drop" | "else" | "end" | "escape" | "except" | "exists" | "false" | "from" | "full" | "group" | "having" | "in" | "inner" | "insert" | "intersect" | "into" | "is" | "join" | "left" | "like" | "limit" | "natural" | "not" | "null" | "nulls" | "offset" | "on" | "or" | "order" | "outer" | "over" | "returning" | "right" | "select" | "set" | "some" | "then" | "true" | "truncate" | "union" | "update" | "using" | "values" | "when" | "where" | "window" | "with" ;
```
