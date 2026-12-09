---
paths:
  - "**/*.go"
---

# API consistency rules

These rules apply to each exported identifier. The goal is an API that is
consistent and predictable: one concept has one name, one behavior, and one
error shape in every package.

Each rule says what must be true and how to check it. If code must break a
rule, write an ADR first and get the approval of the owner.

## 1. Errors

- Where a caller branches on an error, the error works with `errors.Is` or
  `errors.As`: a sentinel `ErrX`, a typed error `XError`, or both.
- A user-facing error message uses the exact text that the design gives. It
  names the file, the library or the member that it is about.
- A field that names a variant is called `Kind` and holds exported typed
  constants.
- Check: a table test calls `errors.Is` and `errors.As` on each error that a
  caller branches on, and checks the message.

## 2. Nil and zero values

- No exported function or method panics. This includes a nil `ctx`, a nil
  argument, a zero struct and a nil pointer receiver. The result is
  a typed error, or no action when the method returns no error.
- The doc comment of each exported struct states what its zero value does.
- Check: a generated test calls each exported entry point with nil and zero
  values.

## 3. Enums and string tokens

- The zero value of an enum is its default, or it is invalid (start at
  `iota + 1`). Each enum is validated where it enters the API.
- Each integer enum has `String()`, which returns a lowercase kebab-case
  token. Records store that token.
- Each string token (kinds, codes, statuses) is lowercase kebab-case, unless
  the design or an external format gives another spelling.
- Check: a test walks each enum and each token constant.

## 4. Names and signatures

- One field name has one type and one meaning in each package. For example,
  `Name` is always the name of a persona, team or library member, and `Path`
  is always a path in the same form.
- An alias never reuses the name of a different type of another package.
- `ctx` is the first parameter. Required inputs are positional. A variadic is
  only for a list of peers.
- A constant or a mask that the docs give an effect is read by the code.
- Check: the reviewer compares new names with the names of the same concept
  in other packages.

## 5. Aliasing

- A constructor clones each slice and each map that it keeps.
- A method returns a deep copy, or its doc comment says that the data is
  shared and must not be changed.
- Check: a test changes each input and each returned value after the call,
  and makes sure that the result does not change.

## 6. Concurrency

- The doc comment of each exported type states one contract: "safe for
  concurrent use", "not safe for concurrent use", or, for a plain value,
  "safe for concurrent reads". `TestDocComments` accepts these phrases.
- Check: the reviewer finds each exported type without one of these phrases.

## 7. Docs and code

- A Go doc comment states each special input (nil, zero, negative,
  repeated).
- A docs page and the code agree. If they differ, change the design first, or
  write an ADR.
