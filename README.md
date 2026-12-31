<div align="center">
  <a href="https://ebitenui.github.io/">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="_media/ebitenui-logo-dark.svg">
      <img alt="ebitenui-logo" src="_media/ebitenui-logo-light.svg" height="128">
    </picture>
  </a>
  <h1>Ebiten UI</h1>

[![Release](https://img.shields.io/github/v/release/ebitenui/ebitenui?style=for-the-badge&logo=github&labelColor=%23202e3bff&color=%235a7d93ff%20)](https://github.com/ebitenui/ebitenui/releases)
[![License](https://img.shields.io/github/license/ebitenui/ebitenui?style=for-the-badge&logo=github&labelColor=%23202e3bff&color=%235a7d93ff%20)](https://opensource.org/licenses/MIT)
[![Github](https://img.shields.io/badge/code-5a7d93ff?style=for-the-badge&logo=github&label=github&labelColor=%23202e3bff&color=%235a7d93ff)](https://github.com/ebitenui/ebitenui)
[![Docs](https://img.shields.io/badge/ebitenui.github.io-5a7d93ff?style=for-the-badge&logo=go&logoColor=white&label=docs&labelColor=%23202e3bff&color=%235a7d93ff)](https://ebitenui.github.io)
[![Docs](https://img.shields.io/badge/godoc-5a7d93ff?style=for-the-badge&logo=go&logoColor=white&label=docs&labelColor=%23202e3bff&color=%235a7d93ff)](https://pkg.go.dev/github.com/ebitenui/ebitenui)
[![Discord](https://img.shields.io/discord/958140778931175424?style=for-the-badge&labelColor=%23202e3bff&color=%235a7d93ff%20&label=Discord&logo=discord&logoColor=white)](https://discord.gg/ujEeeHgptU)
[![Subreddit](https://img.shields.io/reddit/subreddit-subscribers/birdmtndev?style=for-the-badge&logo=reddit&logoColor=white&label=r%2Fbirdmtndev&labelColor=%23202e3bff&color=%235a7d93ff&cacheSeconds=120)](https://www.reddit.com/r/birdmtndev)
</div>
<br>

**A user interface engine and widget library for [Ebitengine](https://ebitengine.org/)**

**>> Note: This library is separate from [Ebitengine](https://ebitengine.org/). Please reach out to the linked Discord server for questions or suggestions**

Ebiten UI is an extension to Ebitengine that provides the ability to render a complete user interface,
with widgets such as buttons, lists, combo boxes, and so on. It uses the [retained mode] model.
All graphics used by Ebiten UI can be fully customized, so you can really make your UI your own.

Documentation on how to use and extend Ebiten UI is available at [ebitenui.github.io](https://ebitenui.github.io).

Every widget, what it is for, its main options and the demo that shows it: [docs/widgets.md](docs/widgets.md).

How the library works, for changing it or making widgets of your own: [docs/architecture.md](docs/architecture.md).

![Screenshots](_media/ebitenui.gif)

Quick Start
------
Ebiten UI is written in Go 1.27, which is available at [https://go.dev/](https://go.dev/).

A UI is a tree of widgets under a root container, updated in the game's `Update` and drawn in its `Draw`:

```go
package main

import (
	"log"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

type game struct{ ui *ebitenui.UI }

func (g *game) Update() error              { g.ui.Update(); return nil } // the UI takes its input
func (g *game) Draw(screen *ebiten.Image)  { g.ui.Draw(screen) }         // last, over the game's own drawing
func (g *game) Layout(w, h int) (int, int) { return w, h }

func main() {
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewAnchorLayout()))
	root.AddChild(widget.NewText(widget.TextOpts.TextLabel("Hello World!")))
	ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme()}
	if err := ebiten.RunGame(&game{ui: ui}); err != nil {
		log.Fatal(err)
	}
}
```

There are Ebiten UI examples in the `_examples/` folder, a module of its own that uses the library beside it, so what only the examples need stays out of the library's go.mod.

They run from the `_examples` folder:
* Ebiten UI complete demo: `go run ./demo`
* Ebiten UI widget: `go run ./widget_demos/<folder_name>`

The examples can also be tested as WASM by running the following commands in the `_examples` folder and opening your browser to [http://localhost:6262](http://localhost:6262):
* Ebiten UI complete demo: `go run github.com/hajimehoshi/wasmserve@latest -http=:6262 ./demo`
* Ebiten UI widget: `go run github.com/hajimehoshi/wasmserve@latest -http=:6262 ./widget_demos/<folder_name>`

Testing
------
Package `uitest` plays a user on an interface in tests: it stands in for the mouse, the keyboard, the gamepads, the touch screen, the window's focus and a cursor updater (`Pointer`), and runs the interface frame by frame, so a test presses where a player would. Each interface's input is its own, so a new one starts as a new window does, nothing held, hovered or just let go; give it `KeyFocus` for it to take the keys and the gamepads. `Face` gives tests Go Regular, the themes' font, at any size, its source parsed once.

The library's own tests are external packages (`package widget_test`); what they reach inside a package is in its `export_test.go`. Tests that read drawn pixels back need Ebitengine's game loop and a display: they sit in `internal/gputest`, which runs them inside the loop, built with the `gpu` tag (`go test -tags gpu ./internal/gputest/`). Among them, every widget has a case in `widget_cases_test.go`, idle and in use, whose frames allocate nothing unless the case allows some, saying why; an allowance is the most its frames allocate, the text cache on or off, so one left too high fails too. A widget without a case fails the table's coverage test.

```go
ui := &ebitenui.UI{Container: root, KeyFocus: true}
drv := uitest.New(t, 640, 480, ui)
drv.Frames(1)                        // laid out
drv.ClickIn(button.GetWidget().Rect) // pressed and released over two frames
drv.DoubleClick(image.Pt(40, 20))
drv.Wheel(0, -1)                     // a notch down, for a frame
drv.Type("hello")
drv.Key(ebiten.KeyEnter)
drv.Resize(320, 240)                 // a smaller window from the next frame
```

Development
------
The tools are pinned in `tools/go.mod`, a module of their own, and run through [Task](https://taskfile.dev):

* `go tool -modfile=tools/go.mod task --list` lists the tasks.
* `... task ci` runs what CI checks: lint, every test shuffled, the GPU tests, the examples vetted and built for the desktop and the browser, and the vulnerability scan; and the tests with the race detector, which CI leaves out, the library starting no goroutine. CI also checks the `go.mod` files are tidy, as `task tidy` leaves them.

CI lints every pull request and push; the tests run on every push to master, and on a pull request when it has the label `test` or when the Tests workflow is run by hand.

Used By
------
* [Roboden by quasilyte](https://quasilyte.itch.io/roboden)
* [BANKWAVE: Neon Networth by Frabjous Studios](https://bankwave.frabjousstudios.com/)
* [Networked Game by Nmorenor](https://nmorenor.com/)
* [Sinecord by quasilyte](https://quasilyte.itch.io/sinecord)
* [Cavebots by quasilyte](https://quasilyte.itch.io/cavebots)
* [NebuLeet by quasilyte](https://store.steampowered.com/app/3024370/NebuLeet)


Social Media
-------
* [Discord](https://discord.gg/ujEeeHgptU)
* [Reddit](https://www.reddit.com/r/birdmtndev/)


License
-------

Ebiten UI is licensed under the [MIT license](https://opensource.org/licenses/MIT).

Maintainers
-------
* Currently maintained by Mark Carpenter <mark@bird-mtn.dev>
* Originally written by Maik Schreiber <blizzy@blizzy.de>


Contributing
-------
Want to help develop Ebiten UI? Check out our [current issues](https://github.com/ebitenui/ebitenui/issues). Want to know the steps on how to start contributing, take a look at the [open source guide](https://opensource.guide/how-to-contribute/).
