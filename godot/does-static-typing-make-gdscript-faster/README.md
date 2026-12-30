# Does Static Typing Make GDScript Faster? I Measured It

Code for the article [Does Static Typing Make GDScript Faster? I Measured It](https://luigivanacore.com/godot/does-static-typing-make-gdscript-faster/).

Thirty small cases, most of them in pairs: the same function without types and with them.

| File | What is inside |
| --- | --- |
| `cases.gd` | one function for each case |
| `bench.gd` | runs them in a new random order each round and prints the times |
| `tower/` | a script with four mistakes, `tower_before.gd`, and the same script with types |

Made with Godot 4.7.

```sh
godot --headless --path . --import      # only the first time
godot --headless --path .               # debug build, the one of the editor
godot --headless --path . --export-release Windows build/bench.exe
build/bench.exe --headless              # release build, the one of the players
```

Add `-- 21` at the end for 21 rounds instead of 15.

The cores of a laptop are often not equal, and Windows moves the program between them. Keep it on one:

```bat
start "" /b /wait /high /affinity 2 build\bench.exe --headless
```

## Results

Nanoseconds for one turn of the loop: the fastest round of each launch, middle of nine launches,
lowest and highest in brackets. The empty loop costs 8.6 (release) and 10.4 (debug).

| Case | Release, without types | Release, with types | Debug, without | Debug, with |
| --- | --- | --- | --- | --- |
| Two local numbers | 25.1 (24.2–31.7) | 15.4 (14.9–16.0) | 33.6 | 18.2 |
| `Vector2` | 13.9 (13.0–16.4) | 8.6 (8.1–8.8) | 17.9 | 10.7 |
| Function call | 46.4 (44.5–50.1) | 48.5 (46.9–49.6) | 106.5 | 105.6 |
| `Array[float]`, by index | 18.0 (17.2–28.0) | 15.5 (11.8–20.1) | 30.3 | 19.2 |
| `PackedFloat32Array`, by index | 18.0 (17.2–28.0) | 9.2 (8.9–9.7) | 30.3 | 11.3 |
| `Array[float]`, `for` | 16.3 (15.7–27.9) | 15.6 (10.9–19.2) | 21.9 | 17.2 |
| `PackedFloat32Array`, `for` | 16.3 (15.7–27.9) | 6.7 (6.5–7.0) | 21.9 | 8.3 |
| Dictionary | 48.1 (42.8–54.4) | 37.2 (35.8–37.6) | 53.6 | 40.1 |
| Property of a script | 38.6 (35.0–42.0) | 33.1 (32.1–36.8) | 42.3 | 34.6 |
| Method of another object | 59.0 (55.4–61.2) | 57.9 (55.3–59.6) | 121.9 | 121.2 |
| Property of a node | 31.3 (30.4–38.2) | 27.5 (26.5–29.0) | 48.9 | 40.7 |

| Call | Release | Debug |
| --- | --- | --- |
| Direct | 43.7 (42.9–44.9) | 103.7 |
| `Callable.call()` | 48.9 (47.4–49.7) | 96.6 |
| Signal, one listener | 135.9 (128.8–146.3) | 231.7 |
| Signal, three listeners | 278.0 (269.9–306.7) | 480.8 |

Measured on an Intel Core 7 350, Windows 11. Your numbers will differ.
