# Doc comments

> **Status:** Implemented (S1).

This page gives the standard for the Go doc comments of agent-team. The rules apply to each exported identifier of the core module, also in `internal/` packages. agent-team is a command, so nearly all of its packages are internal. The test `TestDocComments` in `internal/tools` checks a part of the standard. `make test` runs it.

## Content

The doc comment of each exported identifier states these items:

- **What it does.** Use the present tense and plain technical English. The [simple-English rules](../../.claude/rules/docs.md#writing-style) apply to Go comments too. Write short sentences. Do not use "should", "may" or "could".
- **Parameters and units.** Name each parameter that needs a word, and give its unit, for example bytes or seconds.
- **Results and errors.** Tell what the identifier returns. Name the errors, with the sentinel and the typed error that work with `errors.Is` and `errors.As`. An example is "returns a `[*DuplicateNameError]` that matches `[ErrDuplicateName]`".
- **Zero values and nil.** Tell what a zero value, a nil option, a nil parameter or a nil result means, where it applies.
- **Concurrency.** For an exported type, state the contract with one of three phrases: "safe for concurrent use", "not safe for concurrent use", or, for a plain value, "safe for concurrent reads".
- **Doc links.** Link related API with `[Name]`, `[pkg.Name]` or `[Type.Method]`.

A comment never promises a panic. The API does not panic. A bad input gives an error, or an error later at the first call that can return one.

Doc comments describe the current behavior only. They do not name slices, plans or the roadmap, and they do not use time words such as "not yet". The test `TestNoSliceReferencesInGoComments` checks this rule.

## The mechanical check

`TestDocComments` reads the exported API of each package of the core module with `go/doc` and `go/doc/comment`. It skips `main` packages and the tools module. It fails in these cases:

| Rule | The check fails when |
|---|---|
| `link` | A doc link `[X]` does not resolve to an identifier of the package, of an imported package, or to a predeclared identifier. A link into a package of the module must name an exported identifier of that package. A method, an interface method or an exported struct field is `Type.Name`, for example `[lock.File.Write]` or `[Summary.Total]`. |
| `concurrency` | An exported type that has methods, or an interface with methods, has none of the three concurrency phrases. |
| `errors` | An exported function or method that returns `error` does not mention errors: the word "error" or "Err", or "returns the error of". |

## Exceptions

To turn off one rule for one identifier, put a marker in its doc comment:

```go
// Example does a thing.
//
//doccheck:ignore errors The error is always nil, and the interface needs it.
func Example() error
```

The marker needs a rule name from the table above and a reason. A marker with an unknown rule or with no reason is a failure. Use an exception only when the rule cannot apply to the identifier.

## Limits of the check

The rules are heuristics. A human review covers what they miss:

- Only a token with the shape of a doc link counts as a link: `[Name]`, `[Name.Name]`, `[pkg.Name]` or `[pkg.Name.Name]`, at a word boundary. As a result, `s[i]` and `Map[K]` in prose pass. A lowercase link such as `[error]` is not checked unless the parser resolves it.
- A link into a package outside the module resolves if the package is imported. The check does not read the API of that package.
- The `errors` rule looks for words. A comment that says "error" in another sense passes.
- The `concurrency` rule looks for a phrase. It does not check that the contract is true.
- Units, nil behavior and plain English have no check.
