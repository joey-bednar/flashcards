# Arrays & Hashing

Q: Two Sum: which pattern, and what complexity?
A: Hash map of value -> index. For each number, check whether `target - num` is already in the map. O(n) time, O(n) space.
