# learncpp.com -- Chapter 4: Fundamental Data Types
# Source: https://www.learncpp.com/ (lessons 4.1 - 4.12)

Q: How much data does each memory address hold?
A: One byte, which is 8 bits on modern systems.

Q: What are the categories of fundamental types, and which types are in each?
A:
- Floating point: `float`, `double`, `long double`
- Integral (boolean): `bool`
- Integral (character): `char`, `wchar_t`, `char8_t` (C++20), `char16_t` (C++11), `char32_t` (C++11)
- Integral (integer): `short`, `int`, `long`, `long long` (C++11)
- Null pointer: `std::nullptr_t` (C++11)
- Void: `void`

Q: What is the difference between the "standard integer types" and the "integral types"?
A: The standard integer types are `short`, `int`, `long`, and `long long`. The integral types are those plus `bool` and the `char` types.

Q: What are the character types `wchar_t`, `char8_t`, `char16_t`, and `char32_t` for?
A: `wchar_t` is mostly used with the Windows API. `char8_t` (C++20), `char16_t` (C++11), and `char32_t` (C++11) are for Unicode.

Q: Does this compile, and should you write it?
```cpp
int f(void)
{
    return 5;
}
```
A: It compiles (for backwards compatibility with C), but using `void` for an empty parameter list is deprecated. Write `int f()`.

Q: What are the minimum and typical sizes of `bool`, `char`, `short`, `int`, `long`, and `long long`?
A:
```
type        min bytes   typical bytes
bool        1           1
char        1           1
short       2           2
int         2           4
long        4           4 or 8
long long   8           8
```

Q: What are the minimum and typical sizes of `float`, `double`, `long double`, and `std::nullptr_t`?
A:
```
type             min bytes   typical bytes
float            4           4
double           8           8
long double      8           8, 12, or 16
std::nullptr_t   4           4 or 8
```

Q: What are the minimum and typical sizes of `wchar_t`, `char8_t`, `char16_t`, and `char32_t`?
A:
```
type       min bytes   typical bytes
wchar_t    1           2 or 4
char8_t    1           1
char16_t   2           2
char32_t   4           4
```

Q: What does `sizeof` return, and what can you pass to it?
A: The size in bytes, as a `std::size_t`. It takes a type or a variable: with `int x {};`, both `sizeof(int)` and `sizeof(x)` typically return `4`.

Q: What does `sizeof(void)` do?
A: It is a compile error, because `void` is an incomplete type. GCC with compiler extensions enabled returns `1` instead.

