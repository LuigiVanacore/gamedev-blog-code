//go:build debug

package main

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

func drawDebug(screen *ebiten.Image) {
	ebitenutil.DebugPrint(screen, fmt.Sprintf(
		"TPS %.1f  FPS %.1f", ebiten.ActualTPS(), ebiten.ActualFPS()))
}
