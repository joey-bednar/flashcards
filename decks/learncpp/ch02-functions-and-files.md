# learncpp.com -- Chapter 2: C++ Basics: Functions and Files
# Source: https://www.learncpp.com/ (lessons 2.1 - 2.13 and 2.x)

Q: What happens when a function is called?
A: The CPU puts a "bookmark" at the current point, runs the called function, and then returns to the bookmark and continues. The function making the call is the caller, and the function being called is the callee.

Q: What are the two parts of a function definition?
A: The function header (return type, name, and parentheses) and the function body (the curly braces and the statements between them).

Q: What is wrong with this code?
```cpp
int main()
{
    void foo()
    {
        std::cout << "foo!\n";
    }

    foo();
    return 0;
}
```
A: C++ does not allow nested functions (a function defined inside another). Move `foo` out of `main` and define it above `main`.

Q: What goes wrong if you write `doPrint;` instead of `doPrint();`?
A: Without the parentheses the function is not called. The code may fail to compile, and if it does compile, nothing happens.

Q: What does this print?
```cpp
void doB() { std::cout << "In doB()\n"; }

void doA()
{
    std::cout << "Starting doA()\n";
    doB();
    std::cout << "Ending doA()\n";
}

int main()
{
    std::cout << "Starting main()\n";
    doA();
    doB();
    std::cout << "Ending main()\n";
}
```
A:
```
Starting main()
Starting doA()
In doB()
Ending doA()
In doB()
Ending main()
```

Q: What are `foo`, `bar`, and `baz` called when used in examples?
A: Metasyntactic variables: placeholder names with no meaning of their own.

Q: What is the difference between a function's return type, return statement, and return value?
A: The return type (before the name) says what type of value is returned. The return statement (`return expr;`) picks the specific value. The return value is a copy of that value passed back to the caller (return by value).

Q: What are the three steps of a return statement?
A:
1. Evaluate the return expression to produce a value
2. Copy that value back to the caller
3. Exit the function and return control to the caller

Q: What does this print?
```cpp
int returnFive() { return 5; }

int main()
{
    std::cout << returnFive() << '\n';
    std::cout << returnFive() + 2 << '\n';
    returnFive();
}
```
A:
```
5
7
```
The third call's return value is ignored and discarded.

Q: What happens if a non-void function reaches its end without returning a value?
A: Undefined behavior (most compilers warn). The only exception is `main`, which implicitly returns `0`.

Q: What are the rules for `main`'s return type and for calling `main`?
A: `main` must return `int` (`void main()` is a compile error), and you must not call `main` explicitly. Some compilers allow calling it for C compatibility, but don't.

Q: What do `main`'s return values mean, and which are portable?
A: The return value is a status code (exit code) for the OS. `0` means success. The only portable values are `0`, `EXIT_SUCCESS`, and `EXIT_FAILURE` (the macros come from `<cstdlib>`). Other non-zero values conventionally mean failure but aren't guaranteed to be portable.

Q: Is `main` always the first function to run?
A: No. Initializers of global variables can call functions, and those run before `main`.

Q: What does this print?
```cpp
int getNumbers()
{
    return 5;
    return 7;
}

int main()
{
    std::cout << getNumbers() << '\n';
    std::cout << getNumbers() << '\n';
}
```
A: `5` on two lines. A function returns only one value per call, and it exits at the first `return` it executes, so `return 7;` never runs.

Q: What is a void function, and how does it return?
A: A function with return type `void`, which returns no value (a non-value returning function). It returns automatically at the closing brace, so it needs no return statement.

Q: Which lines fail to compile?
```cpp
void printA() { std::cout << "A\n"; }
void printB() { return 5; }

int main()
{
    printA();
    std::cout << printA() << '\n';
}
```
A: `printB` fails: a void function can't return a value. `std::cout << printA()` fails: a void function can't be used where a value is required. Calling `printA();` as its own statement is fine.

Q: Can you call a value-returning function as a standalone statement?
A: Yes. The return value is simply discarded.

Q: What is the difference between a parameter and an argument?
A: A parameter is a variable declared in the function header. An argument is the value the caller passes in at the call site, which initializes the parameter.

Q: What is pass by value?
A: The argument's value is copied into the parameter (copy-initialization), so the function works on its own copy. A parameter passed this way is a value parameter.

Q: What can an argument be, and what if the argument count doesn't match the parameter count?
A: Any valid expression, since it is just an initializer for the parameter. A mismatched argument count is a compile error.

