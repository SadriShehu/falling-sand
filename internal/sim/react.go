package sim

// blastRadius is how far a single exploding grain of gunpowder reaches.
const blastRadius = 5

var neighbours = [8][2]int{
	{0, -1}, {-1, 0}, {1, 0}, {0, 1},
	{-1, -1}, {1, -1}, {-1, 1}, {1, 1},
}

// react applies everything a cell does besides moving. It reports whether the
// cell is still there afterwards and may move.
func (w *World) react(x, y int) bool {
	c := &w.cells[y*w.W+x]
	switch c.Kind {
	case Fire:
		return w.flicker(x, y)
	case Smoke:
		return w.expire(x, y, Empty)
	case Steam:
		return w.expire(x, y, Water)
	case Lava:
		return w.scorch(x, y)
	case Acid:
		return w.corrode(x, y)
	case Plant:
		w.grow(x, y)
	}
	if c.Burning() {
		return w.burn(x, y)
	}
	return true
}

// expire ages a short-lived cell, turning it into another kind at the end.
func (w *World) expire(x, y int, into Kind) bool {
	c := &w.cells[y*w.W+x]
	if c.Life > 1 {
		c.Life--
		return true
	}
	w.Set(x, y, into)
	return false
}

// flicker is fire: it spreads, boils water, and dies down into smoke.
func (w *World) flicker(x, y int) bool {
	if wx, wy, wet := w.heat(x, y); wet {
		if w.chance(3) {
			w.Set(wx, wy, Steam)
		}
		w.Set(x, y, Empty)
		return false
	}
	into := Empty
	if w.chance(4) {
		into = Smoke
	}
	return w.expire(x, y, into)
}

// scorch is lava: it spreads fire, fuses sand into glass, and boils water until
// it has cooled into stone.
func (w *World) scorch(x, y int) bool {
	if wx, wy, wet := w.heat(x, y); wet {
		w.Set(wx, wy, Steam)
		if w.chance(4) {
			w.Set(x, y, Stone)
			return false
		}
		return true
	}
	d := neighbours[w.rng.IntN(len(neighbours))]
	if w.kind(x+d[0], y+d[1]) == Sand && w.chance(12) {
		w.Set(x+d[0], y+d[1], Glass)
	}
	return true
}

// burn is a flammable cell that is alight. It throws off flames until there is
// nothing left of it.
func (w *World) burn(x, y int) bool {
	c := &w.cells[y*w.W+x]
	if c.Kind == Gunpowder {
		if c.Life--; c.Life == 0 {
			w.explode(x, y)
			return false
		}
		return true
	}

	// Water puts out solids. Oil floats on water, so it carries on burning.
	if _, _, wet := w.heat(x, y); wet && materials[c.Kind].phase == solid {
		c.Life = 0
		return true
	}
	if w.chance(6) {
		d := neighbours[w.rng.IntN(len(neighbours))]
		if w.kind(x+d[0], y+d[1]) == Empty {
			w.Set(x+d[0], y+d[1], Fire)
		}
	}
	return w.expire(x, y, Fire)
}

// heat gives every flammable neighbour a chance to catch fire, and returns the
// position of a neighbouring water cell if there is one.
func (w *World) heat(x, y int) (wx, wy int, wet bool) {
	for _, d := range neighbours {
		nx, ny := x+d[0], y+d[1]
		k := w.kind(nx, ny)
		if k == Water {
			wx, wy, wet = nx, ny, true
		} else if n := materials[k].ignites; n > 0 && w.chance(n) {
			w.ignite(nx, ny)
		}
	}
	return wx, wy, wet
}

// ignite sets a flammable cell alight. Cells already burning are unaffected.
func (w *World) ignite(x, y int) {
	if !w.inside(x, y) {
		return
	}
	c := &w.cells[y*w.W+x]
	if b := materials[c.Kind].burns; b > 0 && c.Life == 0 {
		c.Life = w.between(b/2+1, b*3/2+1)
	}
}

// corrode is acid: it eats into one neighbour at a time and is used up doing so.
func (w *World) corrode(x, y int) bool {
	d := neighbours[w.rng.IntN(len(neighbours))]
	nx, ny := x+d[0], y+d[1]
	if !w.inside(nx, ny) || materials[w.kind(nx, ny)].acidProof || !w.chance(6) {
		return true
	}
	w.Set(nx, ny, Empty)
	if w.chance(2) {
		w.Set(x, y, Smoke)
		return false
	}
	return true
}

// grow lets a plant drink neighbouring water, turning it into more plant. It
// only grows into water that isn't crowded by plant already, which makes it
// branch out like weed instead of filling the pool.
func (w *World) grow(x, y int) {
	d := neighbours[w.rng.IntN(len(neighbours))]
	x, y = x+d[0], y+d[1]
	if w.kind(x, y) != Water || !w.chance(10) {
		return
	}
	crowd := 0
	for _, d := range neighbours {
		if w.kind(x+d[0], y+d[1]) == Plant {
			crowd++
		}
	}
	if crowd <= 2 {
		w.Set(x, y, Plant)
	}
}

// explode clears a disc around x, y. Gunpowder caught in the blast is lit rather
// than destroyed, so a pile goes up as a chain reaction.
func (w *World) explode(x, y int) {
	w.Set(x, y, Fire)
	const r = blastRadius
	for dy := -r; dy <= r; dy++ {
		for dx := -r; dx <= r; dx++ {
			dist2 := dx*dx + dy*dy
			nx, ny := x+dx, y+dy
			if dist2 > r*r || !w.inside(nx, ny) {
				continue
			}
			switch w.kind(nx, ny) {
			case Gunpowder:
				w.ignite(nx, ny)
			case Stone, Glass:
				// Only the heart of the blast can crack rock.
				if dist2 <= r*r/4 && w.chance(3) {
					w.Set(nx, ny, Sand)
				}
			case Water:
				if w.chance(4) {
					w.Set(nx, ny, Steam)
				}
			case Lava, Fire:
				// Already as hot as it gets.
			default:
				w.Set(nx, ny, [3]Kind{Empty, Fire, Smoke}[w.rng.IntN(3)])
			}
		}
	}
}
