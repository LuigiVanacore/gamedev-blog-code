package main

import (
	_ "embed"
	"image/color"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	screenWidth  = 320
	screenHeight = 240
	frameSize    = 16
	playerSpeed  = 80.0 // pixels per second
)

//go:embed hero.png
var heroPNG []byte

// Facing is where the character looks. It is also an index into idle and walk.
type Facing int

const (
	Side Facing = iota
	Down
	Up
)

type Game struct {
	x, y       float64 // the middle of the feet
	facing     Facing
	faceLeft   bool // only when facing is Side
	attacking  bool
	idle, walk [3]*Animation
	attack     *Animation
	animator   Animator
}

func NewGame() (*Game, error) {
	sheet, err := loadImage(heroPNG)
	if err != nil {
		return nil, err
	}
	side := cutRow(sheet, 1, 4, frameSize)
	down := cutRow(sheet, 2, 4, frameSize)
	up := cutRow(sheet, 3, 4, frameSize)
	hit := cutRow(sheet, 4, 3, frameSize)
	return &Game{
		x: screenWidth / 2,
		y: screenHeight / 2,
		idle: [3]*Animation{
			Side: {Frames: cutRow(sheet, 0, 2, frameSize), FrameTime: 0.5},
			Down: {Frames: down[1:2], FrameTime: 1},
			Up:   {Frames: up[1:2], FrameTime: 1},
		},
		walk: [3]*Animation{
			Side: {Frames: side, FrameTime: 0.12},
			Down: {Frames: down, FrameTime: 0.12},
			Up:   {Frames: up, FrameTime: 0.12},
		},
		attack: &Animation{
			// A frame that appears twice stays twice as long.
			Frames:    []*ebiten.Image{hit[0], hit[0], hit[1], hit[2], hit[2], hit[2]},
			FrameTime: 0.06,
			Once:      true,
		},
	}, nil
}

func (g *Game) Update() error {
	dt := 1.0 / float64(ebiten.TPS())
	dx, dy := direction()
	g.step(dx, dy, inpututil.IsKeyJustPressed(ebiten.KeySpace), dt)
	return nil
}

// step moves the game forward. It reads no keys, so a test can call it.
func (g *Game) step(dx, dy float64, attack bool, dt float64) {
	if attack && !g.attacking {
		g.attacking = true
		g.facing = Side // the sheet has only this attack
		g.animator.Play(g.attack)
	}
	if g.attacking {
		g.animator.Update(dt)
		if g.animator.Finished() {
			g.attacking = false
			g.animator.Play(g.idle[g.facing])
		}
		return // no walking during the attack
	}

	g.x += dx * playerSpeed * dt
	g.y += dy * playerSpeed * dt
	switch {
	case dx != 0:
		g.facing, g.faceLeft = Side, dx < 0
	case dy > 0:
		g.facing = Down
	case dy < 0:
		g.facing = Up
	}
	if dx != 0 || dy != 0 {
		g.animator.Play(g.walk[g.facing])
	} else {
		g.animator.Play(g.idle[g.facing])
	}
	g.animator.Update(dt)
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{0x12, 0x13, 0x17, 0xff})
	faceLeft := g.facing == Side && g.faceLeft
	drawSprite(screen, g.animator.Frame(), g.x, g.y, faceLeft)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

func main() {
	game, err := NewGame()
	if err != nil {
		log.Fatal(err)
	}
	ebiten.SetWindowSize(screenWidth*3, screenHeight*3)
	ebiten.SetWindowTitle("Sprites and animation")
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
