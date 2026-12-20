package game

import (
	"bytes"
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/gofont/gomedium"

	"github.com/sadrishehu/falling-sand/internal/sim"
)

var (
	barColor    = color.RGBA{24, 26, 36, 255}
	activeColor = color.RGBA{48, 52, 70, 255}
	textColor   = color.RGBA{226, 229, 238, 255}
	mutedColor  = color.RGBA{136, 142, 162, 255}
)

// view holds what is needed to turn the world into pixels. The whole world goes
// to the GPU as one texture, so drawing costs the same however full it is.
type view struct {
	pixels, light       []byte // RGBA
	pixelsImg, lightImg *ebiten.Image
	blurs               []*ebiten.Image // lightImg at ever lower resolutions
	font                *text.GoTextFaceSource
	grains              int
}

func newView() *view {
	font, err := text.NewGoTextFaceSource(bytes.NewReader(gomedium.TTF))
	if err != nil {
		panic(err) // the font is compiled in, so this can't depend on the machine
	}
	v := &view{
		pixels:    make([]byte, worldW*worldH*4),
		light:     make([]byte, worldW*worldH*4),
		pixelsImg: ebiten.NewImage(worldW, worldH),
		lightImg:  ebiten.NewImage(worldW, worldH),
		font:      font,
	}
	for _, div := range []int{4, 10} {
		v.blurs = append(v.blurs, ebiten.NewImage(worldW/div, worldH/div))
	}
	return v
}

// Draw implements ebiten.Game.
func (g *Game) Draw(screen *ebiten.Image) {
	g.drawWorld(screen)
	g.drawCursor(screen)
	g.drawToolbar(screen)
	if !g.painted {
		g.text(screen, "Drag to pour, right-drag to erase, scroll to resize the brush",
			viewW/2, 14, 14, text.AlignCenter, textColor)
	}
}

func (g *Game) drawWorld(screen *ebiten.Image) {
	v := g.view
	v.grains = 0
	for i, c := range g.world.Cells() {
		clr, glows := cellColor(c, g.tick)
		put(v.pixels, i, clr)
		if !glows {
			clr = color.RGBA{}
		}
		put(v.light, i, clr)
		if c.Kind != sim.Empty {
			v.grains++
		}
	}
	v.pixelsImg.WritePixels(v.pixels)
	v.lightImg.WritePixels(v.light)

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(cellSize*g.scale, cellSize*g.scale)
	screen.DrawImage(v.pixelsImg, op)

	// Shrinking the light and stretching it back out with linear filtering is a
	// cheap blur. Adding that on top makes hot things glow.
	for _, blur := range v.blurs {
		size := blur.Bounds().Size()
		stretch(blur, v.lightImg, float64(size.X), float64(size.Y), ebiten.BlendCopy, 1)
		stretch(screen, blur, viewW*g.scale, viewH*g.scale, ebiten.BlendLighter, 0.45)
	}
}

// stretch draws src smoothly scaled to w by h pixels in the corner of dst.
func stretch(dst, src *ebiten.Image, w, h float64, blend ebiten.Blend, strength float32) {
	size := src.Bounds().Size()
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear, Blend: blend}
	op.GeoM.Scale(w/float64(size.X), h/float64(size.Y))
	op.ColorScale.Scale(strength, strength, strength, strength)
	dst.DrawImage(src, op)
}

func (g *Game) drawCursor(screen *ebiten.Image) {
	p := g.pointer
	if p.touch || p.x < 0 || p.x >= viewW || p.y < 0 || p.y >= viewH {
		return
	}
	r := (float64(g.brush) + 0.5) * cellSize
	vector.StrokeCircle(screen, float32(p.x*g.scale), float32(p.y*g.scale), float32(r*g.scale),
		float32(g.scale), mutedColor, true)
}

func (g *Game) drawToolbar(screen *ebiten.Image) {
	g.rect(screen, 0, viewH, Width, barH, barColor)
	for _, b := range g.buttons {
		active := b.isTool && b.tool == g.tool || b.label == "Pause" && g.paused
		if active {
			g.rect(screen, b.x+2, b.y+6, b.w-4, b.h-12, activeColor)
		}
		mid := b.x + b.w/2
		clr := mutedColor
		if active {
			clr = textColor
		}
		if !b.isTool {
			g.text(screen, b.label, mid, b.y+18, 13, text.AlignCenter, textColor)
			g.text(screen, b.hint, mid, b.y+42, 11, text.AlignCenter, mutedColor)
			continue
		}
		g.rect(screen, mid-11, b.y+12, 22, 22, looks[b.tool].color)
		if b.tool == sim.Empty {
			g.outline(screen, mid-11, b.y+12, 22, 22, mutedColor)
		}
		g.text(screen, b.hint, mid-17, b.y+11, 10, text.AlignCenter, mutedColor)
		g.text(screen, b.label, mid, b.y+41, 11, text.AlignCenter, clr)
	}

	const right = Width - 14
	g.text(screen, fmt.Sprintf("Brush %d", g.brush*2+1), right, viewH+12, 11, text.AlignEnd, textColor)
	g.text(screen, fmt.Sprintf("%d grains", g.view.grains), right, viewH+28, 11, text.AlignEnd, mutedColor)
	g.text(screen, fmt.Sprintf("%.0f fps", ebiten.ActualFPS()), right, viewH+44, 11, text.AlignEnd, mutedColor)
}

// The helpers below take layout units and scale them to screen pixels.

func (g *Game) rect(dst *ebiten.Image, x, y, w, h float64, clr color.Color) {
	s := g.scale
	vector.FillRect(dst, float32(x*s), float32(y*s), float32(w*s), float32(h*s), clr, false)
}

func (g *Game) outline(dst *ebiten.Image, x, y, w, h float64, clr color.Color) {
	s := g.scale
	vector.StrokeRect(dst, float32(x*s), float32(y*s), float32(w*s), float32(h*s), float32(s), clr, false)
}

func (g *Game) text(dst *ebiten.Image, str string, x, y, size float64, align text.Align, clr color.Color) {
	op := &text.DrawOptions{}
	op.GeoM.Translate(x*g.scale, y*g.scale)
	op.ColorScale.ScaleWithColor(clr)
	op.PrimaryAlign = align
	text.Draw(dst, str, &text.GoTextFace{Source: g.view.font, Size: size * g.scale}, op)
}

func put(pixels []byte, i int, c color.RGBA) {
	p := pixels[i*4 : i*4+4 : i*4+4]
	p[0], p[1], p[2], p[3] = c.R, c.G, c.B, c.A
}
