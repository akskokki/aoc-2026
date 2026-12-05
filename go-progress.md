# Go progress

What I know about Go so far, grouped by topic.

- **Covered:** explained, and I've used it or seen it in code.
- **Mentioned:** came up in passing, but wasn't really explained.

Anything not listed here I haven't covered yet.

## Syntax and declarations

**Covered**

- `:=` versus `=`, block scoping and shadowing, unused variables and `_`
- Declaring several variables in one statement: `a, b := x, y`
- Package-level `var` and `const`, why maps can't be `const`, named types with `iota` constants and the implicit repetition in `const` blocks
- `++` and `--` as statements
- `%` with negative numbers (sign follows the left operand), operator precedence and why gofmt drops spaces around tighter-binding operators
- `&&` and `||` short-circuiting, for example to guard an index operation
- Automatic semicolon insertion, and splitting a long expression by ending each line on an operator
- Go source being UTF-8, so non-ASCII characters can go straight into string literals

**Mentioned**

- Bit operators (`|=`, `<<`, `>>`, `&`), and signed versus unsigned division with a power of two

## Types and data structures

**Covered**

- Arrays, structs and composite literals, `type` creating distinct named types
- Arrays sized by a constant expression (`[len(s)]int`, `[...]int{...}`), compile-time checks on constant indexes, comparing arrays with `==`
- Values versus references: what copies on assignment and what shares, pointers with `*` and `&`, automatic dereferencing for fields and indexing
- Maps: literals, the comma-ok lookup, a missing key reading as the zero value, writing to a nil map panicking, and that the compiler knows nothing about a map's contents
- Slices: nil slices, `append` and why its result must be assigned back, `range` over slices
- Indexing a slice outside `0` to `len - 1` panicking at runtime with index out of range
- `make` for slices (length versus capacity, elements starting at the zero value, why a `make`d slice can be indexed straight away while a nil one can't) and for maps (ready to write to, optional size hint)
- Slices of slices (`[][]int`, `[][]bool`) built with one `make` per row, for sizes only known at runtime
- Unused struct fields not being a compile error, unlike unused variables

**Mentioned**

- `new(T)`, which returns a pointer to a zero value
- Channels, and `make(chan T)` creating one
- Methods on named types (for example `type Bits []uint64` with `Set` and `Has` methods), and the compiler inlining small methods
- `bool` taking a whole byte, packing bits into `uint64` words, and the standard library having no bitset type (`math/big.Int` has `Bit` and `SetBit`; `github.com/bits-and-blooms/bitset` is the common third-party one)

## Strings and runes

**Covered**

- `range` over a string, which yields byte positions and runes, and rune literals like `'#'`
- Raw string literals in backticks, which can span lines and keep their text exactly
- `+=` on a string building a new string each time

## Functions

**Covered**

- Multiple return values, named results, and errors as values with `nil`, `panic` and the `if err := ...; err != nil` form
- Passing one call's multiple return values straight into another call, `f(g())`, when the types line up one for one
- Calling a function without assigning its results
- Functions as values (for example, in a table of structs)

## Control flow

**Covered**

- `for` in its three forms (three-part, condition only, `range`), `range` over an integer, `continue`
- `break` exiting only the innermost loop
- `defer`

**Mentioned**

- Labeled `break` for leaving an outer loop

## Packages and standard library

**Covered**

- Packages as folders, exported names by capitalization, imports
- `os.Open`, `os.ReadFile`, `bufio.Scanner` including `Split(bufio.ScanRunes)`, `strconv.Atoi`, `math.MaxInt` and `math.MinInt`
- `io.Reader` as an interface that files and `strings.NewReader` both satisfy
- `strings.Index`, `bytes.Count` and its SIMD fast path

## Tooling and testing

**Covered**

- `go run`, the build cache, `gofmt`
- `go test ./dayNN`, `-run`, and `-v` to see output from passing tests
- `_test.go` files, test function names needing `Test` plus an uppercase letter
- Table-driven tests with `t.Run` and `t.Errorf`, subtest names having spaces turned into `_`, `testing.TB`
- Benchmarks: `b.Loop()` and how the iteration count scales, sub-benchmarks with `b.Run`, `b.SetBytes`, `-benchmem`
