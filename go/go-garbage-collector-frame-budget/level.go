package main

// Tile is one piece of a level. It points to its neighbours, so the collector
// has to follow every one of them, in every cycle.
type Tile struct {
	Kind     int64
	X, Y     int64
	Left, Up *Tile
	Item     *string
}

const width = 1024 // tiles in a row

// newLevel makes a level of about that many megabytes: the live heap.
func newLevel(megabytes int) []*Tile {
	const tileBytes = 48 + 8 // one Tile and the pointer to it
	tiles := make([]*Tile, megabytes<<20/tileBytes)
	for i := range tiles {
		tile := &Tile{Kind: int64(i % 5), X: int64(i % width), Y: int64(i / width)}
		if i%width > 0 {
			tile.Left = tiles[i-1]
		}
		if i >= width {
			tile.Up = tiles[i-width]
		}
		tiles[i] = tile
	}
	return tiles
}

// FlatTile has the same size and no pointers: neighbours and items are numbers,
// the places they have in their lists.
type FlatTile struct {
	Kind     int64
	X, Y     int64
	Left, Up int64
	Item     int64
}

func newFlatLevel(megabytes int) []FlatTile {
	const tileBytes = 48
	tiles := make([]FlatTile, megabytes<<20/tileBytes)
	for i := range tiles {
		tiles[i] = FlatTile{Kind: int64(i % 5), X: int64(i % width), Y: int64(i / width),
			Left: int64(i - 1), Up: int64(i - width)}
	}
	return tiles
}
