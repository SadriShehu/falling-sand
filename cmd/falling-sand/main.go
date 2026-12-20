// Command falling-sand is an interactive falling-sand sandbox.
package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/sadrishehu/falling-sand/internal/game"
)

func main() {
	ebiten.SetWindowSize(game.Width, game.Height)
	ebiten.SetWindowTitle("Falling Sand")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	if err := ebiten.RunGame(game.New()); err != nil {
		log.Fatal(err)
	}
}