Q: What does this print?
```cpp
int add(int x, int y) { return x + y; }
int multiply(int x, int y) { return x * y; }

int main()
{
    int a { 5 };
    std::cout << add(1 + 2, 3 * 4) << '\n';
    std::cout << add(a, a) << '\n';
    std::cout << add(1, multiply(2, 3)) << '\n';
    std::cout << add(1, add(2, 3)) << '\n';
}
```
A:
```
15
10
7
6
```

Q: What does this print?
```cpp
int add(int x, int y, int z) { return x + y + z; }
int multiply(int x, int y) { return x * y; }

int main()
{
    std::cout << multiply(add(1, 2, 3), 4) << '\n';
}
```
A: `24`. `add(1, 2, 3)` is 6, and `multiply(6, 4)` is 24.

Q: Find the two problems:
```cpp
int multiply(int x, int y)
{
    int product { x * y };
}

int main()
{
    std::cout << multiply(4) << '\n';
}
```
A: `multiply` takes two arguments but is called with one (compile error), and `multiply` never returns a value (undefined behavior). Fix: `return x * y;` and call `multiply(4, 5)`.

Q: Write a function `doubleNumber` that takes an int and returns twice its value.
A:
```cpp
int doubleNumber(int x)
{
    return 2 * x;
}
```

Q: How should you declare a parameter the function body doesn't use, and why might one exist?
A: Leave it unnamed, optionally with the name in a comment, which avoids the "unreferenced parameter" warning:
```cpp
void doSomething(int /*count*/) { }
```
Unused parameters are often kept so existing callers don't break after the function changes.

Q: What is a local variable?
A: A variable defined inside a function body. Function parameters are local variables too.

Q: What is the difference between lifetime and scope?
A: Lifetime is the time between an object's creation and destruction, a runtime property. Scope is where an identifier can be seen and used in the source code, a compile-time property.

Q: When are local variables created and destroyed?
A: Parameters are created when the function is entered. Body variables are created at their definition. They are destroyed in the opposite order of creation at the end of the block (parameters at the end of the function). Using an object after it has been destroyed is undefined behavior.

Q: What is local (block) scope?
A: An identifier is in scope from its point of definition to the end of the innermost enclosing curly braces. Using it outside that region is a compile error.

Q: What is the difference between an identifier being "out of scope" and an object "going out of scope"?
A: "Out of scope" applies to identifiers: the name can't be used at that point in the code. "Going out of scope" applies to objects: the object reaches the end of the scope it was created in and is destroyed.

Q: What does this print?
```cpp
void doIt(int x)
{
    int y { 4 };
    std::cout << "doIt: x = " << x << " y = " << y << '\n';
    x = 3;
    std::cout << "doIt: x = " << x << " y = " << y << '\n';
}

int main()
{
    int x { 1 };
    int y { 2 };
    std::cout << "main: x = " << x << " y = " << y << '\n';
    doIt(x);
    std::cout << "main: x = " << x << " y = " << y << '\n';
}
```
A:
```
main: x = 1 y = 2
doIt: x = 1 y = 4
doIt: x = 3 y = 4
main: x = 1 y = 2
```
`doIt`'s `x` and `y` are separate objects from `main`'s, so `main`'s values never change.

Q: Can two functions use the same names for their parameters and local variables?
A: Yes. Names declared in a function are visible only inside that function, so identical names in different functions are unrelated variables. This keeps functions independent.

Q: What is wrong with this design?
```cpp
int getValueFromUser(int val)
{
    std::cout << "Enter a value: ";
    std::cin >> val;
    return val;
}
```
A: The caller has to pass an argument that is never used. Make `val` a local variable and take no parameters. Rule: use a parameter only when the caller supplies the initial value, otherwise use a local.

Q: What is a temporary object, and when is it destroyed?
A: An unnamed (anonymous) object the compiler creates to hold a short-lived value, e.g. the value returned by value from a function. It has no scope, since it has no name, and is destroyed at the end of the full expression it was created in. Since C++17 the compiler can often skip creating it.

Q: Why doesn't this compile, and what are the two fixes?
```cpp
int main()
{
    std::cout << add(3, 4) << '\n';
}

int add(int x, int y) { return x + y; }
```
A: The compiler reads the file top to bottom, so at the call it hasn't seen `add` yet ("identifier not found"). Fix 1: define `add` above `main`. Fix 2: put a forward declaration above `main`:
```cpp
int add(int x, int y);
```

Q: When is reordering function definitions not enough, so a forward declaration is required?
A: When the function is defined in another file, and when functions call each other (A calls B and B calls A), since neither can come first.

