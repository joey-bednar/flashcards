# Go vs Python

Q: Iterate over a map with both key and value (Python `for k, v in d.items()`) in Go?
A:
```go
for k, v := range m {
    fmt.Println(k, v)
}
```
Map iteration order in Go is randomized.

Q: How do you check whether a key exists in a Go map?
A: Use the two-value form: `v, ok := m[key]`. `ok` is false if the key is missing.

Q: What is Go's equivalent of a Python list?
A: A slice (`[]T`), grown with `append`.

Q: Write this Python in Go, Rust, C++, and TypeScript:
```python
squares = [x * x for x in nums if x % 2 == 0]
```
A:
```go
var squares []int
for _, x := range nums {
    if x%2 == 0 {
        squares = append(squares, x*x)
    }
}
```
```rust
let squares: Vec<i32> = nums.iter().filter(|x| *x % 2 == 0).map(|x| x * x).collect();
```
```cpp
std::vector<int> squares;
for (int x : nums) if (x % 2 == 0) squares.push_back(x * x);
```
```typescript
const squares: number[] = nums.filter((x) => x % 2 === 0).map((x) => x * x);
```
