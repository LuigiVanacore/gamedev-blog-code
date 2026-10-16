# ECS in Go: Dense Arrays vs Interfaces, Benchmarked

Code for the article [ECS in Go: Dense Arrays vs Interfaces, Benchmarked](https://luigivanacore.com/go/ecs-in-go-dense-arrays-vs-interfaces/).

The same movement system over three layouts, and a test that they give the same result.

Needs Go 1.26 or later.

```sh
go test -v .
go test -run xxx -bench . -benchmem .
```

## ECS layouts — time per full pass

| Entities | Interface slice | Map | Dense arrays |
| --- | --- | --- | --- |
| 1,000 | 4.67 µs | 14.31 µs | 0.46 µs |
| 10,000 | 46.72 µs | 143.13 µs | 6.48 µs |
| 100,000 | 787.8 µs | 2.296 ms | 98.6 µs |
| 1,000,000 | 10.58 ms | 25.85 ms | 2.32 ms |

All three: **0 allocations per operation**.

## Heap footprint — 100,000 entities, 4 components each

| Layout | Heap | Per entity | Heap objects |
| --- | --- | --- | --- |
| Interface slice | 13.70 MB | 143.6 B | ~400,000 |
| Map | 30.52 MB | 320.1 B | ~500,000 |
| Dense arrays | 4.59 MB | 48.1 B | 4 |

## Random lookup — 10,000 lookups by entity ID

| | Total | Per lookup |
| --- | --- | --- |
| `map[uint32]int` | 63.08 µs | 6.31 ns |
| Sparse set | 6.92 µs | 0.69 ns |

Measured on an Intel Core Ultra 5 225U, Windows 11. Your numbers will differ.
