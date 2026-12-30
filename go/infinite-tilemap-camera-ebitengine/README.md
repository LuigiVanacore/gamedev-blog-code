# Infinite Tilemaps and a Camera in Ebitengine

Code for the article [Infinite Tilemaps and a Camera in Ebitengine](https://luigivanacore.com/go/infinite-tilemap-camera-ebitengine/).

An 8x8 pattern of tiles that repeats forever, and a camera that follows the hero.
Left click digs a path, right click puts the ground back, Z changes the zoom.

Needs Go 1.26 or later. Built with Ebitengine 2.9.9.

```sh
go run .
go test .
go run -tags measure .   # gaps and drawing times, about 20 seconds
go run ./art              # draws the images again
```
