package sim

const (
	// A falling cell gains one unit of velocity per tick, up to maxVel, and
	// covers one extra cell for every velPerCell units.
	maxVel     = 16
	velPerCell = 4
)

func (w *World) move(x, y int) {
	m := &materials[w.kind(x, y)]
	switch m.phase {
	case powder:
		_ = w.fall(x, y) || w.slide(x, y)
	case liquid:
		if w.fall(x, y) || m.viscosity > 0 && !w.chance(m.viscosity) {
			return
		}
		_ = w.slide(x, y) || w.spread(x, y)
	case gas:
		w.rise(x, y)
	}
}

// fall moves a cell straight down, faster the longer it has been falling.
func (w *World) fall(x, y int) bool {
	c := w.cells[y*w.W+x]
	below := w.kind(x, y+1)
	if !c.Kind.sinksInto(below) {
		w.cells[y*w.W+x].vel = 0
		return false
	}
	if materials[below].phase == liquid {
		// Sinking is slow, and knocks the speed out of whatever hit the surface.
		w.cells[y*w.W+x].vel = 0
		if w.chance(2) {
			w.swap(x, y, x, y+1)
		}
		return true
	}

	w.cells[y*w.W+x].vel = min(c.vel+1, maxVel)
	for range 1 + c.vel/velPerCell {
		next := w.kind(x, y+1)
		if !c.Kind.sinksInto(next) || materials[next].phase == liquid {
			break
		}
		w.swap(x, y, x, y+1)
		y++
	}
	return true
}

// slide moves a cell diagonally down, which is what makes piles slope.
func (w *World) slide(x, y int) bool {
	k := w.kind(x, y)
	dx := w.rng.IntN(2)*2 - 1
	for _, nx := range [2]int{x + dx, x - dx} {
		// Checking the side cell as well keeps grains from slipping through
		// the corners of a diagonal wall.
		if materials[w.kind(nx, y)].phase != solid && k.sinksInto(w.kind(nx, y+1)) {
			w.swap(x, y, nx, y+1)
			return true
		}
	}
	return false
}

// spread moves a liquid sideways. It keeps going the same way until something
// blocks it, so that pools level out instead of jittering in place.
func (w *World) spread(x, y int) bool {
	c := &w.cells[y*w.W+x]
	k, dx := c.Kind, int(c.dir)
	to := x
	for range materials[k].flow {
		if next := w.kind(to+dx, y); materials[next].phase != gas {
			break
		}
		to += dx
		if k.sinksInto(w.kind(to, y+1)) {
			break // found an edge to pour over
		}
	}
	if to == x {
		c.dir = -c.dir
		return false
	}
	w.swap(x, y, to, y)
	return true
}

// rise moves a gas up, or sideways if it is trapped under something.
func (w *World) rise(x, y int) {
	k := w.kind(x, y)
	dx := w.rng.IntN(3) - 1
	switch {
	case materials[w.kind(x+dx, y)].phase != solid && k.risesInto(w.kind(x+dx, y-1)):
		w.swap(x, y, x+dx, y-1)
	case k.risesInto(w.kind(x, y-1)):
		w.swap(x, y, x, y-1)
	case w.kind(x+dx, y) == Empty:
		w.swap(x, y, x+dx, y)
	}
}

func (w *World) swap(x0, y0, x1, y1 int) {
	a, b := y0*w.W+x0, y1*w.W+x1
	w.cells[a], w.cells[b] = w.cells[b], w.cells[a]
}
