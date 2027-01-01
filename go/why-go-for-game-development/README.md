# Is Go Good for Game Development? Where It Fits

Code for the article [Is Go Good for Game Development? Where It Fits](https://luigivanacore.com/go/why-go-for-game-development/).

| File | What is inside |
| --- | --- |
| `main.go` | the same simulation with 0, 59 and 945 KB of garbage per frame, and the time of the frames |
| `clock_windows.go`, `clock_other.go` | a clock that is precise enough for one frame |
| `escape.go` | two functions that write `&Bullet{}`: one makes an object, the other does not |
| `overlay.go` | a debug text made in every frame, and two versions that make no garbage |
| `parallel.go` | a system in one loop, with one goroutine per entity, and with one per core |
| `vec.go` | vectors without operator overloading |
| `embedded/` | a program that carries its own map inside, with `go:embed` |
| `loading/` | a level that loads in the background while the game draws, with Ebitengine 2.9.9 |

Needs Go 1.26 or later. With Ebitengine 2.9, `loading` needs a C compiler on macOS and Linux.

```sh
go test . ./loading
go run .                         # one minute of frames, without waiting
go run . -paced -frames 900      # 15 seconds for each line, waiting like a game
go test -run xxx -bench . -benchmem .
go run ./embedded
go build -gcflags=-m .           # which values go on the heap
go run ./loading                 # -block and -tiles 64 show the two worse ways
```

`go run ./loading/makelevel` draws the map again.

## Results

3,600 frames, 20,000 entities, middle of nine launches, lowest and highest in brackets.

| Garbage per frame | GC cycles | Middle frame | 99th frame of 100 |
| --- | --- | --- | --- |
| None | 0 | 25 µs (24–26) | 0.11 ms (0.09–0.15) |
| 2,500 objects, 59 KB | 70 | 47 µs (47–50) | 0.42 ms (0.36–0.46) |
| 40,000 objects, 945 KB | 1,435 | 661 µs (626–707) | 2.3 ms (1.7–3.6) |

| Loading the level | Longest frame, middle of seven launches |
| --- | --- |
| Everything in `Update` | 154 ms (141–224) |
| Goroutine, all the tiles in one frame | 85 ms (73–178) |
| Goroutine, two tiles per frame | 23 ms (19–69) |

| System | Entities | One loop | One goroutine per entity | One per core |
| --- | --- | --- | --- | --- |
| `move` | 1,000 | 1.2 µs | 391 µs | 3.6 µs |
| `move` | 20,000 | 28 µs | 7,555 µs | 31 µs |
| `steer` | 1,000 | 56 µs | 373 µs | 45 µs |
| `steer` | 20,000 | 1,087 µs | 7,611 µs | 425 µs |

Measured on an Intel Core 7 350, Windows 11. Your numbers will differ.
