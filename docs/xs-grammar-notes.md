# XS Grammar and Syntax Notes

This document describes findings from researching Age of Empires II XS (External Subroutines) scripting language and implementing a parser/linter for it.

## Overview

XS is a custom language created by Ensemble Studios and used in AoM and AoEIII. It was added to AoE2DE in update 42848. It is used to control game events in Random Map Scripts (RMS) and Custom Scenarios, and to call game-modifying effects.

The language is strict and unforgiving. Syntax errors that might be accepted by other C-like languages will cause the XS parser to reject the entire script.

## Language Features

### Data Types

XS supports four primitive types:
- `int` — signed 32-bit integer
- `float` — floating-point number
- `bool` — boolean (true/false)
- `void` — no return value
- `string` — text (limited support)

Type names are case-sensitive and must be exact. Using an undefined type name causes a parse error.

### Variables and Constants

Variables are declared with a type and name:
```xs
int count = 5;
float ratio = 3.14;
bool flag = true;
string message = "Hello";
```

Constants are declared with the `const` keyword:
```xs
const int MAX_PLAYERS = 8;
```

Uninitialized variables may cause errors in some contexts. Global variables may be declared without initialization, but variables inside functions often require initialization.

### Functions

Functions must have an explicit return type:
```xs
int add(int a, int b) {
    return (a + b);
}

void printMessage(string msg) {
    xsChatData(msg, 0);
}
```

**Important:** Return values must be wrapped in parentheses:
```xs
return (value);     // correct
return value;       // ERROR
```

Functions must explicitly close with a brace `}`. Opening brace `{` can be on the same line or the next line.

### Control Structures

XS supports standard control structures:

**if/else:**
```xs
if (condition) {
    // code
} else {
    // code
}
```

**while loops:**
```xs
while (i < 10) {
    i = i + 1;
}
```

**for loops:**
```xs
for (int i = 0; i < 10; i = i + 1) {
    // code
}
```

### Operators

Arithmetic: `+`, `-`, `*`, `/`, `%`

Comparison: `==`, `!=`, `<`, `<=`, `>`, `>=`

Logical: `&&`, `||`, `!`

Assignment: `=` (no compound operators like `+=`)

Bitwise: `&`, `|`, `^`, `<<`, `>>`

### Arrays

XS uses a custom array API:
```xs
// Create an array
int myArray = xsArrayCreateInt(size, default_value, "name");

// Get element
int value = xsArrayGetInt(myArray, index);

// Set element
xsArraySetInt(myArray, index, value);
```

Arrays are handles (integers), not traditional arrays. They persist for the lifetime of the script.

### Comments

XS uses C-style comments:
```xs
// Single-line comment

/* Multi-line comment
   spanning multiple lines */
```

Comments are properly stripped during parsing, so commented-out code does not affect validation.

## Parser Strictness

The XS parser is stricter than typical programming languages in several ways:

1. **No compound operators:** Use `x = x + 1` instead of `x += 1`.
2. **Return parentheses required:** `return (value);` not `return value;`
3. **Semicolons required:** Almost all statements must end with `;`.
4. **Brace nesting must be exact:** Every `{` must have a matching `}`.
5. **Type safety:** No implicit type conversions; casts may not be supported in all contexts.
6. **Function declarations:** Cannot be nested; must be at module level.
7. **No multi-parameter constraints:** Functions can have multiple parameters, but some XS APIs may not accept functions as callbacks.

## Integer Literal Constraints

Integer literals in XS have a size limit: **9 digits maximum**. This means the range of a literal is approximately -999,999,999 to +999,999,999.

Values larger than this cannot be written as literals and must be computed or loaded from constants.

**Example of the constraint:**
```xs
int magic = 481851953;      // OK: 9 digits
int big = 1234567890;       // ERROR: 10 digits
```

## Common Pitfalls

1. **Function declarations without braces:** If a function is declared but the opening brace is on the next line and that line is empty, the parser may misinterpret the next non-empty line as a variable declaration, causing "var must be initialized" errors.

2. **Missing return parentheses:** `return 42;` will be rejected; must be `return (42);`

3. **Uninitialized variables in functions:** Some XS contexts require variables to be initialized at declaration.

4. **Function calls in conditions:** Some expressions may not parse correctly in certain contexts; wrap in parentheses if unsure.

5. **Array API complexity:** XS array functions are handles, not language primitives, and require manual management.

## XS Linting

The `cmd/xs-lint` tool provides validation of XS scripts using a proper lexer and parser:

```bash
./bin/xs-lint script.xs
```

**Architecture:**

The linter consists of three components:

1. **Lexer** (`lexer.go`): Tokenizes XS source code using Go's `text/scanner`. It handles:
   - Keywords (int, void, bool, etc.)
   - Identifiers and numbers
   - Operators (==, &&, <<, etc.)
   - Comments (single-line `//` and multi-line `/* */`)
   - Strings
   - Punctuation

2. **Parser** (`parser.go`): A recursive descent parser that validates:
   - Function declarations and bodies
   - Return statements require parentheses: `return (value);`
   - Block structure (matching braces)
   - Basic statement forms

3. **Main** (`main.go`): Entry point that lexes, parses, and reports errors.

**What it catches:**

- Invalid tokens or malformed input
- Unterminated strings or comments
- Unbalanced braces
- Return statements without parentheses
- Missing semicolons on certain statements

**Limitations:**

The parser is intentionally simplified to avoid complexity and infinite loops. It does not validate:
- Full expression structure
- Type checking
- Function parameter types
- Variable initialization

The game's XS parser is the ultimate authority for correctness.

## References

- UGC Guide: https://ugc.aoe2.rocks/general/xs/
- AoE2DE Game Install: `AgeOfEmpires2Data/resources/_common/xs/Constants.xs` lists all constants.