Q: What does `std::setw` do?
A: It sets the width of the next item printed (it's in `<iomanip>`), which is handy for lining up columns:
```cpp
std::cout << std::setw(16) << "bool:" << sizeof(bool) << " bytes\n";
```

Q: Are types that use less memory always faster?
A: No. CPUs are often optimized for processing `int`-sized data, so a 32-bit `int` can be faster than a 16-bit `short` or an 8-bit `char`.

Q: What is the range of an n-bit signed integer, and what are the 8, 16, 32, and 64-bit ranges?
A: -(2^(n-1)) to 2^(n-1) - 1:
- 8-bit: -128 to 127
- 16-bit: -32,768 to 32,767
- 32-bit: about ±2.1 billion (-2,147,483,648 to 2,147,483,647)
- 64-bit: about ±9.2 quintillion

Q: What happens here?
```cpp
int x { 2'147'483'647 }; // largest 32-bit int
x = x + 1;
std::cout << x << '\n';
```
A: Signed integer overflow, which is undefined behavior. It often wraps around and prints `-2147483648` (just as 8-bit 127 + 1 often gives -128), but that isn't guaranteed.

Q: What do `8 / 5` and `-8 / 5` evaluate to?
A: `1` and `-1`. Dividing two integers is integer division: the fractional part is dropped, not rounded.

Q: How do you define an unsigned integer, and what is the range of an n-bit unsigned integer?
A: Put `unsigned` before the type, e.g. `unsigned int x { 5 };`. The range is 0 to 2^n - 1:
- 8-bit: 0 to 255
- 16-bit: 0 to 65,535
- 32-bit: 0 to about 4.2 billion (4,294,967,295)
- 64-bit: 0 to about 18 quintillion

Q: What happens when an unsigned integer goes out of range, e.g. 8-bit 255 + 1, or 0 - 1?
A: It wraps around (modulo wrap-around), which is well-defined for unsigned types: 255 + 1 becomes 0, and 0 - 1 becomes 255.

Q: Why are unsigned integers usually avoided?
A: It's easy to accidentally go below 0 and wrap around to a huge number:
```cpp
unsigned int x { 2 };
unsigned int y { 3 };
std::cout << x - y << '\n'; // 4294967295
```

Q: With `int s { -1 };` and `unsigned int u { 1 };`, what is `s < u`?
A: `false`. When signed and unsigned are mixed, the signed value is converted to unsigned first, so -1 becomes 4294967295 (the largest 32-bit unsigned int).

Q: When is it appropriate to use unsigned integers?
A:
- Bit manipulation
- When well-defined wrap-around is required (e.g. encryption, random number generation)
- When it's unavoidable, e.g. some array indexing
- Embedded systems or other memory-constrained contexts

Q: What fixed-width integer types does C++ provide?
A: `std::int8_t`, `std::uint8_t`, `std::int16_t`, `std::uint16_t`, `std::int32_t`, `std::uint32_t`, `std::int64_t`, and `std::uint64_t` (from `<cstdint>`, C++11). Each has exactly the given number of bits.

Q: What does this print, and why?
```cpp
std::int8_t x { 65 };
std::cout << x << '\n';
std::cout << static_cast<int>(x) << '\n';
```
A: Most likely `A`, then `65`. `std::int8_t` and `std::uint8_t` usually behave like `char`, so `x` prints as the character with code 65. Casting to `int` prints the number.

Q: What are the downsides of fixed-width integers like `std::int32_t`?
A: They may be slower than a wider type on some CPU architectures, and they aren't guaranteed to exist on every (exotic) architecture.

Q: What are `std::int_least8_t` and `std::int_fast8_t`, and why avoid them?
A: `least` is the smallest type with at least that many bits. `fast` is the fastest type with at least that many bits. Avoid them because:
- Most programmers don't know them
- The fast types can use more memory than intended
- Their sizes differ across architectures, so behavior can differ

Q: Which integer type should you prefer in each case?
A:
- Size doesn't matter (e.g. counting 1 to 10): `int`
- A quantity that needs a guaranteed range: `std::int#_t`
- Bit manipulation or well-defined wrap-around: `std::uint#_t`

Q: Which integer types should you avoid, and what should you use instead?
A:
- `short` and `long`: use a fixed-width type
- The fast and least types: use a fixed-width type
- Unsigned types for quantities: use signed
- 8-bit fixed-width types: use 16-bit
- Compiler-specific types (e.g. MSVC's `__int8`)

Q: What is `std::size_t`?
A: The unsigned integral type that `sizeof` returns. It is at least 16 bits and usually as wide as the address width (32 bits in a 32-bit app, 64 bits in a 64-bit app). Get it from `<cstddef>`:
```cpp
#include <cstddef>

std::size_t s { sizeof(x) };
```

Q: What are the types of `5`, `5.0`, and `5.0f`?
A: `int`, `double`, and `float`. Floating point literals default to `double`, and the `f` suffix makes a `float`.

Q: How do you change how many digits `std::cout` shows for floating point numbers, and what is the default?
A: `std::setprecision(n)` from `<iomanip>`. The default precision is 6 significant digits.
```cpp
std::cout << std::setprecision(17) << 0.1 << '\n'; // 0.10000000000000001
```

Q: How many significant digits of precision do `float` and `double` have?
A: `float`: 6 to 9 (typically 7). `double`: 15 to 18 (typically 16).

Q: What does this print, and why?
```cpp
double d { 0.1 + 0.1 + 0.1 + 0.1 + 0.1 + 0.1 + 0.1 + 0.1 + 0.1 + 0.1 };
std::cout << std::setprecision(17) << d << '\n';
```
A: `0.99999999999999989`, not `1`. 0.1 can't be stored exactly, and rounding errors grow with each operation.

Q: How do you print bools as `true`/`false` instead of `1`/`0`?
A: `std::cout << std::boolalpha;` turns it on, and `std::cout << std::noboolalpha;` turns it off. `std::cin >> std::boolalpha;` lets `std::cin` read the words `true` and `false` into a bool.

Q: What does each line do?
```cpp
bool b1 { 0 };
bool b2 { 1 };
bool b3 { 2 };
bool b4 = 4;
```
A:
- `b1`: false
- `b2`: true
- `b3`: compile error, because brace initialization rejects the narrowing conversion
- `b4`: compiles (maybe with a warning) and is true, since any non-zero value converts to true

Q: Write an if statement that prints whether `x` is positive, negative, or zero.
A:
```cpp
if (x > 0)
    std::cout << "positive\n";
else if (x < 0)
    std::cout << "negative\n";
else
    std::cout << "zero\n";
```

Q: What is the difference between `std::cin >> ch` and `std::cin.get(ch)` for a `char ch {};`?
A: `std::cin >> ch` skips leading whitespace. `std::cin.get(ch)` reads the next character even if it is whitespace.

Q: What are `'a'`, `"a"`, and `'56'`?
A: `'a'` is a `char`. `"a"` is a C-style string. `'56'` is a multicharacter literal: it compiles, but its value depends on the compiler, so avoid it.

Q: What happens when you call `f(5)` for `void f(double x)`?
A: Implicit type conversion: the compiler converts the `int` 5 to the `double` 5.0. If an implicit conversion could lose data (e.g. passing `5.5` to an `int` parameter), the compiler warns.

Q: How do you explicitly convert `5.5` to an `int`, and what is the result?
A: With `static_cast<new_type>(expression)`:
```cpp
static_cast<int>(5.5) // 5, the fraction is dropped
```
It produces a new value without a warning and doesn't change the original.

Q: What do these conversions give (32-bit int)?
```cpp
int s { -1 };
static_cast<unsigned int>(s);

unsigned int u { 4294967295 };
static_cast<int>(u);
```
A: `4294967295`, because -1 wraps around to the largest unsigned value. The second is implementation-defined before C++20 and `-1` as of C++20.
