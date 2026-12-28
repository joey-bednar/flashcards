# learncpp.com -- Chapter 1: C++ Basics
# Source: https://www.learncpp.com/ (lessons 1.1 - 1.11 and 1.x)

Q: What is a statement in C++?
A: An instruction that tells the program to perform an action. It is the smallest independent unit of computation, and most statements end in a semicolon.

Q: What is a function?
A: A named collection of statements that execute sequentially, from top to bottom.

Q: Which function must every C++ program have, and what happens if it is missing?
A: `main` (all lowercase). Execution starts at its first statement. Without it, the program fails to link.

Q: What does `return 0;` at the end of `main` mean?
A: It tells the operating system that the program ran successfully.

Q: What is a syntax error?
A: Code that breaks the grammar rules of C++. The compiler stops and reports it.

Q: The compiler reports a syntax error on a line that looks correct. Where should you look?
A: The line before it. Errors like a missing semicolon are often reported on the line after the mistake.

Q: What is the C++ Standard Library?
A: A library (precompiled code packaged for reuse) that ships with C++ and adds extra functionality, such as `<iostream>`.

Q: What are the two kinds of comments in C++?
A:
```cpp
// single-line: runs to the end of the line

/* multi-line:
   runs until the closing marker */
```

Q: Can multi-line `/* */` comments be nested?
A: No. The comment ends at the first `*/`, so a nested comment ends the outer one early and leaves the rest as code. Wrapping `//` comments inside a `/* */` block is fine.

Q: What should comments describe at the function level, inside a function, and at the statement level?
A:
- Function/library level: **what** the code does
- Inside the function: **how** it does it
- Statement level: **why** the code is doing something (not a restatement of what the code does)

Q: In C++, what is an object, and what is a variable?
A: An object is a region of storage (usually memory) that can hold a value. A variable is an object that has a name.

Q: What is an identifier?
A: The name used to refer to something, such as a variable or function.

Q: What does a variable's data type determine, and when must it be known?
A: What kind of value the object holds (integer, character, text, ...). The type must be known at compile time and can't change without recompiling.

Q: What is an integer?
A: A number that can be written without a fractional component, e.g. `-3`, `0`, `42`.

Q: How are number, character, and text literals written?
A: Numbers are unquoted (`5`), single characters use single quotes (`'H'`), and text uses double quotes (`"Hello"`).

Q: What is allocation, and what is instantiation?
A: Allocation is reserving storage for an object at runtime. Instantiation is creating the object (allocation) and then initializing it.

Q: Which of these definitions compile?
```cpp
int a, b;
int a, int b;
int a, double b;
```
A: Only `int a, b;`. Repeating the type (`int a, int b;`) is an error, and one statement can't define variables of different types. Best practice: define each variable on its own line.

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

Q: Does brace initialization's narrowing check also apply to later assignment, e.g. `w1 = 4.5;`?
A: No. The check applies only to list-initialization. The assignment compiles and stores `4`.

Q: When should you use `int x { 0 };` and when `int x {};`?
A: Use an explicit value (`{ 0 }`) when that value is actually used. Use empty braces when the value will be overwritten before use, e.g. right before `std::cin >> x;`.

Q: What is wrong with this line?
```cpp
int a, b = 5;
```
A: Only `b` is initialized. `a` is left uninitialized. Write `int a = 5, b = 5;`, or better, define each variable on its own line.

Q: How do you silence a warning about an intentionally unused variable?
A: Mark it with the C++17 attribute `[[maybe_unused]]`, and use it sparingly:
```cpp
[[maybe_unused]] int unused { 5 };
```

Q: What do `std::cout` with `<<` and `std::cin` with `>>` do?
A: `std::cout << value` inserts the value into the console output (the insertion operator). `std::cin >> variable` extracts a value from keyboard input into the variable (the extraction operator). `cout` and `cin` always go on the left, and the arrows point the way the data moves.

