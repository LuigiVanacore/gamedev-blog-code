package main

import (
	_ "embed"
	"image/color"
	"log"
	"math"
	"math/rand/v2"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	screenWidth  = 320
	screenHeight = 240
	frameSize    = 16

	heroSpeed   = 80.0 // pixels per second
	heroHealth  = 5
	hurtTime    = 0.6 // seconds without damage after a hit
	enemySpeed  = 30.0
	enemyHealth = 2
	spawnTime   = 0.7
	shotSpeed   = 260.0
	shotTime    = 0.35 // seconds between two shots
)

//go:embed hero.png
var heroPNG []byte

//go:embed slime.png
var slimePNG []byte

type Hero struct {
	*Body
	animator Animator
	faceLeft bool
	health   int
	safeFor  float64 // seconds left without damage
}

type Enemy struct {
	*Body
	animator Animator
	health   int
	flash    float64
}

type Shot struct {
	*Body
	dx, dy float64
}

type Game struct {
	world   World
	hero    *Hero
	enemies []*Enemy
	shots   []*Shot

	idle, walk, hop *Animation

	untilSpawn, untilShot float64
}

func NewGame() (*Game, error) {
	heroSheet, err := loadImage(heroPNG)
	if err != nil {
		return nil, err
	}
	slimeSheet, err := loadImage(slimePNG)
	if err != nil {
		return nil, err
	}
	g := &Game{
		idle: &Animation{Frames: cutRow(heroSheet, 0, 2, frameSize), FrameTime: 0.5},
		walk: &Animation{Frames: cutRow(heroSheet, 1, 4, frameSize), FrameTime: 0.12},
		hop:  &Animation{Frames: cutRow(slimeSheet, 0, 2, frameSize), FrameTime: 0.25},
	}
	g.start()
	return g, nil
}

func (g *Game) start() {
	g.world, g.enemies, g.shots = World{}, nil, nil
	hero := &Hero{health: heroHealth}
	hero.Body = &Body{X: screenWidth / 2, Y: screenHeight / 2, Radius: 5, Layer: LayerHero, Mask: LayerEnemy}
	hero.OnHit = func(*Body) {
		if hero.safeFor > 0 {
			return
		}
		hero.health--
		hero.safeFor = hurtTime
	}
	g.hero = hero
	g.world.Add(hero.Body)
}

func (g *Game) spawnEnemy(x, y float64) {
	enemy := &Enemy{health: enemyHealth}
	enemy.Body = &Body{X: x, Y: y, Radius: 6, Layer: LayerEnemy, Mask: LayerShot}
	enemy.OnHit = func(*Body) {
		enemy.health--
		enemy.flash = 0.1
		if enemy.health <= 0 {
			enemy.Dead = true
		}
	}
	enemy.animator.Play(g.hop)
	g.enemies = append(g.enemies, enemy)
	g.world.Add(enemy.Body)
}

func (g *Game) spawnShot(dx, dy float64) {
	shot := &Shot{dx: dx, dy: dy}
	shot.Body = &Body{X: g.hero.X, Y: g.hero.Y, Radius: 2, Layer: LayerShot, Mask: LayerEnemy}
	shot.OnHit = func(*Body) { shot.Dead = true }
	g.shots = append(g.shots, shot)
	g.world.Add(shot.Body)
}

func (g *Game) Update() error {
	dt := 1.0 / float64(ebiten.TPS())

	g.moveHero(dt)
	g.moveEnemies(dt)
	g.moveShots(dt)
	g.world.Collide()
	g.removeDead()

	if g.hero.health <= 0 {
		g.start()
	}
	return nil
}

func (g *Game) moveHero(dt float64) {
	dx, dy := direction()
	h := g.hero
	h.X = min(max(h.X+dx*heroSpeed*dt, h.Radius), screenWidth-h.Radius)
	h.Y = min(max(h.Y+dy*heroSpeed*dt, h.Radius), screenHeight-h.Radius)
	h.safeFor -= dt
	if dx != 0 {
		h.faceLeft = dx < 0
	}
	if dx != 0 || dy != 0 {
		h.animator.Play(g.walk)
	} else {
		h.animator.Play(g.idle)
	}
	h.animator.Update(dt)

	g.untilShot -= dt
	if target := g.nearestEnemy(); target != nil && g.untilShot <= 0 {
		g.untilShot = shotTime
		distance := math.Hypot(target.X-h.X, target.Y-h.Y)
		if distance > 0 {
			g.spawnShot((target.X-h.X)/distance, (target.Y-h.Y)/distance)
		}
	}
}

