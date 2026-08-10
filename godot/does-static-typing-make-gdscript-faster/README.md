# Does Static Typing Make GDScript Faster? I Measured It

Code for the article [Does Static Typing Make GDScript Faster? I Measured It](https://luigivanacore.com/godot/does-static-typing-make-gdscript-faster/).

Microbenchmarks for GDScript. `verify_dispatch.gd` repeats the test of calls and signals in
reversed order, to see which results survive.

```sh
godot --headless --path . --script res://bench.gd
godot --headless --path . --script res://verify_dispatch.gd
```

Run each one at least three times before you trust a number.

## Godot 4.7 — GDScript, headless, best-of-9, three full repetitions

Ratios only. Absolute times on this machine varied up to 1.7× between runs for
identical code — the CPU is a hybrid P/E-core design and the scheduler moves the
benchmark between core types. These are also **editor-build** numbers; GDScript
runs with debug checks enabled there and an exported release build is faster.

**Reproduced across all three runs:**

| Comparison | Run A | Run B | Run C |
| --- | --- | --- | --- |
| `Array[float]` vs untyped `Array` | 1.93× | 1.57× | 1.90× faster |
| `PackedFloat32Array` vs untyped `Array` | 1.95× | 1.52× | 2.05× faster |
| `get_node(^"X")` vs cached reference | 2.72× | 2.44× | 3.74× slower |
| `get_node("X")` string vs `^""` literal | 1.43× | 1.50× | 1.35× slower |
| `signal emit` vs direct call (6 runs) | 1.1×–2.2× slower | | |
| 3 signal listeners vs 1 | 1.81× | 2.26× | 1.97× slower |

**Did NOT reproduce — not published as findings:**

| Comparison | Run A | Run B | Run C | Verdict |
| --- | --- | --- | --- | --- |
| Typed vs untyped local variables | 1.47× faster | 1.36× slower | 1.89× slower | sign flipped |
| Typed vs untyped function signatures | 1.22× faster | 1.08× faster | 1.03× slower | within noise |
| `Callable.call()` vs direct call | 1.39× faster | 1.23× faster | 0.94×, 0.95× | noise |

That last row nearly became a headline. It survived a re-test specifically
designed to break ordering artifacts (reversed and interleaved), then evaporated
on the third and fourth runs. Two confirmations were not enough.

Measured on an Intel Core Ultra 5 225U, Windows 11. Your numbers will differ.