Q: What is wrong with this line?
```cpp
std::cin << num;
```
A: `std::cin` uses the extraction operator `>>`, not `<<`. This is a compile error. Correct: `std::cin >> num;`

Q: What is the difference between `std::endl` and `'\n'`, and which should you prefer?
A: Both output a newline, but `std::endl` also flushes the output buffer every time, which is slower. Prefer `'\n'` for console output.

Q: What goes wrong with `std::cout << '/n';`?
A: It uses a forward slash, so it is not a newline escape. It's a multicharacter literal that prints a number (often something like `12142`). The newline escape uses a backslash: `'\n'`.

Q: Why might some `std::cout` output never appear if a program crashes?
A: `std::cout` is buffered. Output waits in a buffer until it is flushed, so anything not yet flushed is lost if the program crashes.

Q: How does `std::cin >> x` treat whitespace?
A: It skips leading whitespace (spaces, tabs, newlines). It stops extracting at the next whitespace or at the first character that can't be part of the value. Multiple values can be entered separated by whitespace.

Q: Given this code, what is printed for each input below?
```cpp
int x {};
std::cin >> x;
std::cout << "You entered " << x << '\n';
```
- `h`
- `3.7`
- `-3`
- `123abc`
- `abc123`
- `   +5` (three leading spaces)
A:
- `h`: 0 (extraction fails, so x is set to 0)
- `3.7`: 3 (the fraction is dropped, not rounded)
- `-3`: -3
- `123abc`: 123 (stops at the first non-digit)
- `abc123`: 0 (fails immediately)
- `   +5`: 5 (leading whitespace is skipped)

Q: With `int x {}; std::cin >> x;`, what happens if the user enters a number larger than an int can hold (e.g. 3 billion)?
A: `x` is set to the largest value an int can hold, typically `2147483647`, and further extractions fail until `std::cin` is cleared.

Q: What happens to the variable, and to later input, when `std::cin >> x` can't extract anything?
A: Since C++11, `x` is set to `0`. `std::cin` goes into a failed state, and later extractions fail until it is cleared.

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

Q: What is undefined behavior, and what can happen?
A: Code whose behavior the C++ language doesn't define. Anything can happen: different results on each run, consistently wrong results, crashes, code that works on one compiler but not another, or code that appears to work correctly.

Q: What is the difference between implementation-defined and unspecified behavior?
A: Both are left to the compiler. Implementation-defined behavior must be documented (e.g. `sizeof(int)` may be 4 or 2). Unspecified behavior doesn't have to be documented. Avoid both when possible.

Q: Why might an uninitialized variable show the same odd value (like -858993460) every time in Visual Studio?
A: Debug builds may fill uninitialized memory with a preset pattern. Release builds don't, so the value there is truly unpredictable.

Q: What are the rules for a valid C++ identifier?
A:
- It can't be a keyword
- It may contain only letters, digits, and underscores (no spaces or symbols)
- It must start with a letter or underscore, not a digit
- It is case-sensitive (`value` and `Value` are different names)

Q: Which identifiers are conventional, unconventional, or invalid?
```cpp
int sum {};
int _apples {};
int VALUE {};
int my variable name {};
int TotalCustomers {};
int void {};
int numFruit {};
int 3some {};
int meters_of_pipe {};
```
A:
- Conventional: `sum`, `numFruit`, `meters_of_pipe`
- Unconventional: `_apples` (leading underscore), `VALUE` (single words should be lowercase), `TotalCustomers` (variables should start lowercase)
- Invalid: `my variable name` (spaces), `void` (keyword), `3some` (starts with a digit)

Q: What naming conventions does learncpp recommend for variables and types?
A: Variables and functions start with a lowercase letter, with multi-word names in camelCase (or snake_case). Names starting with an uppercase letter are typically used for user-defined types (classes, structs, enums). Avoid leading underscores, since those are usually reserved for the compiler, OS, and libraries.

Q: How long should a variable name be?
A: In proportion to its scope: short names are fine for variables used briefly, and longer, descriptive names are better for widely used ones. Avoid abbreviations except very common ones (`num`, `idx`, `cm`).

