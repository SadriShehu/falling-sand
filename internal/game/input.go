package game

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/sadrishehu/falling-sand/internal/sim"
)

// pointer is the state of the mouse or of a finger, in layout units.
type pointer struct {
	x, y  float64
	down  bool
	erase bool
	touch bool
}

// stroke tracks a press from start to finish, so that fast drags can be joined
// up and a press that starts on the toolbar doesn't paint.
type stroke struct {
	active bool
	paints bool
	x, y   int // the cell painted last
}

func (g *Game) readPointer() pointer {
	if ids := ebiten.AppendTouchIDs(nil); len(ids) > 0 {
		x, y := ebiten.TouchPosition(ids[0])
		return pointer{x: float64(x) / g.scale, y: float64(y) / g.scale, down: true, touch: true}
	}
	x, y := ebiten.CursorPosition()
	erase := ebiten.IsMouseButtonPressed(ebiten.MouseButtonRight)
	return pointer{
		x:     float64(x) / g.scale,
		y:     float64(y) / g.scale,
		down:  erase || ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft),
		erase: erase,
	}
}

func (g *Game) handlePointer(p pointer) {
	g.pointer = p
	if !p.down {
		g.stroke.active = false
		return
	}

	// Anything left of or above the world divides to a cell just outside it.
	x, y := floorDiv(p.x, cellSize), floorDiv(p.y, cellSize)
	if !g.stroke.active {
		g.stroke = stroke{active: true, paints: p.y < viewH, x: x, y: y}
		if !g.stroke.paints {
			g.click(p.x, p.y)
		}
	}
	if !g.stroke.paints {
		return
	}

	kind := g.tool
	if p.erase {
		kind = sim.Empty
	}
	g.world.Brush(g.stroke.x, g.stroke.y, x, y, g.brush, kind)
	g.stroke.x, g.stroke.y = x, y
	g.painted = true
}

func (g *Game) click(x, y float64) {
	for _, b := range g.buttons {
		if b.contains(x, y) {
			b.press(g)
			return
		}
	}
}

func (g *Game) handleKeys() {
	for _, b := range g.buttons {
		if inpututil.IsKeyJustPressed(b.key) {
			b.press(g)
		}
	}
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyBracketLeft):
		g.resizeBrush(-1)
	case inpututil.IsKeyJustPressed(ebiten.KeyBracketRight):
		g.resizeBrush(1)
	case g.paused && inpututil.IsKeyJustPressed(ebiten.KeyPeriod):
		g.step()
	}
}

// handleWheel adds up small movements, because a trackpad reports fractions of a
// notch and some browsers report a hundred units for a whole one.
func (g *Game) handleWheel() {
	_, dy := ebiten.Wheel()
	g.wheel += min(max(dy, -1), 1)
	if n := int(g.wheel); n != 0 {
		g.resizeBrush(n)
		g.wheel -= float64(n)
	}
}

func floorDiv(v, by float64) int {
	n := int(v / by)
	if v < 0 {
		n--
	}
	return n
}
