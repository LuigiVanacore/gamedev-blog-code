# Ship a Go Game to the Browser with WebAssembly

Code for the article [Ship a Go Game to the Browser with WebAssembly](https://luigivanacore.com/go/go-game-webassembly/).

A small arena for the desktop and the browser. Move with the arrows, WASD or a finger; the hero shoots alone.

Needs Go 1.27 or later. Built with Ebitengine 2.10.7.

```sh
go run .          # on the desktop
go run ./build    # makes the folder dist, ready to upload
go run ./serve    # shows it in the browser, at http://localhost:8080
go test -v .
```

If the port is taken: `go run ./serve -address localhost:8090`. To open the game from a phone in the same
network: `go run ./serve -address :8080`.

The rest of the game is explained in
[Collision Detection in Ebitengine](https://luigivanacore.com/go/collision-detection-ebitengine/).
