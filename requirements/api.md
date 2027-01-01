# Repository and API

Status: accepted

| Id | Requirement |
|---|---|
| API-001 | Every accepted requirement has a test, and every `REQ:` reference points to an existing requirement. |
| API-002 | The root directory has at most `LICENSE`, `NOTICE`, `README.md`, `go.mod`; the skeleton of `docs/` and `requirements/` is in place. |
| API-003 | Every `go.mod` has `go 1.26`; CI tests on `["1.26", "stable"]`. |
| API-004 | An error has a stable code, a message in English, and a line and a column (in characters). |
| API-005 | Every error code is described in `docs/errors.md`, and every code from that file exists in the code. |
| API-006 | `syntax.Vocab()` gives tools the vocabulary of the language: every reserved word, action, type and built-in function has an entry in it with a description, the number of arguments of a function agrees with the parser, and the availability in code agrees with the check of a program. A template to insert marks the first place to fill in with `syntax.Cursor`, once, and every further one with `syntax.Next`. |
| API-007 | `form.Form.Events()` gives tools the events of the controls of one form: the name, the kinds of elements and the named controls that report them, a mark of a row event and a template to insert. The list comes from the vocabulary of the form library, not from a table of our own; the events of the window itself are not on it (they are in `syntax.Vocab()`). |
| API-008 | `docs.Grammar()` gives tools the chapters of the grammar in the order of the file: a title, a description, the rules as EBNF, their names, the rules of other chapters it uses and whether a diagram makes sense. `docs/grammar.md` is written from the same chapters (point 205). |
