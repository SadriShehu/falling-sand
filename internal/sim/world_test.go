package sim

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

var glyphs = map[rune]Kind{
	'.': Empty, 's': Sand, '~': Water, '#': Stone, 'w': Wood, 'p': Plant,
	'o': Oil, 'L': Lava, 'a': Acid, 'g': Gunpowder, 'f': Fire, 'G': Glass,
}

// parse builds a world from a drawing, one rune per cell.
func parse(t *testing.T, seed uint64, drawing string) *World {
	t.Helper()
	rows := strings.Fields(drawing)
	w := New(len(rows[0]), len(rows), seed)
	for y, row := range rows {
		if len(row) != w.W {
			t.Fatalf("row %d is %d wide, want %d", y, len(row), w.W)
		}
		for x, r := range row {
			k, ok := glyphs[r]
			if !ok {
				t.Fatalf("unknown glyph %q", r)
			}
			w.Set(x, y, k)
		}
	}
	return w
}

func (w *World) steps(n int) {
	for range n {
		w.Step()
	}
}

func (w *World) count(k Kind) int {
	n := 0
	for _, c := range w.cells {
		if c.Kind == k {
			n++
		}
	}
	return n
}

// meanY is the average row of a material, so a larger value is lower down.
func (w *World) meanY(k Kind) float64 {
	sum, n := 0, 0
	for i, c := range w.cells {
		if c.Kind == k {
			sum += i / w.W
			n++
		}
	}
	return float64(sum) / float64(n)
}

func TestSandFallsToTheFloorAndStays(t *testing.T) {
	w := New(5, 40, 1)
	w.Set(2, 0, Sand)
	w.steps(60)
	if got := w.At(2, 39).Kind; got != Sand {
		t.Fatalf("floor is %v, want Sand", got)
	}
	if w.Count() != 1 {
		t.Fatalf("%d grains, want 1", w.Count())
	}
}

func TestFallingSpeedsUp(t *testing.T) {
	w := New(1, 200, 1)
	w.Set(0, 0, Sand)
	w.steps(10)
	early := w.meanY(Sand)
	w.steps(10)
	if late := w.meanY(Sand) - early; late <= early {
		t.Fatalf("fell %v cells in the first 10 ticks and %v in the next 10", early, late)
	}
}

func TestSandPilesWithoutDrifting(t *testing.T) {
	const size, mid = 101, 50
	left, right := 0, 0
	for seed := range uint64(20) {
		w := New(size, 60, seed)
		for range 300 {
			w.Set(mid, 0, Sand)
			w.steps(3)
		}
		w.steps(100)
		for i, c := range w.cells {
			switch x := i % size; {
			case c.Kind == Sand && x < mid:
				left++
			case c.Kind == Sand && x > mid:
				right++
			}
		}
	}
	if left == 0 || right == 0 {
		t.Fatalf("pile didn't spread: %d left, %d right", left, right)
	}
	if ratio := float64(left) / float64(right); ratio < 0.9 || ratio > 1.1 {
		t.Fatalf("pile leans: %d grains left, %d right", left, right)
	}
}

// Movement only swaps cells, so inert materials must never be gained or lost.
func TestInertMaterialsAreConserved(t *testing.T) {
	w := New(60, 60, 7)
	rng := rand.New(rand.NewPCG(7, 7))
	for y := range 60 {
		for x := range 60 {
			w.Set(x, y, [4]Kind{Empty, Sand, Water, Stone}[rng.IntN(4)])
		}
	}
	want := [3]int{w.count(Sand), w.count(Water), w.count(Stone)}
	for tick := range 500 {
		w.Step()
		if got := [3]int{w.count(Sand), w.count(Water), w.count(Stone)}; got != want {
			t.Fatalf("tick %d: sand, water, stone = %v, want %v", tick, got, want)
		}
	}
}

func TestWaterLevelsOut(t *testing.T) {
	w := New(40, 20, 3)
	for y := range 20 {
		for x := range 10 {
			w.Set(x, y, Water) // 200 cells stacked on the left: 5 full rows
		}
	}
	w.steps(600)
	for y := range 20 {
		for x := range 40 {
			want := Empty
			if y >= 15 {
				want = Water
			}
			if got := w.At(x, y).Kind; got != want {
				t.Fatalf("cell %d,%d is %v, want %v", x, y, got, want)
			}
		}
	}
}

