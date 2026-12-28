# System design concepts

Q: Why use consistent hashing instead of `hash(key) % N`?
A: When a node is added or removed, only about 1/N of the keys move instead of nearly all of them.
