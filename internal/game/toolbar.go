package game

import (
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/sadrishehu/falling-sand/internal/sim"
)

// button is a clickable area of the toolbar with a keyboard shortcut.
type button struct {
	x, y, w, h float64
	label      string
	hint       string // the shortcut as shown to the player
	key        ebiten.Key
	tool       sim.Kind // the material it selects, if isTool
	isTool     bool
	press      func(*Game)
}

func (b button) contains(x, y float64) bool {
	return x >= b.x && x < b.x+b.w && y >= b.y && y < b.y+b.h
}

// tools are the materials the player can paint with, in toolbar order.
var tools = []struct {
	kind sim.Kind
	hint string
	key  ebiten.Key
}{
	{sim.Sand, "1", ebiten.KeyDigit1},
	{sim.Water, "2", ebiten.KeyDigit2},
	{sim.Stone, "3", ebiten.KeyDigit3},
	{sim.Wood, "4", ebiten.KeyDigit4},
	{sim.Plant, "5", ebiten.KeyDigit5},
	{sim.Oil, "6", ebiten.KeyDigit6},
	{sim.Lava, "7", ebiten.KeyDigit7},
	{sim.Acid, "8", ebiten.KeyDigit8},
	{sim.Gunpowder, "9", ebiten.KeyDigit9},
	{sim.Fire, "0", ebiten.KeyDigit0},
	{sim.Empty, "E", ebiten.KeyE},
}

const (
	toolW   = 62.0
	actionW = 56.0
)

func newToolbar() []button {
	var bar []button
	x := 8.0
	add := func(b button, w float64) {
		b.x, b.y, b.w, b.h = x, viewH, w, barH
		bar = append(bar, b)
		x += w
	}

	for _, t := range tools {
		label := t.kind.String()
		if t.kind == sim.Empty {
			label = "Eraser"
		}
		add(button{
			label: label, hint: t.hint, key: t.key, tool: t.kind, isTool: true,
			press: func(g *Game) { g.tool = t.kind },
		}, toolW)
	}

	x += 8
	add(button{label: "Pause", hint: "Space", key: ebiten.KeySpace,
		press: func(g *Game) { g.paused = !g.paused }}, actionW)
	add(button{label: "Clear", hint: "C", key: ebiten.KeyC,
		press: func(g *Game) { g.world.Clear() }}, actionW)
	add(button{label: "Reset", hint: "R", key: ebiten.KeyR,
		press: (*Game).reset}, actionW)
	return bar
}