func TestDensityOrdersLayers(t *testing.T) {
	tests := []struct{ light, heavy Kind }{
		{Water, Sand},
		{Oil, Water},
		{Water, Acid},
		{Water, Gunpowder},
		{Oil, Sand},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%v over %v", tt.light, tt.heavy), func(t *testing.T) {
			w := New(12, 24, 5)
			for y := range 24 {
				for x := range 12 {
					k := tt.heavy // start upside down, with the heavy one on top
					if y >= 12 {
						k = tt.light
					}
					w.Set(x, y, k)
				}
			}
			// Acid would eat some materials, but none of the pairs here.
			w.steps(2000)
			for x := range 12 {
				if top, bottom := w.At(x, 0).Kind, w.At(x, 23).Kind; top != tt.light || bottom != tt.heavy {
					t.Fatalf("column %d has %v on top and %v at the bottom", x, top, bottom)
				}
			}
		})
	}
}

func TestDiagonalWallsDontLeak(t *testing.T) {
	for _, k := range []Kind{Sand, Water, Smoke} {
		t.Run(k.String(), func(t *testing.T) {
			w := New(20, 20, 2)
			for i := range 20 {
				w.Set(i, i, Stone) // splits the world in two, corner to corner
			}
			above := func(i int) bool { return i%20 > i/20 }
			for i := range w.cells {
				if above(i) == (k != Smoke) && w.cells[i].Kind == Empty {
					w.Set(i%20, i/20, k)
				}
			}
			for range 50 {
				w.Step()
				for i, c := range w.cells {
					if c.Kind == k && above(i) != (k != Smoke) {
						t.Fatalf("%v leaked through to %d,%d", k, i%20, i/20)
					}
				}
			}
		})
	}
}

func TestReactions(t *testing.T) {
	tests := []struct {
		name    string
		drawing string
		ticks   int
		check   func(*World) bool
	}{
		{"fire leaves stone alone", `
			......
			.ffff.
			.####.`, 500,
			func(w *World) bool { return w.count(Stone) == 4 }},
		{"fire goes out on its own", `
			......
			.ffff.
			......`, 500,
			func(w *World) bool { return w.Count() == 0 }},
		{"lava and water make stone", `
			#~~~~#
			#~~~~#
			#LLLL#
			#LLLL#
			######`, 400,
			func(w *World) bool { return w.count(Stone) > 12 && w.count(Lava) < 8 }},
		{"lava fuses sand into glass", `
			#LLLL#
			#ssss#
			######`, 3000,
			func(w *World) bool { return w.count(Glass) > 0 }},
		{"plants branch out into water without filling it", `
			#~~~~~~~~#
			#~~~~~~~~#
			#~~~~~~~~#
			#~~~~~~~~#
			#~~~p~~~~#
			##########`, 5000,
			func(w *World) bool { return w.count(Plant) >= 8 && w.count(Water) >= 8 }},
		{"acid eats through stone", `
			aaaa
			aaaa
			####
			....`, 1000,
			func(w *World) bool { return w.count(Stone) < 4 }},
		{"glass holds acid", `
			GaaG
			GaaG
			GGGG`, 1000,
			func(w *World) bool { return w.count(Glass) == 8 && w.count(Acid) == 4 }},
		{"gunpowder goes off as a chain reaction", `
			f.............................
			gggggggggggggggggggggggggggggg
			gggggggggggggggggggggggggggggg`, 400,
			func(w *World) bool { return w.count(Gunpowder) == 0 }},
		{"a blast cracks stone", `
			ffffffff
			gggggggg
			gggggggg
			########`, 400,
			func(w *World) bool { return w.count(Stone) < 8 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for seed := range uint64(10) {
				w := parse(t, seed, tt.drawing)
				w.steps(tt.ticks)
				if !tt.check(w) {
					t.Fatalf("failed with seed %d: %v", seed, histogram(w))
				}
			}
		})
	}
}

func TestFireSpreadsAlongABeam(t *testing.T) {
	for seed := range uint64(20) {
		w := New(60, 20, seed)
		w.Brush(5, 10, 55, 10, 1, Wood)
		w.Brush(5, 10, 5, 10, 1, Fire) // light one end
		w.steps(6000)
		if left := w.count(Wood); left != 0 {
			t.Fatalf("seed %d: fire died with %d cells of wood left", seed, left)
		}
	}
}

