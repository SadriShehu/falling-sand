// Package sim is a falling-sand cellular automaton.
//
// The world is a fixed grid in which every cell holds one grain of one
// material. Each tick visits the cells from the bottom row up, lets each one
// react with its neighbours, and then moves it by swapping it with another
// cell. Cells only ever look at their immediate surroundings, so the work per
// grain doesn't depend on how many others there are.
//
// The package knows nothing about graphics or input, and a World is fully
// determined by its seed and the calls made on it.
package sim

import "math/rand/v2"

// Cell is one square of the grid.
type Cell struct {
	Kind Kind

	// Shade is a random value fixed when the cell is created. The simulation
	// ignores it; renderers use it to give materials some texture.
	Shade uint8

	// Life counts down the ticks a fire, smoke or steam cell has left. For a
	// flammable material it is zero until the cell catches fire, and then
	// counts down until it has burnt away.
	Life uint16

	vel  uint8 // fall speed, see World.fall
	dir  int8  // the way a liquid is currently spreading, -1 or 1
	done bool  // equals World.done once the cell has had its turn this tick
}

// Burning reports whether the cell is a flammable material that is alight.
func (c Cell) Burning() bool {
	return c.Life > 0 && materials[c.Kind].ignites > 0
}

// World is a grid of cells. The edges of the grid behave like stone walls.
type World struct {
	W, H int

	cells []Cell
	rng   *rand.Rand

	// done flips on every tick. A cell whose own flag matches has already been
	// updated, which stops a grain that moved into a row the scan hasn't
	// reached yet from being moved twice. Flipping saves resetting every flag.
	done bool
}

// New returns an empty world of w by h cells.
func New(w, h int, seed uint64) *World {
	return &World{
		W:     w,
		H:     h,
		cells: make([]Cell, w*h),
		rng:   rand.New(rand.NewPCG(seed, 0)),
	}
}

// Cells returns the grid in row-major order. It is the world's own storage, not
// a copy, so callers must not modify it.
func (w *World) Cells() []Cell { return w.cells }

// At returns the cell at x, y, or a stone cell outside the grid.
func (w *World) At(x, y int) Cell {
	if !w.inside(x, y) {
		return Cell{Kind: Stone}
	}
	return w.cells[y*w.W+x]
}

// Set replaces the cell at x, y. Positions outside the grid are ignored.
func (w *World) Set(x, y int, k Kind) {
	if !w.inside(x, y) {
		return
	}
	c := Cell{
		Kind:  k,
		Shade: uint8(w.rng.Uint32()),
		dir:   int8(w.rng.IntN(2)*2 - 1),
		done:  w.done,
	}
	switch k {
	case Fire:
		c.Life = w.between(12, 40)
	case Smoke:
		c.Life = w.between(60, 200)
	case Steam:
		c.Life = w.between(200, 600)
	}
	w.cells[y*w.W+x] = c
}

// Clear empties the world.
func (w *World) Clear() { clear(w.cells) }

// Count returns the number of cells that aren't empty.
func (w *World) Count() int {
	n := 0
	for i := range w.cells {
		if w.cells[i].Kind != Empty {
			n++
		}
	}
	return n
}

// Step advances the world by one tick.
func (w *World) Step() {
	w.done = !w.done
	for y := w.H - 1; y >= 0; y-- {
		// A fixed scan direction would make everything drift to one side.
		x, dx := 0, 1
		if w.chance(2) {
			x, dx = w.W-1, -1
		}
		for ; x >= 0 && x < w.W; x += dx {
			c := &w.cells[y*w.W+x]
			if c.Kind == Empty || c.done == w.done {
				continue
			}
			c.done = w.done
			if w.react(x, y) {
				w.move(x, y)
			}
		}
	}
}

func (w *World) inside(x, y int) bool {
	return x >= 0 && x < w.W && y >= 0 && y < w.H
}

func (w *World) kind(x, y int) Kind {
	if !w.inside(x, y) {
		return Stone
	}
	return w.cells[y*w.W+x].Kind
}

// chance is true one time in n.
func (w *World) chance(n int) bool { return w.rng.IntN(n) == 0 }

// between returns a random value in [lo, hi).
func (w *World) between(lo, hi int) uint16 {
	return uint16(lo + w.rng.IntN(hi-lo))
}
