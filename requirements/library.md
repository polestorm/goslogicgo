# Libraries in Go

Decisions: ADR 0001 point 176.

Status: accepted

| Id | Requirement |
|---|---|
| LIB-001 | A library is a name, a version and Go functions; the slogic types follow from the signature of the function. A name a script cannot write, a missing version, a repetition and a type outside slogic are rejected when the set is put together, before anything runs. |
| LIB-002 | A call passes the values of the machine as Go values and back; a pointer takes and gives back an empty value; a panic of the function comes back as an error. |
| LIB-003 | `library name;` stands only in `app.slogic`, also as the first line; `library` is not a reserved word, and a library in Pascal is still not a slogic file. |
| LIB-004 | A program sees only the libraries it has named. Naming a library the tool does not have, naming one twice and a program file with the same name are the error `program.library`; a call of a function of a library that was not named says which line to add. |
| LIB-005 | A call of a library function and values of the type `file` are subject to the type check: the number and the types of the arguments, `null` where a value is needed, a file in a text, in a `<` comparison, in a query and in a preview with `from`. |
| LIB-006 | A file is a value of the machine: it stands in a variable and in a field, has `name`, `size`, `isSet`, `isEmpty`, and two files are equal when they have the same name and content. |
| LIB-007 | A library function that fails stops the event and undoes its changes: refused data (`Refusal`) and a missing value that is needed as a message for the user, any other error and a panic as `run.library` with the place in the script. Calls count towards the step limit, and the result towards the limits of a text, a number and a file. |
| LIB-008 | The package of a program with libraries has a file `libraries.txt` with their names and versions; `slrun` with another version or without a library does not run the package and lists the differences. A directory without that file is not compared. |
| LIB-009 | An application builds its own `slrun` with a list of libraries; it has all the commands of the ordinary one, and `check` and `build`. |
| LIB-010 | A script reads a file from a `<file>` field and puts it into a `<viewer>`; a message of the library for the user goes in the language of the program when the library has a translation of it. |
| LIB-011 | The `library` line gives in `from` the path of a Go package with the version of the module, or a directory from `./` or `../` without a version, and `binary` the name of the runner file without `.exe`; anything else is the error `program.library-source` or `program.binary`. |
| LIB-012 | A runner file describes its libraries (`describe`), and from the description comes a set for checking programs whose functions cannot be called. |
| LIB-013 | `slogic compile`, `check` and `build` compile by themselves the file with the libraries of the program for this machine and for the systems named. The checksums of the modules stay in the `go.sum` of the program, and a module with the same version and other content is rejected. A missing Go compiler and missing slogic sources have their own messages. |
| LIB-014 | `slrun embed` runs a program under an editor: the first line of the output gives the address or the reason why the program did not start, the next ones carry problems and the debugging log as JSON, a change of files is visible on entering the page, and the process ends with the end of the input. The editor carries out database changes having only the description of the libraries. |
| LIB-015 | The libraries that belong to slogic (`libraries/`, the list in `check.IncludedLibraries`) are attached with the line `library name;` without `from`; `slogic check`, `compile` and `build` take them from the slogic sources and leave no `go.sum` for them next to the program. |