func TestWaterPutsOutWoodButNotOil(t *testing.T) {
	w := parse(t, 1, `
		#~~#
		#ww#
		####`)
	w.ignite(1, 1)
	w.ignite(2, 1)
	w.Step()
	if w.At(1, 1).Burning() || w.At(2, 1).Burning() {
		t.Error("wood is still burning under water")
	}

	w = parse(t, 1, `
		#..#
		#oo#
		#~~#
		####`)
	w.ignite(1, 1)
	w.ignite(2, 1)
	w.Step()
	if !slices.ContainsFunc(w.cells, Cell.Burning) {
		t.Error("oil went out on top of water")
	}
}

func TestSteamCondensesBackIntoWater(t *testing.T) {
	w := New(10, 10, 4)
	for x := range 10 {
		w.Set(x, 5, Steam)
	}
	w.steps(800)
	if got := w.count(Water); got != 10 {
		t.Fatalf("%d cells of water from 10 of steam", got)
	}
}

func TestSameSeedSameWorld(t *testing.T) {
	run := func(seed uint64) []Cell {
		w := soup(80, 60, seed)
		w.steps(300)
		return w.cells
	}
	if !slices.Equal(run(9), run(9)) {
		t.Error("two runs with the same seed differ")
	}
	if slices.Equal(run(9), run(10)) {
		t.Error("two runs with different seeds are identical")
	}
}

func TestBrush(t *testing.T) {
	t.Run("drags leave no gaps", func(t *testing.T) {
		w := New(50, 50, 1)
		w.Brush(2, 3, 47, 30, 0, Stone)
		for x := 2; x <= 47; x++ {
			found := false
			for y := range 50 {
				found = found || w.At(x, y).Kind == Stone
			}
			if !found {
				t.Fatalf("gap in the line at column %d", x)
			}
		}
	})
	t.Run("only fills empty space", func(t *testing.T) {
		w := New(9, 9, 1)
		w.Set(4, 4, Wood)
		w.Brush(4, 4, 4, 4, 3, Stone)
		if got := w.At(4, 4).Kind; got != Wood {
			t.Fatalf("wood was overwritten with %v", got)
		}
	})
	t.Run("erases everything", func(t *testing.T) {
		w := New(9, 9, 1)
		w.Brush(4, 4, 4, 4, 9, Stone)
		w.Brush(4, 4, 4, 4, 9, Empty)
		if w.Count() != 0 {
			t.Fatalf("%d cells left", w.Count())
		}
	})
	t.Run("fire lights what it touches", func(t *testing.T) {
		w := New(9, 9, 1)
		w.Set(4, 4, Wood)
		w.Brush(4, 4, 4, 4, 1, Fire)
		if !w.At(4, 4).Burning() {
			t.Fatal("wood isn't burning")
		}
	})
	t.Run("ignores the area outside the world", func(t *testing.T) {
		w := New(9, 9, 1)
		for k := range NumKinds {
			w.Brush(-20, -20, 30, 30, 6, k)
		}
	})
}

func TestEveryMaterialIsNamed(t *testing.T) {
	seen := map[string]bool{}
	for k := range NumKinds {
		if k.String() == "" || seen[k.String()] {
			t.Errorf("kind %d has a missing or duplicate name %q", k, k)
		}
		seen[k.String()] = true
	}
}

// soup is a world of random noise, which puts every pair of materials in contact.
func soup(width, height int, seed uint64) *World {
	w := New(width, height, seed)
	rng := rand.New(rand.NewPCG(seed, 1))
	for y := range height {
		for x := range width {
			if rng.IntN(2) == 0 {
				w.Set(x, y, Kind(rng.IntN(int(NumKinds))))
			}
		}
	}
	return w
}

func TestSoupSurvives(t *testing.T) {
	for seed := range uint64(10) {
		soup(64, 64, seed).steps(1000)
	}
}

func histogram(w *World) map[string]int {
	h := map[string]int{}
	for _, c := range w.cells {
		h[c.Kind.String()]++
	}
	return h
}

func BenchmarkStep(b *testing.B) {
	for _, n := range []int{1_000, 10_000, 50_000} {
		b.Run(fmt.Sprintf("%d_grains", n), func(b *testing.B) {
			w := New(320, 180, 1)
			for _, i := range w.rng.Perm(len(w.cells))[:n] {
				w.Set(i%w.W, i/w.W, [2]Kind{Sand, Water}[i%2])
			}
			w.steps(200)
			b.ResetTimer()
			for range b.N {
				w.Step()
			}
		})
	}
	b.Run("soup", func(b *testing.B) {
		w := soup(320, 180, 1)
		for range b.N {
			w.Step()
		}
	})
}
