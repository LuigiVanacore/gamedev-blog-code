# Collision Detection in Ebitengine, Without a Library

Code for the article [Collision Detection in Ebitengine, Without a Library](https://luigivanacore.com/go/collision-detection-ebitengine/).

A small arena: the hero shoots the nearest slime by itself, and nobody walks through the walls. Hold **C** to see the circles.

Needs Go 1.26 or later. Built with Ebitengine 2.9.9.

```sh
go run .
go test -v .
go test -run xxx -bench . -benchtime 0.05s -count 11 .
go run ./art   # draws the images again
```
