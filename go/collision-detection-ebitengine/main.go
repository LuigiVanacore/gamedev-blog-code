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
	knockSpeed  = 120.0 // pixels per second, right after a hit
	knockFade   = 8.0   // higher stops sooner
	shotSpeed   = 260.0
	shotTime    = 0.35 // seconds between two shots
	shotHits    = 2    // enemies that one shot can hit
)

var (
	ground = color.RGBA{0x2a, 0x35, 0x3a, 0xff}
	stone  = color.RGBA{0x6b, 0x74, 0x86, 0xff}
	red    = color.RGBA{0xe8, 0x5d, 0x75, 0xff}
	yellow = color.RGBA{0xff, 0xd1, 0x66, 0xff}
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
	animator       Animator
	health         int
	flash          float64 // seconds left of bright color
	knockX, knockY float64 // pixels per second
}

type Shot struct {
	*Body
	dx, dy   float64 // direction, of length 1
	hitsLeft int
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

// start puts the hero alone in the arena. It also runs when the hero dies.
func (g *Game) start() {
	g.world = World{walls: []Wall{
		{X: 70, Y: 60, W: 16, H: 64},
		{X: 200, Y: 160, W: 64, H: 16},
	}}
	g.enemies, g.shots = nil, nil

	hero := &Hero{health: heroHealth}
	hero.Body = &Body{X: screenWidth / 2, Y: screenHeight / 2, Radius: 5,
		Layer: LayerHero, Mask: LayerEnemy}
	hero.OnHit = func(*Body) {
		if hero.safeFor > 0 {
			return
		}
		hero.health--
		hero.safeFor = hurtTime
	}
	hero.animator.Play(g.idle)
	g.hero = hero
	g.world.Add(hero.Body)
}

func (g *Game) spawnEnemy(x, y float64) {
	enemy := &Enemy{health: enemyHealth}
	enemy.Body = &Body{X: x, Y: y, Radius: 6, Layer: LayerEnemy, Mask: LayerShot}
	enemy.OnHit = func(shot *Body) {
		enemy.health--
		enemy.flash = 0.1
		awayX, awayY := unit(enemy.X-shot.X, enemy.Y-shot.Y)
		enemy.knockX, enemy.knockY = awayX*knockSpeed, awayY*knockSpeed
		enemy.Dead = enemy.health <= 0
	}
	enemy.animator.Play(g.hop)
	g.enemies = append(g.enemies, enemy)
	g.world.Add(enemy.Body)
}

func (g *Game) spawnShot(dx, dy float64) {
	shot := &Shot{dx: dx, dy: dy, hitsLeft: shotHits}
	shot.Body = &Body{X: g.hero.X, Y: g.hero.Y, Radius: 2,
		Layer: LayerShot, Mask: LayerEnemy}
	shot.OnHit = func(enemy *Body) {
		shot.hitBefore = append(shot.hitBefore, enemy)
		shot.hitsLeft--
		shot.Dead = shot.hitsLeft == 0
	}
	g.shots = append(g.shots, shot)
	g.world.Add(shot.Body)
}

// unit gives a direction the length 1. No direction stays no direction.
func unit(dx, dy float64) (float64, float64) {
	length := math.Hypot(dx, dy)
	if length == 0 {
		return 0, 0
	}
	return dx / length, dy / length
}

func (g *Game) Update() error {
	dx, dy := direction()
	g.step(dx, dy, 1.0/float64(ebiten.TPS()))
	return nil
}

func (g *Game) step(dx, dy, dt float64) {
	// 1. Everything moves.
	g.moveHero(dx, dy, dt)
	g.moveEnemies(dt)
	g.moveShots(dt)
	// 2. New enemies and shots enter the lists.
	g.spawn(dt)
	g.shoot(dt)
	// 3. Who hits whom.
	g.world.Collide()
	// 4. Only now the dead leave.
	g.removeDead()

	if g.hero.health <= 0 {
		g.start()
	}
}

func (g *Game) moveHero(dx, dy, dt float64) {
	h := g.hero
	g.world.Move(h.Body, dx*heroSpeed*dt, dy*heroSpeed*dt)
	h.X = min(max(h.X, h.Radius), screenWidth-h.Radius)
	h.Y = min(max(h.Y, h.Radius), screenHeight-h.Radius)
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
}

func (g *Game) moveEnemies(dt float64) {
	for _, enemy := range g.enemies {
		dx, dy := unit(g.hero.X-enemy.X, g.hero.Y-enemy.Y)
		g.world.Move(enemy.Body,
			(dx*enemySpeed+enemy.knockX)*dt,
			(dy*enemySpeed+enemy.knockY)*dt)
		enemy.knockX *= math.Exp(-knockFade * dt)
		enemy.knockY *= math.Exp(-knockFade * dt)
		enemy.flash -= dt
		enemy.animator.Update(dt)
	}
	for i, a := range g.enemies {
		for _, b := range g.enemies[i+1:] {
			g.world.Push(a.Body, b.Body)
		}
	}
}

func (g *Game) moveShots(dt float64) {
	for _, shot := range g.shots {
		shot.X += shot.dx * shotSpeed * dt
		shot.Y += shot.dy * shotSpeed * dt
		outside := shot.X < 0 || shot.X > screenWidth ||
			shot.Y < 0 || shot.Y > screenHeight
		if outside || g.world.Blocked(shot.Body) {
			shot.Dead = true
		}
	}
}

// spawn adds a slime outside the screen, in a random direction.
func (g *Game) spawn(dt float64) {
	g.untilSpawn -= dt
	if g.untilSpawn > 0 {
		return
	}
	g.untilSpawn = spawnTime
	angle := rand.Float64() * 2 * math.Pi
	g.spawnEnemy(screenWidth/2+math.Cos(angle)*210, screenHeight/2+math.Sin(angle)*210)
}

// shoot fires at the nearest slime, if there is one and enough time has passed.
func (g *Game) shoot(dt float64) {
	g.untilShot -= dt
	target := g.nearestEnemy()
	if g.untilShot > 0 || target == nil {
		return
	}
	g.untilShot = shotTime
	g.spawnShot(unit(target.X-g.hero.X, target.Y-g.hero.Y))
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

// removeDead cleans the three lists, once all the collisions are done.
func (g *Game) removeDead() {
	g.world.RemoveDead()
	g.enemies = slices.DeleteFunc(g.enemies, func(e *Enemy) bool { return e.Dead })
	g.shots = slices.DeleteFunc(g.shots, func(s *Shot) bool { return s.Dead })
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(ground)
	for _, w := range g.world.walls {
		vector.FillRect(screen, float32(w.X), float32(w.Y), float32(w.W), float32(w.H), stone, false)
	}
	for _, enemy := range g.enemies {
		drawBody(screen, enemy.Body, enemy.animator.Frame(), false, enemy.flash > 0)
	}
	blink := g.hero.safeFor > 0 && int(g.hero.safeFor*10)%2 == 0
	drawBody(screen, g.hero.Body, g.hero.animator.Frame(), g.hero.faceLeft, blink)
	for _, shot := range g.shots {
		vector.FillCircle(screen, float32(shot.X), float32(shot.Y), float32(shot.Radius),
			color.White, false)
	}
	for i := range g.hero.health {
		vector.FillRect(screen, float32(6+i*9), 6, 7, 7, red, false)
	}
	if ebiten.IsKeyPressed(ebiten.KeyC) {
		g.drawCircles(screen)
	}
}

// drawBody draws a sprite with its feet at the bottom of the circle.
func drawBody(screen *ebiten.Image, body *Body, frame *ebiten.Image, faceLeft, bright bool) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM = spriteGeoM(frame, math.Floor(body.X), math.Floor(body.Y+body.Radius), faceLeft)
	if bright {
		op.ColorScale.Scale(2, 2, 2, 1)
	}
	screen.DrawImage(frame, op)
}

// drawCircles shows what Collide sees.
func (g *Game) drawCircles(screen *ebiten.Image) {
	for _, body := range g.world.bodies {
		vector.StrokeCircle(screen, float32(body.X), float32(body.Y), float32(body.Radius),
			1, yellow, false)
	}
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
	ebiten.SetWindowTitle("Collisions")
	if err := ebiten.RunGame(game); err != nil {
		log.Fatal(err)
	}
}
