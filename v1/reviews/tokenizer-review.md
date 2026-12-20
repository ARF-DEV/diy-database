# Tokenizer Review

Scope: `tokenizer/tokenizer.go`, `tokenizer/token_process.go`, `tokenizer/helper.go`, and `tokenizer/tokenizer_test.go` as of commit `c4d7ac3`.

## Summary

The overall structure is a good base: token types are explicit, keywords are case-insensitive, character-class helpers are documented against the SQLite tokenizer requirements, and the scanner covers the SQL subset in the tests.

The main problems are around the input/EOF contract, error handling, and comment/whitespace scanning. None require a rewrite; mostly small, targeted fixes plus new tests.

## Bugs

### 1. EOF is faked as `SEMI`

`tokenizer/tokenizer.go:70-75` returns a synthetic `SEMI` token when the input is exhausted:

```go
if !t.canContinue() && scannedToken.Type == "" {
    scannedToken = Token{Type: SEMI, Literal: TokenLiteral(";")}
}
```

Problems:
- End-of-input cannot be distinguished from a real `;`.
- `Next()` (`tokenizer.go:88-90`) stops as soon as `lastToken.Type == SEMI`, so input after the first statement is never scanned.
- A missing trailing semicolon is silently accepted as if the user wrote one. That is a parser/grammar policy decision, not a tokenizer decision.

Suggested fix:
- Add an explicit `EOF` token type and return it when no more input remains.
- Remove the synthetic `SEMI`.
- Let `;` be a normal grammar symbol.
- Decide the iterator API (`Scan() (Token, error)` looped until `EOF`, or a `Next()` that only stops at `EOF`) and make multi-statement input possible.

### 2. Tokenizer panics on errors

`tokenizer/tokenizer.go:38-40` and `tokenizer.go:60-62` panic when a scan helper returns an error:

```go
scannedToken, err = t.processTokenWithAlphabetStart()
if err != nil {
    panic(err)
}
```

Also `Scan()` returns only `Token`, so callers have no way to handle invalid input. Parser work will need errors for unterminated strings/comments and invalid characters.

Suggested fix:
- Return errors from `Scan()` (e.g. `(Token, error)`).
- Keep sentinel errors for tests/callers (`ErrInvalidToken`, `ErrUnterminatedString`, `ErrUnterminatedComment`, etc.); include position context in the wrapped error if useful.

### 3. Whitespace and comments are skipped only once per `Scan`

`token_process.go:11-60` `ignoreWhitespaceCharacters()` handles one whitespace run OR one comment, then returns. `Scan()` calls it only once at the start.

Consequences:
- `SELECT  -- comment\n *` fails: after skipping the spaces, the function returns without checking for `--`; the next step sees `-` as a special character and errors.
- Multiple comments or comment-then-whitespace-then-comment are not handled in one `Scan`.
- Whitespace after a skipped comment is only tolerated because the main loop skips unknown characters one by one (`tokenizer.go:66-67`).

Suggested fix:
- Replace it with a loop (`skipIgnored`) that keeps consuming whitespace and both comment forms until it reaches a real token or EOF.
- A line comment should consume through (or up to) the newline; either is fine as long as the loop then continues to skip whitespace.
- Return an error for an unterminated `/* ...` comment instead of silently reaching EOF.

### 4. Block comments leave `*/` unconsumed

`token_process.go:46-58`:

```go
for t.canContinue() {
    r := t.GetRune()
    if r == '*' && (t.canPeek() && t.peekRune() == '/') {
        break
    }
    t.NextChar()
}
return
```

It breaks when it sees `*` followed by `/`, but does not advance past either character. The next `Scan()` starts at `/`, which is treated as a special character and returns `ErrInvalidToken` (and currently panics via bug 2).

Suggested fix:
- On finding the closing delimiter, advance twice (past `*` and `/`) before returning to the skip loop.
- If the loop ends without finding `*/`, return `ErrUnterminatedComment`.

