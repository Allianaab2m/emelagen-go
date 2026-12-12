# emelagen-go

A Go library for programs that write [Emela](https://emela.dev) source, such as
[sqlc-gen-emela](https://github.com/Allianaab2m/sqlc-gen-emela) and
[protoc-gen-emela](https://github.com/Allianaab2m/protoc-gen-emela). It has the parts that the
language decides, so that every generator follows the specification in the same way.

```go
import "github.com/Allianaab2m/emelagen-go" // package emelagen

emelagen.Ident(emelagen.Snake("dueAt"))  // due_at
emelagen.Ident("type")                    // type_
emelagen.Pascal("todo_items")             // TodoItems
emelagen.Module("menu_v1")                // MenuV1
emelagen.String(`a "#{b}"`)               // "a \"\#{b}\""
emelagen.Multiline(sql, "    ")           // """ ... """
emelagen.Doc(comment, "  ")               //   ## ...
emelagen.Header("sqlc-gen-emela", "sqlc v1.31.1")
```

| Function | Follows |
|---|---|
| `Ident`, `IsReserved` | Reserved words and words reserved for the future (`[kw.reserved]`, `[kw.future]`) of the latest specification, which may reserve a word before a release does |
| `Snake`, `Pascal` | Lower names and type names (`[grammar.lex]`); a name that would start with a digit gets `c_` (`C`) |
| `Module` | Module names from file names (`[module.name]`) |
| `String`, `Multiline` | String literals and their escapes (`[lex.literal]`) |
| `Doc`, `Header` | Doc comments, and the mark of a generated file |

It does not lay code out. A generator that wants `emela fmt --check` to pass lays out its own
code, and checks its output with `emela fmt --check` in its tests.

## Developing

`go test ./...` runs the tests. With `EMELA_SPEC` set to the `spec` directory of a checkout of
emela-lang/emela, it also compares the reserved words with chapter 3 of the specification, as CI
does with its main branch.

## Releasing

Push a tag `vX.Y.Z` on main. The release workflow runs the tests, publishes a GitHub release and
asks the Go module proxy for the version. A version the proxy has fetched cannot be changed, so a
mistake is fixed by a new version.
