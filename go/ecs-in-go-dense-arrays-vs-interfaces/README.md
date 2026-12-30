# ECS in Go: Dense Arrays vs Interfaces, Benchmarked

Code for the article [ECS in Go: Dense Arrays vs Interfaces, Benchmarked](https://luigivanacore.com/go/ecs-in-go-dense-arrays-vs-interfaces/).

| File | What is inside |
| --- | --- |
| `ecs.go` | the same movement system over four designs |
| `sparse.go` | the sparse set: from an entity to its place in the arrays |
| `world.go` | a small world: create, find and remove entities |
| `ecs_test.go`, `world_test.go` | benchmarks, memory and tests |

Needs Go 1.26 or later.

```sh
go test -v .
go test -run xxx -bench . -benchmem .
```

On Windows, keep the benchmark on one core:

```bat
go test -c -o ecs.test.exe .
start "" /b /wait /high /affinity 2 ecs.test.exe -test.run xxx -test.bench .
```

## Results

Nanoseconds for one entity, middle of seven launches, lowest and highest in brackets.

| Entities | Interfaces | Interfaces, shuffled | Map | Structs | Dense arrays |
| --- | --- | --- | --- | --- | --- |
| 1,000 | 3.55 (3.50–4.03) | 3.63 (3.59–4.13) | 13.2 (13.0–15.0) | 0.66 (0.65–0.74) | 0.40 (0.39–0.45) |
| 10,000 | 3.59 (3.54–4.13) | 4.52 (4.26–4.97) | 13.6 (13.4–15.5) | 0.85 (0.82–0.96) | 0.68 (0.66–0.78) |
| 100,000 | 8.24 (7.38–8.99) | 30.9 (27.5–38.6) | 22.6 (20.8–24.0) | 1.42 (1.24–1.50) | 0.77 (0.70–0.85) |
| 1,000,000 | 11.0 (9.3–11.8) | 55.8 (52.1–58.4) | 23.0 (21.2–28.5) | 4.46 (3.90–4.70) | 1.96 (1.79–2.20) |

All of them: 0 allocations per operation.

| 100,000 entities | Memory | One entity | Objects |
| --- | --- | --- | --- |
| Interfaces | 13.7 MB | 144 bytes | 400,000 |
| Map | 30.5 MB | 320 bytes | 500,000 |
| Structs | 5.3 MB | 56 bytes | 1 |
| Dense arrays | 4.6 MB | 48 bytes | 4 |

| Finding one entity | `map[uint32]int` | Sparse set |
| --- | --- | --- |
| 10,000 entities | 5.87 (5.77–6.95) | 0.40 (0.38–0.46) |
| 1,000,000 entities | 8.35 (7.62–9.29) | 0.71 (0.67–0.80) |

Measured on an Intel Core 7 350, Windows 11. Your numbers will differ.