### 5. Unterminated string literal panics / reads out of bounds

`token_process.go:130-140`:

```go
for t.GetRune() != '\'' {
    builder.WriteRune(t.GetRune())
    t.NextChar()
}
```

There is no `t.canContinue()` check before `GetRune()`, so an input like `SELECT 'abc` indexes past the end of `target` and panics.

Suggested fix:
- Loop while `t.canContinue() && t.GetRune() != '\''`.
- If input ends before the closing quote, return `ErrUnterminatedString`.
- Decide whether the token literal should include the surrounding quotes (current tests expect `'hallo'` including quotes) or be the unquoted value; document the choice.
- Escaped quotes (`''` inside a string) are not handled; okay to defer, but note it.

### 6. Unknown characters are silently skipped

`tokenizer.go:66-67`:

```go
// skipp, there is still some syntax that isn't implemented yet
t.NextChar()
```

Any unrecognized character is skipped instead of producing an error. That means invalid SQL such as `SELECT @ FROM users` can tokenize successfully.

Suggested fix:
- Return `ErrInvalidToken` (wrapped with character and position) for unexpected characters instead of advancing past them.
- If some characters intentionally need skipping later, make that explicit (e.g. only whitespace/comments).

### 7. Other minor issues

- `tokenizer/helper.go:72-74`: `isSemicolon` is unused; remove it unless it is planned for upcoming work.
- `tokenizer/helper.go:58-65`: `isHexadecimal` is only covered by tests and not used by the scanner yet. Fine to keep if future numeric literals need it, otherwise remove.
- `tokenizer.go:13-17`: `NewTokenizer` trims the whole input with `strings.TrimSpace`. If you later report character positions in errors, trimming shifts offsets relative to the original input. Whitespace skipping already handles leading/trailing whitespace, so trimming is unnecessary.
- `tokenizer.go:13-17`: `NewTokenizer` returns the unexported `tokenizer` value by value; returning a pointer is more conventional and avoids copying the struct.

## Test issues

- `tokenizer_test.go:29-64`: the "multiple whitespace" test uses the same input (`"Hello world"`) as the single-space test. Use actual multiple whitespace (spaces/tabs/newlines).
- `tokenizer_test.go:92-116`: the test name says "didn't return semicolon" but expects a `SEMI`; it also codifies the synthetic-EOF-semicolon behavior. Update once EOF is explicit.
- `tokenizer_test.go:169` and `tokenizer_test.go:223`: `INSERT INTO description, age VALUES ...` is not valid SQL (missing table name and column parentheses). If the tokenizer tests are meant to reflect future valid queries, use e.g. `INSERT INTO users (description, age) VALUES ('hallo', 1);`.
- Missing coverage:
  - Empty/whitespace-only input returns `EOF`.
  - Explicit `;` followed by `EOF`.
  - Multiple statements separated by `;`.
  - Leading whitespace before a comment.
  - Multiple comments in a row.
  - Block comment followed immediately by a token.
  - Line comment ending at newline.
  - Unterminated string literal -> `ErrUnterminatedString`.
  - Unterminated block comment -> `ErrUnterminatedComment`.
  - Unknown character (e.g. `@`, lone `/`, lone `-`) -> `ErrInvalidToken`.
  - String literal containing spaces.

## Suggested fix order

1. Define the token stream contract: explicit `EOF`, no synthetic `SEMI`, `Scan() (Token, error)` (or equivalent error channel).
2. Rewrite skipping as a loop over whitespace + line comments + block comments; fix `*/` advancement and unterminated-comment error.
3. Fix string bounds check and return unterminated-string error.
4. Return error on unknown characters; remove panics.
5. Update/extend tests (including fixing the duplicate whitespace case and the INSERT input).
6. Minor cleanup (`isSemicolon`, optional `TrimSpace`, constructor pointer return).
