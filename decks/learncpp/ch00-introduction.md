# learncpp.com -- Chapter 0: Introduction / Getting Started
# Source: https://www.learncpp.com/ (lessons 0.1 - 0.13)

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
Pick the version with `c++11`, `c++14`, `c++17`, `c++20`, or `c++23`.
