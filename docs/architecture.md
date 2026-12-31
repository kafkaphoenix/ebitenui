# How Ebiten UI works

For who changes the library, or makes widgets of their own for it. What each widget does and its options are in [widgets.md](widgets.md).

## Packages

| Package | What it has |
|---|---|
| `ebitenui` | `UI`, a complete interface: its frame, its windows, the focus and the navigation |
| `widget` | `Widget`, what every widget is made of; the widgets, the layouts and the themes' type |
| `input` | What the devices say each frame (`Snapshot`), what one UI makes of it (`State`), the input layers and the key bindings |
| `event` | Typed events and the queue they fire into |
| `image` | Nine-slices and the buffers widgets draw through |
| `themes` | The built-in themes |
| `uitest` | A player for tests: devices to set and a driver that runs frames |
| `internal/…` | What several packages share (`nav`, `uistate`), a browser's text input (`browser`), the tests' (`gputest`, `widgetcatalog`) |

`ebitenui` uses `widget`, and `widget` uses `input`, `event` and `image`; only `uitest`, tests and games use `ebitenui`.

In the root, each subject of `UI` has a file, and its tests a file of the same name: `ui_layout.go` and `ui_layout_test.go`.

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
2. What asked for it is laid out: `SetLocation` from the top, then `PlaceChildren` through the views, and once more if placing asked again, as a text that wraps at its new width does.
3. The windows under the container render, the container, the windows over it, then what was deferred to show on top (`Widget.DeferRender`), as an open combo button's list.

Handlers run after every widget has updated, so one may add, remove or replace widgets freely. What a handler changes is laid out in the same frame's draw.

## What a UI owns

What the widgets of one UI share, its events, input, layers, text cache and the layouts asked for, is one state, unexported in `widget` (`uiState`). `UI` puts it at the top of each of its trees, the container's and each window's, and a widget finds it through its parents. So two UIs keep apart, and a widget moved to another UI takes that one's.

`UI` is in another package, so it reaches the state through `internal/uistate`, and nothing of it shows in `widget`'s API.

A tree out of every UI, a closed window's or a page taken out, has no state: it reads no input and marks no change. It keeps the theme it had, for what is added to it meanwhile.

## Looks

A widget's look is a `Params` struct, as `ButtonParams`. Each has the widget's own (`definedParams`, from its options), the theme's, and the one it draws with (`computedParams`): its own where set, else the theme's. They are worked out in `Validate`, called as the widget joins a validated container, as its UI starts, and as the theme changes. `Validate` panics when a look it can't draw without is given by neither.

What no theme can give, a window's contents or a combo button's label function, is an argument of the constructor.

## Layout

A `Layouter` gives a container's preferred size from its widgets' and places them. `PreferredSize` walks the tree each time it is asked, so nothing is kept that could go stale.

A widget whose size changes calls `GetWidget().RelayoutTree()`, as the library's do by themselves: its whole tree is laid out before it next draws, once however many asked. A frame where nothing asks lays out nothing.

## Input

A widget reads its UI's input by `GetWidget().Input()`, never Ebitengine directly: the UI maps the pointer through `ScreenTransform`, and withholds the keys without `KeyFocus`.

An **input layer** decides who takes the pointer where widgets overlap. A window, an open list or a scroll container's view adds one over what is under it, and a press reaches only the top one at its point. `Widget.ElevateLayer` gives a widget one of its own.

The **focus** is on one `Focuser` at a time. A widget offers itself, or those it holds, in `GetFocusers`.

## Events

`event.Event[T]` is held by value and fires a `*T` into the UI's queue; with no handler it does nothing and allocates nothing. The four events the UI acts on, the focus, context menus, tooltips and drags, fire on the widget and on each that holds it, up to the UI.

An event tells of a change once, whether the player or the game made it, and not of a value set to what it was.

## Widgets of your own

The `own_widgets` demo has one of each kind.

**Made of widgets**: embed a `*widget.Container`, or another widget, in a type of yours. It is a widget at once, laid out, drawn, themed and focused as its container is. It is the way to give a game's settings row or inventory slot one constructor instead of the same options again and again.

**Drawn by itself**: a type with a `Widget` of its own and these methods.

| Method | What it does |
|---|---|
| `GetWidget` | Returns its `Widget`, always the same |
| `PreferredSize` | Its size, no less than its `Widget`'s `MinWidth` and `MinHeight`; when it changes, call `RelayoutTree` |
| `SetLocation` | Sets `GetWidget().Rect`; if that changed, a widget with children lays them out again before it draws |
| `Validate` | Takes its look from its options and `GetWidget().GetTheme()`, which may be nil |
| `Render` | Calls `GetWidget().Render`, then draws in `Rect` |
| `Update` | Calls `GetWidget().Update`, which fires its events; without it, no clicks and no tooltips |

To take the focus it implements `Focuser` too. To place widgets inside itself it implements `ChildPlacer`; those widgets belong in a container it embeds or holds, which puts them in its tree.

It keeps what the library's widgets keep, which `widget/contract_test.go` checks for each of them:
- its methods can be called before the first frame;
- disabled or hidden, it takes no input;
- it tells of a change once;
- it prefers no less than its `MinWidth` and `MinHeight`;
- once settled, it asks for no layout.

## Drawing without waste

An idle frame allocates nothing, and the table in `internal/gputest/widget_cases_test.go` checks it for every widget and state. What allocates says why there, and an allowance higher than needed fails too.

- `UI.TextCache` draws each text once into pages the UI's texts share, and then as one image.
- A scroll container clips its content to itself, and draws through images of its own only for a mask that isn't one opaque color.
- A hidden widget gives such images back, and so does a tree that leaves its UI.
- In a widget's struct, the fields every update reads come first: a tree of hundreds is read each frame.

## Tests

- A test plays as a player does, by `uitest`: it presses where the widget is, and checks what the player would see or what the game is told.
- Tests are external packages. What they need from inside is in `export_test.go`, never in the library's code.
- Tests that read pixels back run in Ebitengine's loop, in `internal/gputest`, built with the tag `gpu`.
- Each public widget has an entry in `internal/widgetcatalog`, which the contract tests go through.
