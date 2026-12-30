package main

import (
	"fmt"
	"strconv"
)

// Stats is what a debug overlay shows in every frame.
type Stats struct {
	FPS      float64
	Entities int
	X, Y     float64
}

// overlayText builds a new string every time it is called.
func overlayText(s Stats) string {
	return fmt.Sprintf("FPS: %.1f\nEntities: %d\nPlayer: %.0f, %.0f", s.FPS, s.Entities, s.X, s.Y)
}

// appendOverlay writes the same text into a buffer that the caller keeps.
func appendOverlay(b []byte, s Stats) []byte {
	b = append(b, "FPS: "...)
	b = strconv.AppendFloat(b, s.FPS, 'f', 1, 64)
	b = append(b, "\nEntities: "...)
	b = strconv.AppendInt(b, int64(s.Entities), 10)
	b = append(b, "\nPlayer: "...)
	b = strconv.AppendFloat(b, s.X, 'f', 0, 64)
	b = append(b, ", "...)
	return strconv.AppendFloat(b, s.Y, 'f', 0, 64)
}

// Overlay keeps the last text and builds a new one only when the numbers change.
type Overlay struct {
	last   Stats
	text   string
	buffer []byte
}

func (o *Overlay) Text(s Stats) string {
	if s != o.last || o.text == "" {
		o.last = s
		o.buffer = appendOverlay(o.buffer[:0], s)
		o.text = string(o.buffer)
	}
	return o.text
}
