package game

import (
	"math"

	"github.com/sadrishehu/falling-sand/internal/sim"
)

// buildScene fills an empty world with the opening scene. It plays out by itself:
// sand drains through an hourglass while lava burns through the wooden plug in
// its basin and pours into the lake. The cabin is full of gunpowder and is left
// for the player to deal with.
func buildScene(w *sim.World) {
	// Rolling bedrock, with a hollow on the right for the lake.
	for x := range worldW {
		top := 160 + 4*math.Sin(float64(x)/19)
		if d := math.Abs(float64(x)-236) / 62; d < 1 {
			top += 14 * (1 - d*d)
		}
		fill(w, x, int(top), x, worldH-1, sim.Stone)
	}
	fill(w, 182, 158, 290, 178, sim.Water)

	// An hourglass of sand emptying onto a ledge.
	w.Brush(14, 22, 44, 62, 1, sim.Stone)
	w.Brush(80, 22, 50, 62, 1, sim.Stone)
	for y := 24; y < 60; y++ {
		inset := (y - 22) * 30 / 40
		fill(w, 17+inset, y, 77-inset, y, sim.Sand)
	}
	w.Brush(30, 112, 74, 120, 1, sim.Stone)

	// A cabin with gunpowder stacked against its walls.
	fill(w, 112, 128, 115, 165, sim.Wood)
	fill(w, 160, 128, 163, 165, sim.Wood)
	fill(w, 112, 142, 163, 144, sim.Wood)
	w.Brush(104, 130, 138, 104, 1, sim.Wood)
	w.Brush(138, 104, 172, 130, 1, sim.Wood)
	fill(w, 116, 157, 159, 165, sim.Gunpowder)

	// The lava basin and its plug.
	w.Brush(206, 34, 222, 64, 2, sim.Stone)
	w.Brush(262, 34, 246, 64, 2, sim.Stone)
	w.Brush(222, 64, 229, 66, 2, sim.Stone)
	w.Brush(246, 64, 239, 66, 2, sim.Stone)
	fill(w, 230, 62, 238, 68, sim.Wood)
	for y := 40; y < 62; y++ {
		inset := (y - 34) * 16 / 30
		fill(w, 210+inset, y, 258-inset, y, sim.Lava)
	}

	// Plants on the far shore, close enough to the lake to drink from it.
	for x := 286; x < 316; x += 6 {
		w.Brush(x, 166, x+3, 150-x%9, 0, sim.Plant)
	}
}

// fill paints the empty cells of a rectangle, corners included.
func fill(w *sim.World, x0, y0, x1, y1 int, k sim.Kind) {
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			if w.At(x, y).Kind == sim.Empty {
				w.Set(x, y, k)
			}
		}
	}
}
