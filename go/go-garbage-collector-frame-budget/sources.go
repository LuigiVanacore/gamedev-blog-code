package main

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
)

const cellSize = 32

type Enemy struct {
	ID, Health int
	X, Y       float64
}

type Cell struct{ X, Y int }

func cellOf(e *Enemy) Cell { return Cell{int(e.X) / cellSize, int(e.Y) / cellSize} }

// 1. A list built again in every frame.

func visible(enemies []*Enemy, width float64) []*Enemy {
	var list []*Enemy
	for _, e := range enemies {
		if e.X < width {
			list = append(list, e)
		}
	}
	return list
}

func visibleInto(list []*Enemy, enemies []*Enemy, width float64) []*Enemy {
	for _, e := range enemies {
		if e.X < width {
			list = append(list, e)
		}
	}
	return list
}

// 2. A grid of the enemies, built again in every frame.

func grid(enemies []*Enemy) map[Cell][]*Enemy {
	cells := make(map[Cell][]*Enemy)
	for _, e := range enemies {
		cells[cellOf(e)] = append(cells[cellOf(e)], e)
	}
	return cells
}

func gridInto(cells map[Cell][]*Enemy, enemies []*Enemy) {
	for cell, list := range cells {
		cells[cell] = list[:0] // empty, but the memory stays
	}
	for _, e := range enemies {
		cells[cellOf(e)] = append(cells[cellOf(e)], e)
	}
}

// 3. Values behind an interface.

type Event interface{ Apply() }

type Damage struct{ Target, Amount int }

func (d Damage) Apply() { applied += d.Amount }

var applied int

func hitAll(queue []Event, enemies []*Enemy) []Event {
	for _, e := range enemies {
		queue = append(queue, Damage{e.ID, 5}) // each one moves to the heap
	}
	return queue
}

func hitAllTyped(queue []Damage, enemies []*Enemy) []Damage {
	for _, e := range enemies {
		queue = append(queue, Damage{e.ID, 5})
	}
	return queue
}

// 4. Text.

func labels(enemies []*Enemy, draw func(string)) {
	for _, e := range enemies {
		draw(fmt.Sprintf("%d HP", e.Health))
	}
}

func labelsInto(buffer []byte, enemies []*Enemy, draw func([]byte)) []byte {
	for _, e := range enemies {
		buffer = strconv.AppendInt(buffer[:0], int64(e.Health), 10)
		buffer = append(buffer, " HP"...)
		draw(buffer)
	}
	return buffer
}

// 5. Sorting, to draw the enemies from the farthest to the nearest.

func sorted(enemies []*Enemy) []*Enemy {
	list := slices.Clone(enemies)
	slices.SortFunc(list, byY)
	return list
}

func sortInPlace(enemies []*Enemy) { slices.SortFunc(enemies, byY) }

func byY(a, b *Enemy) int { return cmp.Compare(a.Y, b.Y) }
