// Package game puts a window, a toolbar and a paintbrush around the simulation.
package game

import (
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/sadrishehu/falling-sand/internal/sim"
)

// The user interface is laid out in a fixed space of Width by Height units,
// which Layout scales to fit whatever window it is given.
const (
	worldW, worldH = 320, 180
	cellSize       = 3

	viewW, viewH = worldW * cellSize, worldH * cellSize
	barH         = 72

	Width  = viewW
	Height = viewH + barH
)

const (
	defaultBrush = 4
	maxBrush     = 20
)

// Game implements ebiten.Game.
type Game struct {
	world  *sim.World
	paused bool
	tick   int

	tool    sim.Kind
	brush   int // radius in cells
	wheel   float64
	stroke  stroke
	pointer pointer
	painted bool // whether the player has painted yet, which hides the hint

	buttons []button
	view    *view
	scale   float64 // screen pixels per layout unit
}

// New returns a game showing the opening scene.
func New() *Game {
	g := &Game{
		world:   sim.New(worldW, worldH, rand.Uint64()),
		tool:    sim.Sand,
		brush:   defaultBrush,
		buttons: newToolbar(),
		view:    newView(),
		scale:   1,
	}
	buildScene(g.world)
	return g
}

// Update runs at a fixed 60 ticks per second, whatever the frame rate.
func (g *Game) Update() error {
	g.handleKeys()
	g.handleWheel()
	g.handlePointer(g.readPointer())
	if !g.paused {
		g.step()
	}
	return nil
}

func (g *Game) step() {
	g.world.Step()
	g.tick++
}

func (g *Game) reset() {
	g.world.Clear()
	buildScene(g.world)
}

func (g *Game) resizeBrush(by int) {
	g.brush = min(max(g.brush+by, 0), maxBrush)
}

// Layout asks for a screen at the display's native resolution, so that text and
// grains stay sharp at any window size.
func (g *Game) Layout(outsideW, outsideH int) (int, int) {
	dpi := 1.0
	if m := ebiten.Monitor(); m != nil {
		dpi = m.DeviceScaleFactor()
	}
	g.scale = max(dpi*min(float64(outsideW)/Width, float64(outsideH)/Height), 0.1)
	return int(Width * g.scale), int(Height * g.scale)
}
