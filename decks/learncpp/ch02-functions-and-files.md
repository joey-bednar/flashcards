# learncpp.com -- Chapter 2: C++ Basics: Functions and Files
# Source: https://www.learncpp.com/ (lessons 2.1 - 2.13 and 2.x)

Q: What is the difference between a parameter and an argument?
A: A parameter is a variable declared in the function header. An argument is the value the caller passes in at the call site, which initializes the parameter.

Q: What is pass by value?
A: The argument's value is copied into the parameter (copy-initialization), so the function works on its own copy. A parameter passed this way is a value parameter.

Q: How do you declare a parameter the function body doesn't use, and what are three reasons to have one?
A: Leave it unnamed, which avoids the "unreferenced parameter" warning:
```cpp
void g(int) { }
```
Reasons:
1. Temporarily, while refactoring a function, so existing calls don't break
2. To tell the prefix and postfix overloads of `++` and `--` apart
3. When a template needs only a parameter's type, not its value

Q: What is a temporary object, and when is it destroyed?
A: An unnamed (anonymous) object the compiler creates to hold a short-lived value, e.g. the value returned by value from a function. It has no scope, since it has no name, and is destroyed at the end of the full expression it was created in.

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

Q: What happens if a function is forward declared but never defined?
A: If it is never called, the program compiles and runs. If it is called, it compiles but fails to link (e.g. "unresolved external symbol").

Q: What are the three parts of the One Definition Rule (ODR), and what happens when each is broken?
A:
1. Within a file, each function, variable, type, or template in a given scope has only one definition. Breaking it: compile error.
2. Within a program, each function or variable in a given scope has only one definition. Breaking it: linker error.
3. Types, templates, inline functions, and inline variables may be defined in several files, but the definitions must be identical. Breaking it: undefined behavior.

Q: `add` is defined in `add.cpp` and called from `main.cpp`. Why is this a compile error, and how do you fix it?
A: The compiler compiles each file on its own and remembers nothing about other files, so `main.cpp` has never seen `add`. Add a forward declaration `int add(int x, int y);` to `main.cpp`. The linker then connects the call to the definition in `add.cpp`.

Q: Both `main.cpp` and `add.cpp` use `std::cout`. Where does `#include <iostream>` go?
A: In both files. Each file is compiled independently, so each needs its own includes.

Q: Should `main.cpp` `#include "add.cpp"` to get access to `add`?
A: No. Add `add.cpp` to the project and use a forward declaration or header instead. Including `.cpp` files:
1. Is unconventional
2. Makes ODR violations hard to avoid
3. Causes naming collisions
4. Slows builds: every file that includes the `.cpp` must be recompiled when it changes

Q: Which lines at global scope are errors?
```cpp
void foo();
int x;
x = 5;
int main() { return 0; }
```
A: Only `x = 5;`. A namespace, including the global one, may contain only declarations and definitions, not executable statements. (`int x;` compiles, but non-const global variables are discouraged.)

Q: What are the two forms of object-like macros, and which are acceptable?
A:
```cpp
#define IDENTIFIER                    // no substitution text
#define IDENTIFIER substitution_text  // replaced by its text
```
The form without substitution text is acceptable (used for conditional compilation). Avoid substitution text unless there's no viable alternative. Neither form ends with a semicolon.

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

Q: Why shouldn't you put function definitions in a header (for now)?
A: Each `.cpp` file that includes the header gets its own copy of the definition. Two such files violate the ODR and cause a linker error. (Later lessons cover exceptions: inline functions and variables, types, and templates.)

Q: How do you name a header file paired with `add.cpp`?
A: `add.h`: same base name, `.h` suffix (unless the project uses another convention).

Q: What is the difference between `#include <iostream>` and `#include "add.h"`?
A: Angle brackets are for headers from the compiler, OS, or installed libraries: only the include directories are searched. Double quotes are for your own headers: the current directory is searched first, then the include directories.

Q: Why is it `<iostream>` and not `<iostream.h>`?
A: The original `cout` and `cin` were declared in `iostream.h` in the global namespace. When C++ was standardized, all standard library names moved into `std` to avoid conflicts with user identifiers. So old programs using `<iostream.h>` wouldn't break, the new headers were given names without `.h`, and they declare everything in `std`.

Q: Why avoid `#include "../headers/myHeader.h"`, and what should you do instead?
A: It ties the code to the directory layout. Instead, add the directory to the compiler's include path:
```bash
g++ -o main -I./source/includes main.cpp
```

Q: Your file uses `std::string` but only includes `<iostream>`, and it compiles. What's wrong?
A: It relies on a transitive include (`<iostream>` happening to include `<string>`), which may not hold with another compiler or version. Each file should explicitly `#include` every header it needs, and a header should compile on its own.

Q: In what order should a `.cpp` file list its `#include`s?
A: 1) its paired header, 2) other headers from the same project, 3) third-party library headers, 4) standard library headers. Sort each group alphabetically. Including the most specific headers first exposes headers that are missing their own includes.

Q: What are the best practices for what goes in a header file?
A:
- Always include header guards
- Don't define variables or functions in it (for now)
- Give it a specific job, and keep it as independent as possible (e.g. A's declarations in `A.h`, B's in `B.h`)
- `#include` any other headers it needs, so it compiles on its own
- Only `#include` what you need
- Put documentation on what something does or how to use it in the header, and on how it works in the source file

Q: What is a header guard, and what does it look like for `add.h`?
A: Conditional compilation that stops a header's contents from being included more than once in the same file:
```cpp
#ifndef ADD_H
#define ADD_H

int add(int x, int y);

#endif
```
By convention, the name is the filename in all caps with underscores, but a more complex name avoids clashes with another header that has the same guard name. Every header should have one.

Q: What is `#pragma once`, and what are its downsides?
A: A one-line alternative to header guards that does the same job:
```cpp
#pragma once
```
It fails when multiple copies of the same header file are included, and it isn't part of the C++ standard. Google's coding guidelines use traditional header guards instead.