func (g *Game) nearestEnemy() *Enemy {
	var nearest *Enemy
	best := math.Inf(1)
	for _, enemy := range g.enemies {
		if d := math.Hypot(enemy.X-g.hero.X, enemy.Y-g.hero.Y); d < best {
			nearest, best = enemy, d
		}
	}
	return nearest
}

func (g *Game) moveEnemies(dt float64) {
	g.untilSpawn -= dt
	if g.untilSpawn <= 0 {
		g.untilSpawn = spawnTime
		angle := rand.Float64() * 2 * math.Pi
		g.spawnEnemy(screenWidth/2+math.Cos(angle)*210, screenHeight/2+math.Sin(angle)*210)
	}
	for _, enemy := range g.enemies {
		dx, dy := g.hero.X-enemy.X, g.hero.Y-enemy.Y
		if distance := math.Hypot(dx, dy); distance > 1 {
			enemy.X += dx / distance * enemySpeed * dt
			enemy.Y += dy / distance * enemySpeed * dt
		}
		enemy.flash -= dt
		enemy.animator.Update(dt)
	}
	for i, a := range g.enemies {
		for _, b := range g.enemies[i+1:] {
			push(a.Body, b.Body)
		}
	}
}

func (g *Game) moveShots(dt float64) {
	for _, shot := range g.shots {
		shot.X += shot.dx * shotSpeed * dt
		shot.Y += shot.dy * shotSpeed * dt
		if shot.X < 0 || shot.X > screenWidth || shot.Y < 0 || shot.Y > screenHeight {
			shot.Dead = true
		}
	}
}

// removeDead cleans the three lists, once all the collisions are done.
func (g *Game) removeDead() {
	g.world.RemoveDead()
	g.enemies = slices.DeleteFunc(g.enemies, func(e *Enemy) bool { return e.Dead })
	g.shots = slices.DeleteFunc(g.shots, func(s *Shot) bool { return s.Dead })
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{0x2a, 0x35, 0x3a, 0xff})
	for _, enemy := range g.enemies {
		g.drawBody(screen, enemy.Body, enemy.animator.Frame(), false, enemy.flash > 0)
	}
	blink := g.hero.safeFor > 0 && int(g.hero.safeFor*10)%2 == 0
	g.drawBody(screen, g.hero.Body, g.hero.animator.Frame(), g.hero.faceLeft, blink)
	for _, shot := range g.shots {
		vector.FillCircle(screen, float32(shot.X), float32(shot.Y), float32(shot.Radius), color.White, false)
	}
	for i := range g.hero.health {
		vector.FillRect(screen, float32(6+i*9), 6, 7, 7, color.RGBA{0xe8, 0x5d, 0x75, 0xff}, false)
	}
	if ebiten.IsKeyPressed(ebiten.KeyC) {
		for _, body := range g.world.bodies {
			vector.StrokeCircle(screen, float32(body.X), float32(body.Y), float32(body.Radius), 1, color.RGBA{0xff, 0xd1, 0x66, 0xff}, false)
		}
	}
}

// drawBody draws a sprite with its feet at the bottom of the circle.
func (g *Game) drawBody(screen *ebiten.Image, body *Body, frame *ebiten.Image, faceLeft, bright bool) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM = spriteGeoM(frame, math.Floor(body.X), math.Floor(body.Y+body.Radius), faceLeft)
	if bright {
		op.ColorScale.Scale(2, 2, 2, 1)
	}
	screen.DrawImage(frame, op)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenWidth, screenHeight
}

// direction reads the arrow keys and WASD. Diagonals have length 1 too.
func direction() (dx, dy float64) {
	if ebiten.IsKeyPressed(ebiten.KeyArrowLeft) || ebiten.IsKeyPressed(ebiten.KeyA) {
		dx--
	}
	if ebiten.IsKeyPressed(ebiten.KeyArrowRight) || ebiten.IsKeyPressed(ebiten.KeyD) {
		dx++
	}
	if ebiten.IsKeyPressed(ebiten.KeyArrowUp) || ebiten.IsKeyPressed(ebiten.KeyW) {
		dy--
	}
	if ebiten.IsKeyPressed(ebiten.KeyArrowDown) || ebiten.IsKeyPressed(ebiten.KeyS) {
		dy++
	}
	if dx != 0 && dy != 0 {
		const invSqrt2 = 0.7071067811865476
		dx *= invSqrt2
		dy *= invSqrt2
	}
	return dx, dy
}

func main() {
	game, err := NewGame()
	if err != nil {
		log.Fatal(err)
	}
	ebiten.SetWindowSize(screenWidth*3, screenHeight*3)
	ebiten.SetWindowTitle("Collisions")
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
