# Why Go Is a Surprisingly Good Language for Games (And Where It Isn't)

Code for the article [Why Go Is a Surprisingly Good Language for Games (And Where It Isn't)](https://luigivanacore.com/go/why-go-for-game-development/).

Moves 20,000 entities for 3,600 frames, with nothing, 64 KB and 1 MB of garbage per frame,
and prints the GC cycles and the pauses.

Needs Go 1.26 or later.

```sh
go run .
```

## GC pressure — 3,600 frames, 20,000 entities

| Per-frame garbage | Total allocated | GC cycles | Wall time |
| --- | --- | --- | --- |
| none | 0 MB | 0 | 103 ms |
| 64 KB | 247 MB | 77 | 171 ms |
| 1 MB | 3,937 MB | 1,138 | 892 ms |

Worst stop-the-world pause at 1 MB/frame landed in the 5.24–6.29 ms bucket.

On Windows the clock behind the pause histogram is coarse. Read its lowest bucket as "too
short to measure", not as a duration. The GC CPU fraction counts from the start of the
program, so it cannot be compared between scenarios.

Measured on an Intel Core Ultra 5 225U, Windows 11. Your numbers will differ.
