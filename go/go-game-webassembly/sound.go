package main

import (
	"encoding/binary"
	"math"

	"github.com/hajimehoshi/ebiten/v2/audio"
)

const sampleRate = 48_000

// Sounds holds the effects, already decoded: 16-bit samples, left and right.
type Sounds struct {
	context         *audio.Context
	shot, pop, hurt []byte
}

func NewSounds() *Sounds {
	return &Sounds{
		context: audio.NewContext(sampleRate),
		shot:    sweep(880, 440, 0.06, 0.12),
		pop:     sweep(300, 900, 0.09, 0.25),
		hurt:    sweep(220, 70, 0.25, 0.4),
	}
}

// Play starts a sound. Until the first click or key the browser keeps the audio
// closed: a sound started then would wait, and play later with all the others.
func (s *Sounds) Play(samples []byte) {
	if !s.context.IsReady() {
		return
	}
	s.context.NewPlayerFromBytes(samples).Play()
}

// sweep makes a tone that slides between two frequencies and fades out.
func sweep(from, to, seconds, volume float64) []byte {
	count := int(seconds * sampleRate)
	data := make([]byte, 0, count*4)
	phase := 0.0
	for i := range count {
		t := float64(i) / float64(count)
		phase += (from + (to-from)*t) / sampleRate
		value := int16(math.Sin(2*math.Pi*phase) * (1 - t) * volume * math.MaxInt16)
		data = binary.LittleEndian.AppendUint16(data, uint16(value)) // left
		data = binary.LittleEndian.AppendUint16(data, uint16(value)) // right
	}
	return data
}