Q: What is a function prototype (function declaration)?
A: The return type, name, and parameter types (parameter names optional), ending in a semicolon, with no body. Quick way to write one: copy the function header and add a semicolon.

Q: Write the preferred forward declaration for `int doMath(int first, int second, int third, int fourth)`.
A:
```cpp
int doMath(int first, int second, int third, int fourth);
```
Parameter names are optional and ignored by the compiler, but keep them for readability.

Q: What happens if a function is forward declared but never defined?
A: If it is never called, the program compiles and runs. If it is called, it compiles but fails to link (e.g. "unresolved external symbol").

Q: Does each program compile, fail to compile, or fail to link?
```cpp
// (a)
int add(int x, int y);
int main() { std::cout << add(3, 4, 5); }
int add(int x, int y, int z) { return x + y + z; }

// (b)
int add(int x, int y);
int main() { std::cout << add(3, 4); }
int add(int x, int y, int z) { return x + y + z; }

// (c)
int add(int x, int y, int z);
int main() { std::cout << add(3, 4, 5); }
int add(int z, int y, int x) { return x + y + z; }
```
A:
- (a) Doesn't compile: the only declaration seen at the call takes two arguments
- (b) Doesn't link: the call matches the declaration, but no two-parameter `add` is ever defined
- (c) Compiles and links: parameter names in a declaration don't have to match the definition

Q: What is the difference between a declaration, a definition, and a pure declaration?
A: A declaration tells the compiler an identifier exists, along with its type. A definition also implements it (function or type) or instantiates it (variable). Every definition is also a declaration. A pure declaration is a declaration that isn't a definition, e.g. a function prototype. In everyday usage, `int x;` is called a definition.

Q: What are the three parts of the One Definition Rule (ODR), and what happens when each is broken?
A:
1. Within a file, each function, variable, type, or template in a given scope has only one definition. Breaking it: compile error.
2. Within a program, each function or variable in a given scope has only one definition. Breaking it: linker error.
3. Types, templates, inline functions, and inline variables may be defined in several files, but the definitions must be identical. Breaking it: undefined behavior.

Q: When the compiler reports several errors, which one should you fix first?
A: The first one. Then compile again, since later errors are often caused by the first.

Q: `add` is defined in `add.cpp` and called from `main.cpp`. Why is this a compile error, and how do you fix it?
A: The compiler compiles each file on its own and remembers nothing about other files, so `main.cpp` has never seen `add`. Add a forward declaration `int add(int x, int y);` to `main.cpp`. The linker then connects the call to the definition in `add.cpp`.

Q: Why does C++ compile each source file independently?
A: Files can be compiled in any order, only changed files need recompiling, and names in one file are less likely to clash with names in another.

Q: How do you compile a program made of `main.cpp` and `add.cpp` with g++?
A:
```bash
g++ main.cpp add.cpp -o main
```

Q: How does C++ resolve an identifier used in an expression?
A:
1. If the file has no declaration or definition of it so far: compile error
2. Otherwise, if it is defined in the same file: the compiler connects the use to it
3. Otherwise, if it is defined in another file the linker can see: the linker connects it
4. Otherwise: linker error

Q: A two-file program gives a linker error like "unresolved external symbol add" or "undefined reference to add". What is the most likely cause?
A: The `.cpp` file with the definition isn't being compiled: it wasn't added to the project or command line, was added to the wrong project, or is excluded from the build.

Q: Both `main.cpp` and `add.cpp` use `std::cout`. Where does `#include <iostream>` go?
A: In both files. Each file is compiled independently, so each needs its own includes.

Q: Should `main.cpp` `#include "add.cpp"` to get access to `add`?
A: No. It may work, but `#include`-ing `.cpp` files invites naming collisions and ODR violations and slows rebuilds. Add `add.cpp` to the project and use a forward declaration or header instead.

Q: What is a naming collision, and when is it a compiler error versus a linker error?
A: Two identical identifiers in the same scope that the compiler or linker can't tell apart. In the same file it is a compiler error. In different files of the same program (e.g. both define `void myFcn(int)`) it is a linker error, even if the function is never called.

Q: What is a namespace?
A: A scope region (namespace scope) for declaring names. A name declared inside a namespace is distinct from any identical name in another scope, so two namespaces can define functions with the same declaration without colliding.

Q: What is the global namespace?
A: The implicit namespace for every name not defined inside a class, function, or namespace. Global names are in scope from their declaration to the end of the file. Global variables should generally be avoided.

Q: Which lines at global scope are errors?
```cpp
void foo();
int x;
x = 5;
int main() { return 0; }
```
A: Only `x = 5;`. A namespace, including the global one, may contain only declarations and definitions, not executable statements. (`int x;` compiles, but non-const global variables are discouraged.)

