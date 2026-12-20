package game

import (
	"image/color"
	"slices"
	"testing"

	"github.com/sadrishehu/falling-sand/internal/sim"
)

// newTestGame is a game with an empty world and nothing that needs a window.
func newTestGame() *Game {
	return &Game{
		world:   sim.New(worldW, worldH, 1),
		tool:    sim.Stone,
		buttons: newToolbar(),
		scale:   1,
	}
}

func at(x, y float64) pointer { return pointer{x: x, y: y, down: true} }

func TestEveryMaterialHasAColour(t *testing.T) {
	for k := range sim.NumKinds {
		if looks[k].color == (color.RGBA{}) {
			t.Errorf("%v has no colour", k)
		}
	}
}

func TestToolbarFitsAndDoesntOverlap(t *testing.T) {
	right := 0.0
	for _, b := range newToolbar() {
		if b.x < right {
			t.Errorf("%s overlaps the button before it", b.label)
		}
		right = b.x + b.w
	}
	if right > Width-90 {
		t.Errorf("buttons end at %v, which leaves no room for the status text", right)
	}
}

func TestToolbarClicksSelectTools(t *testing.T) {
	g := newTestGame()
	for _, b := range g.buttons {
		if !b.isTool {
			continue
		}
		g.handlePointer(at(b.x+b.w/2, b.y+b.h/2))
		g.handlePointer(pointer{})
		if g.tool != b.tool {
			t.Errorf("clicking %s selected %v", b.label, g.tool)
		}
	}
	if g.world.Count() != 0 {
		t.Error("clicking the toolbar painted into the world")
	}
}

func TestPressStartedOnToolbarNeverPaints(t *testing.T) {
	g := newTestGame()
	g.handlePointer(at(100, viewH+20))
	g.tool = sim.Stone
	g.handlePointer(at(100, 100))
	if g.world.Count() != 0 {
		t.Error("dragging off the toolbar painted into the world")
	}
}

func TestDragPaintsAnUnbrokenLine(t *testing.T) {
	g := newTestGame()
	g.handlePointer(at(30, 90))
	g.handlePointer(at(600, 90)) // a fast flick: one tick, 190 cells
	for x := 10; x <= 200; x++ {
		if got := g.world.At(x, 30).Kind; got != sim.Stone {
			t.Fatalf("cell %d is %v, want Stone", x, got)
		}
	}
}

func TestSeparateStrokesArentJoined(t *testing.T) {
	g := newTestGame()
	g.handlePointer(at(30, 90))
	g.handlePointer(pointer{x: 600, y: 90})
	g.handlePointer(at(600, 90))
	if got := g.world.Count(); got != 2 {
		t.Fatalf("%d cells painted, want 2", got)
	}
}

func TestRightDragErases(t *testing.T) {
	g := newTestGame()
	g.handlePointer(at(30, 90))
	g.handlePointer(pointer{})
	g.handlePointer(pointer{x: 30, y: 90, down: true, erase: true})
	if g.world.Count() != 0 {
		t.Error("right-drag didn't erase")
	}
	if g.tool != sim.Stone {
		t.Error("erasing changed the selected tool")
	}
}

func TestBrushSizeStaysInRange(t *testing.T) {
	g := newTestGame()
	g.resizeBrush(-100)
	if g.brush != 0 {
		t.Errorf("brush shrank to %d", g.brush)
	}
	g.resizeBrush(1000)
	if g.brush != maxBrush {
		t.Errorf("brush grew to %d", g.brush)
	}
}

// Lava should break out of its basin and reach the lake without any help.
func TestOpeningScenePlaysOut(t *testing.T) {
	isSteam := func(c sim.Cell) bool { return c.Kind == sim.Steam }
	for seed := range uint64(5) {
		w := sim.New(worldW, worldH, seed)
		buildScene(w)
		for range 900 {
			w.Step()
		}
		if !slices.ContainsFunc(w.Cells(), isSteam) {
			t.Errorf("seed %d: lava hasn't reached the lake after 15 seconds", seed)
		}
	}
}