Q: Name four places where whitespace is significant in C++.
A:
- Between some elements: `int x` (`intx` would be a single identifier)
- A newline ends a `//` comment
- Preprocessor directives (`#include ...`) must each be on their own line
- Inside quoted text, whitespace is kept literally (and a raw newline isn't allowed inside quotes)

Q: What does this print?
```cpp
std::cout << "Hello " "world!";
```
A: `Hello world!`. Adjacent string literals separated only by whitespace are concatenated.

Q: When splitting a long line at an operator such as `<<` or `+`, where should the operator go?
A: At the start of the next line, which makes it clear the line continues an expression:
```cpp
std::cout << "This is a really long line"
    << " that continues here\n";
```

Q: What is a literal?
A: A fixed value written directly into the source code, such as `5`, `'a'`, or `"Hello"`. Its value can't change.

Q: In an operation, what are operators, operands, and the return value?
A: The operator is the symbol for the operation (e.g. `+`). The operands are its input values. The return value is the output it produces.

Q: What is an operator's arity? Give an example of each kind.
A: The number of operands it takes:
- Unary (1): `-x` (negation)
- Binary (2): `x + y`, `std::cout << x`
- Ternary (3): the conditional operator `?:`
- Nullary (0): `throw`

Q: What do these print?
```cpp
std::cout << 3 + 4 - 5 << '\n';
std::cout << 2 + 3 * 4 << '\n';
```
A: `2` and `14`. Multiplication happens before addition (normal math precedence).

Q: What does this print, and why?
```cpp
int x { 2 };
std::cout << (x = 5) << '\n';
```
A: `5`. The assignment sets `x` to 5 and then returns `x`, which is printed.

Q: What is a side effect in C++?
A: An observable effect of an operation beyond its return value, such as `x = 5` changing `x` or `std::cout << 5` printing to the console.

Q: Why can you chain `x = y = 5` and `std::cout << "a" << "b"`?
A: `operator=` and `operator<<` return their left operand, so the result can feed straight into the next operator.

Q: What is the difference between a statement and an expression?
A: A statement makes the program perform an action. An expression calculates a value. Expressions can't stand alone and are always part of a statement.

Q: What is an expression statement, and what happens to its result?
A: An expression followed by a semicolon, e.g. `x = 5;` or `foo();`. The expression's resulting value is discarded.

Q: Classify each as (1) a statement with no expression, (2) a statement containing an expression, or (3) an expression statement:
```cpp
int x;
int x = 5;
x = 5;
std::cout << x;
```
A:
- `int x;`: (1), a plain definition
- `int x = 5;`: (2), the initializer `5` is an expression
- `x = 5;`: (3), using `operator=`
- `std::cout << x;`: (3), using `operator<<`

Q: What are subexpressions, full expressions, and compound expressions?
A: A subexpression is an expression used as an operand of another (in `x = 4 + 5`, the `4 + 5`). A full expression is not part of any larger expression. A compound expression uses two or more operators (`x = 4 + 5`).

Q: What does this program print?
```cpp
std::cout << 2 + 3 << '\n';
int x { 6 };
int y { x - 2 };
std::cout << y << '\n';
int z {};
z = x;
std::cout << z * x << '\n';
```
A:
```
5
4
36
```

Q: Which of these is the preferred way to print double the user's number, and why?
```cpp
num = num * 2;                    std::cout << num;    // (1)
int doubled { num * 2 };          std::cout << doubled; // (2)
std::cout << num * 2;                                   // (3)
```
A: (3). It uses an expression directly, needs no extra variable, and leaves `num` unchanged. (1) is worst, because it overwrites the original input.

Q: What workflow does learncpp recommend when writing a new program?
A: Write one small piece at a time, then compile and test it before adding more. If the code compiled before, a new compile error is almost certainly in the lines you just added. Once it works, clean it up: comments, formatting, and simplifying.
