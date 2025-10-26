# Super Mario Go

[![CI](https://github.com/vgartg/Super-Mario-Go/actions/workflows/ci.yml/badge.svg)](https://github.com/vgartg/Super-Mario-Go/actions/workflows/ci.yml)
![Go](https://img.shields.io/badge/Go-1.27-00ADD8)
![Ebitengine](https://img.shields.io/badge/Ebitengine-2.10-orange)

A remake of the NES platformer in Go, with three extra worlds and an endless mode

**[Play in the browser](https://vgartg.github.io/Super-Mario-Go/)**

| | | |
|---|---|---|
| ![Title](docs/screenshots/title.png) | ![1-1](docs/screenshots/world1.png) | ![Bowser](docs/screenshots/bowser.png) |
| Title screen | World 1-1 | Bowser on the bridge in 1-4 |
| ![Desert](docs/screenshots/desert.png) | ![Snow](docs/screenshots/snow.png) | ![Forest](docs/screenshots/forest.png) |
| Fire goombas in the desert, 9-1 | Ice and snow, 10-1 | A piranha in the forest, 11-1 |

## Run

You need Go 1.27 or newer

```
go run ./cmd/game
```

On Linux Ebitengine also wants a C compiler and a few headers. For Debian and Ubuntu:

```
sudo apt install gcc libasound2-dev libgl1-mesa-dev libxcursor-dev libxi-dev libxinerama-dev libxrandr-dev libxxf86vm-dev
```

To get a single binary with everything inside:

```
go build -o mario ./cmd/game
```

Flags:

- `-start 9-1` jumps straight to a stage
- `-levels levels` reads levels from a folder instead of the built-in ones
- `-mute` turns the sound off

The picture fills the whole window: a 16:9 screen shows more of the level to the left and right than the original did. F11 switches to fullscreen

Progress, settings and the endless top ten are kept in `save/save.json` next to where you start the game

## Browser version

`web/build.sh` compiles the game to WebAssembly and puts the page into `dist/web`. Any static server will do:

```
web/build.sh
python3 -m http.server -d dist/web
```

GitHub Actions publishes it to Pages on every push to `main`. Progress is kept in the browser's local storage, and `?start=9-1` in the address opens a stage right away

## Controls

| Action | Keyboard | Gamepad |
|---|---|---|
| Walk | Arrows or A / D | D-pad or left stick |
| Jump, swim | Space, Up, W, Z or K | A |
| Run, throw fireballs | Shift, X or J | B or X |
| Crouch, enter a pipe | Down or S | Down |
| Climb a vine | Up or W | Up |
| Pause, confirm | Enter | Start |
| Back | Esc | Back |
| Fullscreen | F11 | |

Mario runs on his own while an arrow is held, so two keys are enough for a running jump. Many keyboards can't report Shift, Right and Space together. Turn AUTO RUN off in Settings to run only with Shift. Keys can be changed there too

Phones and tablets get on-screen buttons in the browser version, both in portrait and in landscape. A thumb between A and B presses both

## What is inside

- [x] Worlds 1-8, four stages each. Blocks, enemies, pipes and secrets stand where they stood in the original
- [x] Warp zones in 1-2 and 4-2, bonus rooms, vines to the clouds, hidden blocks, castles that repeat after a wrong turn, fireworks at the flag
- [x] World 9 desert, world 10 snow, world 11 forest, cave, sky and the last castle
- [x] Endless Run: a random road that gets harder and changes scenery every 130 tiles
- [x] Small, super and fire Mario, star, 1-up
- [x] Double jump feather, shield, coin magnet
- [x] Goombas, koopas, piranhas, Lakitu, hammer bros, bloopers, Bowser
- [x] Fire goomba, ice koopa, boo, flying fish and a goomba with a crown that takes three stomps
- [x] Moving and vanishing platforms, springs, ice, wind, keys and doors, checkpoints
- [x] Drawn sprites and synthesized sound and music, nothing is taken from the ROM
- [x] Saves, volume, key bindings, gamepads

## Adding a level

Levels are drawn as text in `levels/ascii` and compiled to JSON:

```
name: 9-1
time: 400

area: 0
biome: desert
tileset: desert
music: wild
at: 2 12
map:
.................
......B?B........
.................
#################
entities:
goomba 14 12
flag 190 12
```

The map is 15 rows high, the snippet above is cut. `at` is where Mario starts, entities are `type x y [options]` in tiles counted from the top left corner

| Char | Tile | Char | Tile |
|---|---|---|---|
| `#` | ground | `X` | hard block |
| `B` | brick | `?` | coin block |
| `M` | power-up block | `*` | brick with a star |
| `C` | brick with many coins | `1` | brick with a 1-up |
| `h` | hidden 1-up | `o` | coin |
| `I` | ice | `^` | spikes |
| `~` `L` | lava | `w` `W` | water |
| `D` `d` | locked door | `S` | cloud |

The full list is in `internal/level/tiles.go`

1. Edit or add `levels/ascii/world_X_Y.txt`
2. Compile it with `go run ./tools/levelc`
3. Try it with `go run ./cmd/game -levels levels -start X-Y`
4. Run `go test ./internal/bot`, a bot will try to finish every level and tell you where it got stuck

For a whole new world raise `Worlds` in `internal/save` and give it a name in `internal/game`

## Structure

```
cmd/game            entry point
internal/engine     window loop, input, camera, tile physics
internal/entities   Mario, enemies, items, the world itself
internal/level      level format and ASCII parser
internal/endless    road generator
internal/audio      mixer, synth, tunes
internal/assets     generated sprites and sounds
internal/ui         HUD and menus
internal/game       screens and the flow between them
internal/save       progress on disk
internal/bot        level solver used in tests
levels              maps, ASCII and JSON
web                 page and build script for the browser
tools               sprite, sound and level generators
```

Sprites live in `tools/art` as text too. `go run ./tools` redraws the sheets and renders the sounds

## Tests

```
go test ./...
```

They cover movement, blocks, enemies, menus and saves, and go through every pipe, vine and warp. The bot plays all 44 stages at two screen widths and a dozen endless roads. After changing 1-1 or the way Mario moves, run `go run ./tools/demo` to record the title screen demo again

## License

MIT, see [LICENSE](LICENSE)

This is a fan project made for fun. Mario and the related characters belong to Nintendo
