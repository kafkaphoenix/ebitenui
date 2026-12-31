# How Ebiten UI works

How the library is organized: its packages, a frame from the devices to the screen, what each interface owns, and how it is tested. Each package has a page of its own.

## Packages

| Package | What it has | Page |
|---|---|---|
| `ebitenui` | `UI`, a complete interface: its frame, its windows, the focus and the navigation | [Ebitenui](ebitenui.md) |
| `widget` | `Widget`, what every widget is made of; the widgets, the layouts and the themes' type | [Widget](widget.md) |
| `input` | What the devices say each frame (`Snapshot`), what one interface makes of it (`State`), the input layers and the key bindings | [Input](input.md) |
| `event` | Typed events and the queue they fire into | [Event](event.md) |
| `image` | Nine-slices, clipping and masks | [Image](image.md) |
| `themes` | The built-in themes | [Themes](themes.md) |
| `uitest` | A player for tests: devices to set and a driver that runs frames | [Uitest](uitest.md) |

`ebitenui` uses `widget`, and `widget` uses `input`, `event` and `image`. Only `uitest`, tests and games use `ebitenui`.

The packages in `internal` are the library's own:

| Package | What it has |
|---|---|
| `internal/nav` | Finds the nearest rectangle in a direction, to move the focus and drags by the keys |
| `internal/uistate` | Hands `ebitenui` the state a UI's widgets share, which `widget` makes and doesn't export |
| `internal/browser` | The browser's own text input, for typing on the web and on a phone |
| `internal/gputest` | The tests that read pixels back, and the game loop they run in |
| `internal/widgetcatalog` | Every widget, built with only its required options, for the tests that check them all |

## A frame

The game calls `ui.Update` in its `Update` and `ui.Draw` in its `Draw`.

**Update**
1. The devices are read into a `Snapshot`, and the UI's `input.State` works out what changed for it: just pressed, let go, a finger's gesture.
2. A container or a theme set since the last frame joins the UI (`join`).
3. Keys and gamepads give the frame's actions by the UI's `Bindings`: a direction, Activate, Back.
4. The windows under the container update, the container, then the windows over it. Each widget updates those it holds, fires its events into the UI's queue and takes the actions it acts on.
5. The actions nobody took move the focus, activate the focused widget, close a menu, or call `BackHandler`.
6. The queue runs: the handlers of everything fired in the frame, in order, those they fire in turn too.

**Draw**
1. The input layers are set up, bottom to top: which widget takes the pointer at each point.
2. What asked for it is laid out: `SetLocation` from the top, then `PlaceChildren` through the views, and once more if placing asked again, such as for a text that wraps at its new width.
3. The windows under the container render, the container, the windows over it, then what was deferred to show on top (`Widget.DeferRender`), such as an open combo button's list.

## What a UI owns

What the widgets of one UI share, its events, input, layers, text cache and the layouts asked for, is one state, unexported in `widget` (`uiState`). `UI` puts it at the top of each of its trees, the container's and each window's, and a widget finds it through its parents. So two UIs keep apart, and a widget moved to another UI takes that one's.

`UI` is in another package, so it reaches the state through `internal/uistate`, and nothing of it shows in `widget`'s API.

A tree out of every UI, a closed window's or a page taken out, has no state: it reads no input and marks no change. It keeps the theme it had, for what is added to it meanwhile, and its events go to the UI it left.

Four events reach the UI itself: the focus, context menus, tooltips and drags fire on the widget and on each that holds it, up to the top of the tree, where the UI listens.

## Drawing without waste

An idle frame allocates nothing, and the table in `internal/gputest/widget_cases_test.go` checks it for every widget, idle and in use, with the text cache on and off. What allocates says why there, and an allowance higher than needed fails too, as does a widget without a case.

- `UI.TextCache` draws each text once into pages the UI's texts share, and then as one image.
- A scroll container clips its content to itself, and draws through images of its own only for a mask that isn't one opaque color.
- A hidden widget gives such images back, and so does a tree that leaves its UI.
- In a widget's struct, the fields every update reads come first: a tree of hundreds is read each frame.

## Tests

- A test plays as a player does, by [`uitest`](uitest.md): it presses where the widget is, and checks what the player would see or what the game is told.
- Tests are external packages (`package widget_test`). What they need from inside is in `export_test.go`, never in the library's code.
- Tests that read pixels back run in Ebitengine's loop and need a display. They are in `internal/gputest`, built with the tag `gpu`: `go test -tags gpu ./internal/gputest/`.
- Each public widget has an entry in `internal/widgetcatalog`, which the contract tests go through.
