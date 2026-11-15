# The Go Garbage Collector and Your Frame Budget

Code for the article [The Go Garbage Collector and Your Frame Budget](https://luigivanacore.com/go/go-garbage-collector-frame-budget/).

A loop that throws away memory in every frame, with or without a level that stays in memory. It prints how
many cycles the garbage collector did and what happened to the frames.

Needs Go 1.27 or later, and nothing else.

```sh
go build -o budget.exe .
./budget.exe -live 50 -objects 40000                 # 50 MB of level, 945 KB of garbage per frame
./budget.exe -live 50 -objects 40000 -flat           # the same level without pointers
GOGC=400 ./budget.exe -live 50 -objects 40000
GOMEMLIMIT=60MiB ./budget.exe -live 50 -objects 40000 -frames 900
./budget.exe -live 50 -objects 40000 -frames 900 -paced -trace trace.out
go tool trace trace.out
```

In PowerShell set the variables first: `$env:GOGC="400"`.

- `garbage.go`: a meter to put in your own game.
- `sources.go`: five places where garbage comes from, and the versions that make none.

```sh
go test -v .
go test -run xxx -bench . .
```
