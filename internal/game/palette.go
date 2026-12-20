package game

import (
	"image/color"

	"github.com/sadrishehu/falling-sand/internal/sim"
)

var background = color.RGBA{14, 15, 22, 255}

// look is how a material is drawn.
type look struct {
	color color.RGBA
	vary  int  // how far each grain's brightness may stray from color
	glows bool // whether it lights up its surroundings
}

var looks = [sim.NumKinds]look{
	sim.Empty:     {color: background},
	sim.Sand:      {color: color.RGBA{226, 190, 112, 255}, vary: 24},
	sim.Water:     {color: color.RGBA{48, 116, 214, 255}, vary: 8},
	sim.Stone:     {color: color.RGBA{112, 115, 126, 255}, vary: 14},
	sim.Wood:      {color: color.RGBA{124, 80, 48, 255}, vary: 16},
	sim.Plant:     {color: color.RGBA{70, 156, 66, 255}, vary: 34},
	sim.Oil:       {color: color.RGBA{112, 66, 98, 255}, vary: 8},
	sim.Lava:      {color: color.RGBA{244, 92, 24, 255}, vary: 22, glows: true},
	sim.Acid:      {color: color.RGBA{164, 232, 52, 255}, vary: 14},
	sim.Gunpowder: {color: color.RGBA{74, 76, 90, 255}, vary: 26},
	sim.Fire:      {color: color.RGBA{255, 150, 40, 255}, glows: true},
	sim.Smoke:     {color: color.RGBA{52, 53, 62, 255}, vary: 8},
	sim.Steam:     {color: color.RGBA{132, 148, 172, 255}, vary: 12},
	sim.Glass:     {color: color.RGBA{150, 200, 212, 255}, vary: 10},
}

// cellColor returns the colour of a cell and whether it gives off light.
func cellColor(c sim.Cell, tick int) (color.RGBA, bool) {
	l := looks[c.Kind]
	switch {
	case c.Kind == sim.Fire, c.Burning():
		// Flames run from pale yellow to deep red, shimmering as they go.
		heat := (int(c.Shade) + tick*9) % 256
		return color.RGBA{255, uint8(70 + heat*150/255), uint8(16 + heat*60/255), 255}, true
	case c.Kind == sim.Lava:
		// A slow triangle wave gives each grain its own pulse.
		wave := (int(c.Shade)*2 + tick*2) % 512
		if wave > 255 {
			wave = 511 - wave
		}
		return shift(l.color, l.vary*(wave*2-255)/255), true
	}
	return shift(l.color, l.vary*(int(c.Shade)*2-255)/255), l.glows
}

// shift brightens or darkens a colour.
func shift(c color.RGBA, by int) color.RGBA {
	add := func(v uint8) uint8 { return uint8(min(max(int(v)+by, 0), 255)) }
	return color.RGBA{add(c.R), add(c.G), add(c.B), c.A}
}
