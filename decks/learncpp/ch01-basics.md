# learncpp.com -- Chapter 1: C++ Basics
# Source: https://www.learncpp.com/ (lessons 1.1 - 1.11 and 1.x)

Q: What are the two kinds of comments in C++?
A:
```cpp
// single-line: runs to the end of the line

/* multi-line:
   runs until the closing marker */
```

Q: How are number, character, and text literals written?
A: Numbers are unquoted (`5`), single characters use single quotes (`'H'`), and text uses double quotes (`"Hello"`).

Q: What is allocation, and what is instantiation?
A: Allocation is reserving storage for an object at runtime. Instantiation is creating the object (allocation) and then initializing it.

Q: What is the difference between initialization and assignment?
A: Initialization gives a variable its first value when it is created. Assignment (`=`) gives it a value at some later point. A variable can be initialized only once, but assigned any number of times.

Q: Name each initialization form:
```cpp
int a;
int b = 5;
int c ( 6 );
int d { 7 };
int e = { 8 };
int f {};
```
A:
- `a`: default-initialization
- `b`: copy-initialization
- `c`: direct-initialization (parenthesis-initialization)
- `d`: direct-list-initialization (brace or uniform initialization)
- `e`: copy-list-initialization (rarely used)
- `f`: value-initialization

Q: What is the status of copy-initialization (`int b = 5;`) and direct-initialization (`int c ( 6 );`) in modern C++?
A: Copy-initialization fell out of favor because it was less efficient for complex types, but C++17 fixed most of those issues, so it is making a comeback because it reads nicely. It's common in older code and code ported from C. Direct-initialization is more efficient but has been replaced by direct-list-initialization.

Q: What are four reasons to prefer direct-list-initialization (`int x { 5 };`)?
A:
1. It disallows narrowing conversions (`int x { 4.5 };` is a compile error)
2. Empty braces give value-initialization (zero) instead of default-initialization (garbage)
3. It works in most cases
4. It can initialize with a list of values

Q: Which initialization form should you prefer when you have a specific initial value?
A: Direct-list-initialization (braces):
```cpp
int x { 5 };
```

Q: What is the difference between default-initialization and value-initialization, and which should you prefer?
A: Default-initialization (`int x;`) usually leaves an indeterminate (garbage) value. Value-initialization (`int x {};`) usually zero-initializes. Prefer value-initialization.

Q: What does each line do?
```cpp
int w1 { 4.5 };
int w2 = 4.5;
int w3 ( 4.5 );
```
A: `w1` is a compile error, because brace initialization rejects narrowing conversions. `w2` and `w3` compile and silently drop the fraction, giving `4`.

Q: How do you silence a warning about an intentionally unused variable?
A: Mark it with the C++17 attribute `[[maybe_unused]]`, and use it sparingly:
```cpp
[[maybe_unused]] int unused { 5 };
```

Q: What do `std::cout` with `<<` and `std::cin` with `>>` do?
A: `std::cout << value` inserts the value into the console output (the insertion operator). `std::cin >> variable` extracts a value from keyboard input into the variable (the extraction operator). `cout` and `cin` always go on the left, and the arrows point the way the data moves.

Q: What is the difference between `std::endl` and `'\n'`, and which should you prefer?
A: Both output a newline, but `std::endl` also flushes the output buffer every time, which is slower. Prefer `'\n'` for console output.

Q: Why might some `std::cout` output never appear if a program crashes?
A: `std::cout` is buffered. Output waits in a buffer until it is flushed, so anything not yet flushed is lost if the program crashes.

Q: How does `std::cin >> x` treat whitespace?
A: `std::cin` is buffered, and `>>` takes values from the front of the input buffer:
- Leading whitespace (spaces, tabs, newlines) is discarded
- If the buffer is empty, `>>` waits for the user to enter more data
- It extracts as many characters as it can for the variable's type, stopping at whitespace or a character that can't be part of the value

Q: What happens if the user types `5 6` at the first prompt?
```cpp
std::cout << "Number one: ";
int x {};
std::cin >> x;

std::cout << "Number two: ";
int y {};
std::cin >> y;
```
A: `x` gets `5`, and `"6\n"` stays in the input buffer. The second `std::cin >> y` doesn't wait for the user: it takes the `6` straight from the buffer.

Q: Given this code, what is printed for each input below?
```cpp
int x {};
std::cin >> x;
std::cout << "You entered " << x << '\n';
```
- `3.7`
- `123abc`
- `   +5` (three leading spaces)
A:
- `3.7`: 3 (extraction stops at the `.`, so the fraction is dropped, not rounded)
- `123abc`: 123 (stops at the first non-digit)
- `   +5`: 5 (leading whitespace is discarded)

Q: Read three integers in one statement and print "You entered 4, 5, and 6."
A:
```cpp
int x {}, y {}, z {};
std::cin >> x >> y >> z;
std::cout << "You entered " << x << ", " << y << ", and " << z << ".\n";
```
(Use `".\n"` with double quotes, because it is more than one character.)

Q: What is an uninitialized variable, and why is using one dangerous?
A: A variable that hasn't been given a known value through initialization or assignment. Reading its value is undefined behavior.

Q: What is the difference between implementation-defined and unspecified behavior?
A: Both are left to the compiler. Implementation-defined behavior must be documented (e.g. `sizeof(int)` may be 4 or 2). Unspecified behavior doesn't have to be documented. Avoid both when possible.

Q: What are the rules for a valid C++ identifier?
A:
- It can't be a keyword
- It may contain only letters, digits, and underscores (no spaces or symbols)
- It must start with a letter or underscore, not a digit
- It is case-sensitive (`value` and `Value` are different names)

Q: What is an operator's arity? Give an example of each kind.
A: The number of operands it takes:
- Unary (1): `-x` (negation)
- Binary (2): `x + y`, `std::cout << x`
- Ternary (3): the conditional operator `?:`
- Nullary (0): `throw`