Q: Why is the standard library in namespace `std`?
A: So new standard library names can't collide with names in users' programs. When C++ was standardized, the library's names were moved into `std` (so `cout` is really `std::cout`).

Q: What does `::` do in `std::cout` and in `::foo()`?
A: It is the scope resolution operator, which names the namespace on its left. `std::cout` is a qualified name meaning `cout` in namespace `std`. With nothing on the left (`::foo`), it means the global namespace.

Q: What is a using-directive, and why should you avoid one at the top of a file or in a header?
A: `using namespace std;` lets you use names in `std` without the `std::` prefix. It brings back the collisions namespaces exist to prevent: any name you define may clash with a `std` name, now or in a future standard. Use explicit prefixes instead.

Q: Why doesn't this compile?
```cpp
#include <iostream>
using namespace std;

int cout() { return 5; }

int main()
{
    cout << "Hello, world!";
}
```
A: The using-directive makes both `std::cout` and the global `cout()` visible as `cout`, so the call is ambiguous. Writing `std::cout` fixes it.

Q: What does the preprocessor do, and what is a translation unit?
A: Before compilation, the preprocessor makes text changes to each code file in memory (the source files are not modified): it handles directives such as `#include`, strips comments, and ensures the file ends in a newline. Its output, a `.cpp` file plus everything it includes, is the translation unit that the compiler compiles. Preprocessing, compiling, and linking together are called translation.

Q: What is a preprocessor directive, and how does it end?
A: An instruction to the preprocessor that starts with `#` and ends at the newline, not a semicolon. The preprocessor doesn't understand C++ syntax. (`using namespace std;` is a using-directive, not a preprocessor directive.) The preprocessor's output contains no directives.

Q: What does `#include` do?
A: It replaces the directive with the contents of the included file, which is then preprocessed too (recursively), before the rest of the file is preprocessed.

Q: What are the two forms of object-like macros, and which are acceptable?
A:
```cpp
#define IDENTIFIER                    // no substitution text
#define IDENTIFIER substitution_text  // replaced by its text
```
The form without substitution text is acceptable (used for conditional compilation). Avoid substitution text unless there's no viable alternative. Neither form ends with a semicolon.

Q: How should macro names be written?
A: In all uppercase, with words separated by underscores, e.g. `MY_NAME`.

Q: What is a function-like macro, and should you use one?
A: A macro that acts like a function. They are generally considered unsafe, and almost anything they do can be done with a normal function.

Q: What does this print?
```cpp
#define PRINT_JOE

int main()
{
#ifdef PRINT_JOE
    std::cout << "Joe\n";
#endif

#ifdef PRINT_BOB
    std::cout << "Bob\n";
#endif

#ifndef PRINT_SUE
    std::cout << "Sue\n";
#endif
}
```
A:
```
Joe
Sue
```
`#ifdef` compiles its block if the name has been `#define`d, and `#ifndef` if it has not. `#if defined(X)` and `#if !defined(X)` are equivalent forms.

Q: How can you exclude a block of code that contains `/* */` comments from compilation?
A: Wrap it in `#if 0` ... `#endif`. This works where a `/* */` comment wouldn't, since those can't nest. Change it to `#if 1` to re-enable the code.

Q: With `#define FOO 9`, which `FOO` is replaced here?
```cpp
#ifdef FOO
    std::cout << FOO << '\n';
#endif
```
A: Only the one in the code, which prints `9`. Macros generally aren't substituted inside other preprocessor directives, so `#ifdef FOO` tests the name. Exception: most forms of `#if` and `#elif` do substitute macros.

Q: Is a `#define` placed inside a function body limited to that function?
A: No. The preprocessor doesn't understand functions, so the definition applies from that line to the end of the file, the same as at file level. Define macros outside functions to avoid confusion.

Q: What does this program print?
```cpp
// function.cpp
#include <iostream>

void doSomething()
{
#ifdef PRINT
    std::cout << "Printing!\n";
#endif
#ifndef PRINT
    std::cout << "Not printing!\n";
#endif
}

// main.cpp
void doSomething();
#define PRINT

int main()
{
    doSomething();
}
```
A: `Not printing!`. A `#define` lasts only until the end of the file it appears in, so `PRINT` is never defined in `function.cpp`. A directive affects another file only through `#include`.

Q: What is a header file for?
A: Propagating forward declarations into code files: declare things in one place and `#include` them wherever they're needed. For example, `<iostream>` forward declares `std::cout`. Headers aren't added to the compile command, since they are compiled as part of the files that include them.

