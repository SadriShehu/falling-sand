package sim

// Brush paints kind k with a round brush of radius r, dragged in a straight line
// from x0, y0 to x1, y1.
//
// Painting only fills empty space, so it never overwrites what is already there.
// The exceptions are Empty, which erases anything, and Fire, which also lights
// whatever flammable material it touches.
func (w *World) Brush(x0, y0, x1, y1, r int, k Kind) {
	steps := max(abs(x1-x0), abs(y1-y0), 1)
	for i := range steps + 1 {
		w.dab(x0+(x1-x0)*i/steps, y0+(y1-y0)*i/steps, r, k)
	}
}

func (w *World) dab(cx, cy, r int, k Kind) {
	// Solids and the eraser are painted as a filled disc. Everything else is
	// scattered, so that it pours instead of falling as one block.
	scatter := k != Empty && materials[k].phase != solid && r > 0

	for dy := -r; dy <= r; dy++ {
		for dx := -r; dx <= r; dx++ {
			x, y := cx+dx, cy+dy
			// r*r+r rather than r*r gives small brushes a rounder outline.
			if dx*dx+dy*dy > r*r+r || !w.inside(x, y) {
				continue
			}
			if k == Fire {
				w.ignite(x, y)
			}
			if k != Empty && (w.kind(x, y) != Empty || scatter && !w.chance(5)) {
				continue
			}
			w.Set(x, y, k)
		}
	}
}

func abs(n int) int { return max(n, -n) }
