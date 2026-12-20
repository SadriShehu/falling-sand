# Falling Sand

[![CI](https://github.com/SadriShehu/falling-sand/actions/workflows/ci.yml/badge.svg)](https://github.com/SadriShehu/falling-sand/actions/workflows/ci.yml)

A falling-sand sandbox written in Go with [Ebitengine](https://ebitengine.org). Pour sand, flood a cabin, set fire to
the flood. Every pixel is a grain that falls, flows, burns or explodes according to a few local rules.

### [▶ Play it in your browser](https://sadrishehu.github.io/falling-sand/)

[![A burning cabin sets off the gunpowder inside it, lava boils a lake into steam, and burning oil spreads over the water](docs/demo.gif)](https://sadrishehu.github.io/falling-sand/)

## Run it locally

With Go 1.25 or newer:

```sh
go run github.com/sadrishehu/falling-sand/cmd/falling-sand@latest
```

## Controls

| Input | Action |
| --- | --- |
| Drag, or touch | Pour the selected material |
| Right-drag | Erase |
| Scroll, or <kbd>[</kbd> <kbd>]</kbd> | Resize the brush |
| <kbd>1</kbd> to <kbd>9</kbd>, <kbd>0</kbd>, <kbd>E</kbd> | Select a material or the eraser |
| <kbd>Space</kbd> | Pause |
| <kbd>.</kbd> | Advance one tick while paused |
| <kbd>C</kbd> | Clear everything |
| <kbd>R</kbd> | Bring back the opening scene |

## Materials

| Material | What it does |
| --- | --- |
| Sand | Piles up, sinks in water, and fuses into glass next to lava |
| Water | Finds its level, puts out fires, and boils into steam that later rains back down |
| Stone | Stays put, though acid and explosions get through it |
| Wood | Burns slowly and passes the fire along |
| Plant | Branches out through water, and burns fast |
| Oil | Floats on water and keeps burning there |
| Lava | Oozes, sets things alight, and cools into stone in water |
| Acid | Eats through almost anything except glass |
| Gunpowder | Explodes, and takes the rest of the pile with it |
| Fire | Lights whatever burns, then dies down into smoke |

Some things to try:

- Light the cabin in the opening scene. It is full of gunpowder.
- Pour oil on the lake, then drop some lava on it.
- Melt sand into a glass bowl and keep acid in it.

## How it works

The world is a 320 × 180 grid with one material per cell. Sixty times a second, each cell reacts with its neighbours and
then moves by swapping places with another cell. There is no physics engine. Sloping piles, level pools and chain
reactions all come out of those local rules.

A few details matter more than they look:

- **Rows are updated from the bottom up**, so a falling column moves together instead of tearing apart.
- **Each row is scanned in a random direction.** Always going left to right makes everything drift to one side.
- **Each cell remembers whether it has moved this tick.** Otherwise rising smoke would be picked up again by every row
  above it and jump to the top of the screen at once.
- **Diagonal moves check the corner**, so water can't leak through a diagonal wall one cell thick.
- **Movement only ever swaps cells**, so no grain is lost or duplicated by moving.

Drawing uploads the whole grid as a single texture. The glow is a second texture holding only the hot cells, shrunk and
stretched back out to blur it, then added on top.

On an Apple M2 Pro, one tick takes about 0.3 ms with 10,000 grains and about 1 ms with 50,000. Run `make bench` to
measure it on your machine.

### Layout

| Path | Contents |
| --- | --- |
| [`internal/sim`](internal/sim) | The simulation. Plain Go with no graphics, and reproducible from a seed |
| [`internal/game`](internal/game) | Rendering, input, the toolbar and the opening scene |
| [`cmd/falling-sand`](cmd/falling-sand) | Opens the window |
| [`web`](web) | The page that hosts the browser build |

### Adding a material

1. Add a `Kind` and a row in the `materials` table in [`material.go`](internal/sim/material.go). Density, flow and
   flammability are just numbers there.
2. Give it a colour in [`palette.go`](internal/game/palette.go).
3. Add it to `tools` in [`toolbar.go`](internal/game/toolbar.go). The toolbar is currently full, so narrow `toolW` to
   make room.
4. If it does something new, add a case to `react` in [`react.go`](internal/sim/react.go).

## Development

```sh
make run     # play
make test    # run the tests
make bench   # time the simulation
make serve   # build for the browser and serve it on http://localhost:8080
```

Every push to `main` runs the tests and publishes the browser build to GitHub Pages.

## License

[MIT](LICENSE)
