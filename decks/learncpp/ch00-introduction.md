# learncpp.com -- Chapter 0: Introduction / Getting Started
# Source: https://www.learncpp.com/ (lessons 0.1 - 0.13)

Q: What is machine language, and is it portable across CPUs?
A: The instruction set a CPU executes directly, encoded as bits (1s and 0s). It is not portable: each CPU family (instruction set architecture) has its own machine language.

Q: What does an assembler do?
A: Translates assembly language (human-readable mnemonics for machine instructions) into machine language.

Q: What is the difference between a compiler and an interpreter?
A: A compiler translates source code ahead of time into a standalone executable. An interpreter reads and runs the source code directly, without producing an executable first. C++ is normally compiled.

Q: Why are high-level languages like C++ more portable than assembly?
A: The same source can be compiled for many different CPUs/platforms, whereas assembly is tied to one instruction set architecture.

Q: Who created C, and when/where?
A: Dennis Ritchie, at Bell Labs, in 1972.

Q: Who created C++, when did it start, and what was its main addition over C?
A: Bjarne Stroustrup, starting in 1979, as an extension of C. Its main addition was object-oriented programming.

Q: When was C++ first standardized, and what standards followed?
A: 1998 (ISO). Then C++03, C++11, C++14, C++17, C++20, C++23, with a new standard roughly every three years.

Q: Which C++ standard is considered the start of "modern C++"?
A: C++11.

Q: What is the core design philosophy of C and C++?
A: "Trust the programmer": the language gives you freedom and won't stop you from doing dangerous things.

Q: What does the compiler do with each .cpp file?
A: Checks it against the language rules (reporting errors), then translates it into an object file (`name.o` on GCC/Clang, `name.obj` on MSVC). Each .cpp file is compiled independently.

Q: What does the linker do?
A: Combines all the object files (plus any libraries) into a single output file, usually an executable, and resolves references between files. A reference it can't resolve produces a linker error.

Q: Which library is linked into every C++ program by default?
A: The C++ Standard Library (which includes `<iostream>`).

Q: Write the classic Hello World program in C++.
A:
```cpp
#include <iostream>

int main()
{
    std::cout << "Hello, world!";
    return 0;
}
```

Q: How do you compile and run `HelloWorld.cpp` from the command line with g++?
A:
```bash
g++ -o HelloWorld HelloWorld.cpp
./HelloWorld
```

Q: What does a linker error like "unresolved external symbol _main" usually mean?
A: The linker couldn't find a `main()` function, either because it isn't defined or because the file containing it isn't part of the build.

Q: How many `main()` functions can a C++ program have?
A: Exactly one.

Q: What is the difference between debug and release build configurations?
A: Debug turns optimizations off and includes debug info, so it's easier to step through; use it while developing. Release turns optimizations on and leaves debug info out; use it for shipping and for measuring performance.

Q: Which GCC/Clang flags would you use for a debug build and for a release build?
A:
```bash
g++ -ggdb ...          # debug: include debug info
g++ -O2 -DNDEBUG ...   # release: optimize, disable assert()
```

Q: What do the GCC optimization levels `-O0`, `-O2`, and `-O3` mean?
A: `-O0`: no optimization (the default; good for debugging). `-O2`: the recommended level for release builds. `-O3`: more aggressive optimizations, which aren't always faster than `-O2`.

Q: What are compiler extensions, and should you use them?
A: Non-standard behavior a particular compiler allows. Code that relies on them may not compile with other compilers, so the best practice is to disable them.

Q: How do you disable compiler extensions in GCC/Clang?
A: GCC/Clang: `-pedantic-errors`.

Q: What is the difference between a compiler error and a compiler warning?
A: An error stops compilation. A warning flags code that's probably wrong but lets compilation continue.

Q: Which GCC warning flags does learncpp recommend enabling?
A:
```bash
-Wall -Weffc++ -Wextra -Wconversion -Wsign-conversion
```

Q: How do you make the compiler treat warnings as errors in GCC?
A: GCC/Clang: `-Werror`.

Q: How do you select a C++ language standard with GCC/Clang?
A: The `-std=` flag, e.g.:
```bash
g++ -std=c++17 main.cpp
```
Older GCC versions (8 and 9) need `-std=c++2a` for C++20.

Q: Which language standard does learncpp target, and which one should a learner use?
A: The site targets C++17. Learners should use the latest finalized standard their compiler supports.

Q: How can a C++ program tell which language standard it was compiled with?
A: Check the `__cplusplus` macro (on MSVC 2015 and later, use `_MSVC_LANG`, because `__cplusplus` isn't set correctly by default):
```cpp
#include <iostream>

int main()
{
    std::cout << __cplusplus << '\n';
}
```

Q: Which `__cplusplus` values correspond to C++11, C++14, C++17, C++20, and C++23?
A:
- C++11: `201103L`
- C++14: `201402L`
- C++17: `201703L`
- C++20: `202002L`
- C++23: `202302L`

(`199711L` means pre-C++11.)