Q: Why shouldn't you put function definitions in a header (for now)?
A: Each `.cpp` file that includes the header gets its own copy of the definition. Two such files violate the ODR and cause a linker error. (Later lessons cover exceptions: inline functions and variables, types, and templates.)

Q: Why should `add.cpp` `#include "add.h"`?
A: So the compiler can catch mismatches between the declaration and definition at compile time instead of link time. A different return type is a compile error. A different parameter type is not caught, because it just becomes an overload.

Q: How do you name a header file paired with `add.cpp`?
A: `add.h`: same base name, `.h` suffix (unless the project uses another convention).

Q: What is the difference between `#include <iostream>` and `#include "add.h"`?
A: Angle brackets are for headers from the compiler, OS, or installed libraries: only the include directories are searched. Double quotes are for your own headers: the current directory is searched first, then the include directories.

Q: What is the difference between `<iostream>` and `<iostream.h>`, and between `<cstdio>` and `<stdio.h>`?
A: The `.h` names are old, pre-standard headers that put names in the global namespace. `<iostream>` puts them in `std`. `<cstdio>` must declare names in `std` and may also put them in the global namespace, while `<stdio.h>` must use the global namespace and may also use `std`. Use the versions without `.h` for standard headers, and don't rely on optional locations.

Q: Why avoid `#include "../headers/myHeader.h"`, and what should you do instead?
A: It ties the code to the directory layout. Instead, add the directory to the compiler's include path:
```bash
g++ -o main -I./source/includes main.cpp
```

Q: Your file uses `std::string` but only includes `<iostream>`, and it compiles. What's wrong?
A: It relies on a transitive include (`<iostream>` happening to include `<string>`), which may not hold with another compiler or version. Each file should explicitly `#include` every header it needs, and a header should compile on its own.

Q: In what order should a `.cpp` file list its `#include`s?
A: 1) its paired header, 2) other headers from the same project, 3) third-party library headers, 4) standard library headers. Sort each group alphabetically. Including the most specific headers first exposes headers that are missing their own includes.

Q: What is a header guard, and what does it look like for `add.h`?
A: Conditional compilation that stops a header's contents from being included more than once in the same file:
```cpp
#ifndef ADD_H
#define ADD_H

int add(int x, int y);

#endif
```
By convention, the name is the filename in all caps with underscores. Every header should have one.

Q: `wave.h` includes `square.h`, which defines `int getSquareSides()`. `main.cpp` includes both. What happens, and what fixes it?
A: `main.cpp` gets two copies of the definition, which is a compile error (duplicate definition). Header guards in `square.h` fix it: the second copy is skipped.

Q: What don't header guards prevent?
A: A header being included once into each of several `.cpp` files. If it contains a function definition, the program still gets one definition per file and fails to link. Guards work per translation unit, so keep definitions in a `.cpp` file and only declarations in the header.

Q: What is `#pragma once`, and what are its downsides?
A: A shorter alternative to header guards that asks the compiler to guard the header. It isn't part of the C++ standard, so some compilers may not support it, and it can fail when the same header exists in several locations on disk. Many IDEs generate it, but some organizations (e.g. Google) require traditional guards. Other `#pragma`s are compiler-specific.

Q: What is a function stub?
A: A placeholder function with an empty (or minimal) body, so the program compiles before the real implementation is written.

Q: Write a program that reads two integers and prints their sum, using `readNumber()` (gets one int from the user) and `writeAnswer(int)` (prints the result).
A:
```cpp
#include <iostream>

int readNumber()
{
    std::cout << "Enter a number to add: ";
    int x {};
    std::cin >> x;
    return x;
}

void writeAnswer(int x)
{
    std::cout << "The answer is " << x << '\n';
}

int main()
{
    int x { readNumber() };
    int y { readNumber() };
    writeAnswer(x + y);
    return 0;
}
```

Q: Move `readNumber` and `writeAnswer` into `io.cpp`, with their declarations in a guarded header `io.h`. What goes in `io.h` and `main.cpp`?
A:
```cpp
// io.h
#ifndef IO_H
#define IO_H

int readNumber();
void writeAnswer(int x);

#endif

// main.cpp
#include "io.h"

int main()
{
    int x { readNumber() };
    int y { readNumber() };
    writeAnswer(x + y);
    return 0;
}
```
`io.cpp` includes `"io.h"` and then `<iostream>`, and holds the definitions. `main.cpp` doesn't need `<iostream>`, since it does no I/O itself.
