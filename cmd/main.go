package main

import (
	"image/color"
	"log"
	"math/rand/v2"
	"sort"

	"github.com/hajimehoshi/ebiten/v2"
)

type Dot struct {
	x float64
	y float64
}

type Game struct {
	dots []Dot
	xT   float64
	yT   float64
}

func (g *Game) hasDotAt(x, y float64) bool {
	for _, dot := range g.dots {
		if dot.x == x && dot.y == y {
			return true
		}
	}
	return false
}

func (g *Game) Update() error {
	// sort dots by y descending so we process bottom-to-top
	sort.Slice(g.dots, func(i, j int) bool {
		return g.dots[i].y > g.dots[j].y
	})

	// randomly choose to try left or right first for each dot
	rng := rand.New(rand.NewPCG(0, 0))

	for i, dot := range g.dots {
		if dot.y >= 235 {
			continue
		}

		below := dot.y + 5

		// floor collision
		if below > 235 {
			g.dots[i].y = 235
			continue
		}

		// try straight down
		if g.canMoveTo(dot.x, below) {
			g.dots[i].y = below
			continue
		}

		left := dot.x - 5
		right := dot.x + 5

		leftOk := left >= 0 && g.canMoveTo(left, below)
		rightOk := right <= 315 && g.canMoveTo(right, below)

		// pick which diagonal to try first
		tryLeftFirst := rng.IntN(2) == 0

		if tryLeftFirst {
			if leftOk {
				g.dots[i].x = left
				g.dots[i].y = below
				continue
			}
			if rightOk {
				g.dots[i].x = right
				g.dots[i].y = below
				continue
			}
		} else {
			if rightOk {
				g.dots[i].x = right
				g.dots[i].y = below
				continue
			}
			if leftOk {
				g.dots[i].x = left
				g.dots[i].y = below
				continue
			}
		}
	}

	return nil
}

func (g *Game) canMoveTo(x, y float64) bool {
	if y > 235 {
		return false
	}
	return !g.hasDotAt(x, y)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return 320, 240
}

func (g *Game) Draw(screen *ebiten.Image) {
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		x, y := ebiten.CursorPosition()
		g.xT = float64(x)
		g.yT = float64(y)

		g.dots = append(g.dots, Dot{x: g.xT, y: g.yT})
	}

	for _, dot := range g.dots {
		d := ebiten.NewImage(5, 5)
		d.Fill(color.White)
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(dot.x, dot.y)
		screen.DrawImage(d, op)
	}
}

func main() {
	ebiten.SetWindowSize(640, 480)
	ebiten.SetWindowTitle("Falling Sand")
	if err := ebiten.RunGame(&Game{}); err != nil {
		log.Fatal(err)
	}
}
