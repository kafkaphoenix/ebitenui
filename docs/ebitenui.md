# Ebitenui

`ebitenui`, the root package, has `UI`: a complete interface. It holds the widgets, the windows and the theme, reads the player's input, keeps the focus and draws. What goes into it is in [Widget](widget.md).

```go
root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
root.AddChild(playButton)
ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme(), KeyFocus: true, ManageCursor: true}

func (g *game) Update() error             { g.ui.Update(); return nil }
func (g *game) Draw(screen *ebiten.Image) { g.ui.Draw(screen) } // last, over the game's own drawing
```

Widgets act on the input and fire their events in the update, at the game's ticks, and only draw in the draw. So a game that draws only the frames showing something new, or that runs late and updates twice before a draw, misses nothing.

## Settings

A `UI` is a struct the game fills in. Only `Container` is needed.

| Field | What it does |
|---|---|
| `Container` | The root container, as big as the screen |
| `PrimaryTheme`, `DarkTheme`, `LightTheme` | The look of the widgets (see [Themes](themes.md)) |
| `KeyFocus` | Takes the keyboard, the typed text and the gamepads. Off unless set, as a game with two interfaces gives them to one |
| `ManageCursor` | Sets the system's cursor to the shape the widgets wish. Off unless set, for the same reason |
| `GamepadFocus`, `DirectionKeysFocus` | Gamepads navigate; the arrow keys move the focus |
| `DisableDefaultFocus` | Tab and Shift+Tab move no focus |
| `Bindings`, `Stick`, `Devices`, `Device`, `CursorUpdater` | What it reads and how (see [Input](input.md)) |
| `BackHandler` | Called for a Back no widget, menu or window takes |
| `DeviceHandler`, `GamepadsHandler` | Called as the player switches device, and as a gamepad connects or disconnects |
| `OnScreenKeyboard` | Opens for a gamepad's Activate on a focused text input |
| `TextCache` | Draws each text once into an image, then as that image: faster for texts that rarely change |
| `ScreenTransform` | Makes the pointer work on an interface drawn scaled or moved, such as a pixel-art one drawn small and enlarged |
| `PreRenderHook`, `PostRenderHook` | Draw something of the game's under or over the container, between the windows below it and those above |

The game may let the player change these, such as in a settings menu. Unset, each has a default:

| Field | Default | What it sets |
|---|---|---|
| `DoubleClick` | 500 ms, 4 pixels, 24 for taps | How close in time and place two clicks make a double click. An interval of 0 makes none |
| `Repeat` | After 0.4 s, every 0.08 s | How a direction, PageUp, PageDown or a press on a slider's track repeats while held |
| `Wheel` | A speed of 1 | How far the wheel and a touchpad scroll |
| `Drag` | 8 pixels | How far a press moves before it drags, and how content flung by a drag slows |
| `Stick` | Half its travel | How far a stick is pushed to point a way (see [Input](input.md#sticks)) |

A game with double clicks of its own, such as on a world it draws under the interface, pairs them by the same settings with `DoubleClickSettings.Pairs`.

## Focus and navigation

The focus is on one widget at a time, which acts on the keys it understands: a slider on Left and Right, a list on Up and Down.

- **Tab and Shift+Tab** move it on and back, round, by each widget's `TabOrder` and then in the order widgets are drawn: the windows under the container, the container, the windows over it. With a modal window shown, only it and those over it count.
- **A direction** moves it to the nearest widget that way: from a gamepad's D-pad and left stick with `GamepadFocus`, from the arrow keys with `DirectionKeysFocus`, except while typing. The focused widget comes first: only a direction it leaves moves the focus. Held, a direction repeats.
- **Views follow.** Each view holding the widget the focus moves to scrolls to show it. A direction reaches a widget scrolled out of a view only from inside that view.
- **Only the focus shows.** As keys or a gamepad navigate, the pointer's hover goes until the mouse moves.
- **It moves on by itself** from a widget disabled, hidden or taken out of the interface.

`ChangeFocus`, `SetFocusedWidget`, `ClearFocus` and `GetFocusedWidget` do the same from code, and `ActivateFocused` presses the focused widget. Demo: `focus`.

### Back

Back, Escape or a gamepad's B by default, goes to the first of these that takes it:

1. A widget that acts on it: an open list closes, a drag is put back, a search bar clears, a dialog chooses its `BackChoice`.
2. The open on-screen keyboard or context menu, which closes.
3. The newest dismissible toast showing, which goes.
4. The window holding the focus, which closes, if the player can close it (`Window.Closable`).
5. `BackHandler`.

## Windows and menus

| Method | What it does |
|---|---|
| `AddWindow` | Opens a window. It returns a function that closes it, as the window's `Close` does |
| `AddWindowQuietly` | The same; its second argument says whether open tooltips and drags close, as they do with `AddWindow` |
| `ThemeWindow` | Gives a window the interface's theme without opening it, to measure it and place it first |
| `IsWindowOpen`, `SortWindows` | Reports whether a window is open; orders the windows again after one's `DrawLayer` changed |
| `MoveWindowByKeys`, `MovingWindow` | Has the keys and gamepads move a window; gives the window they move, for a game's hints |
| `OpenContextMenu`, `CloseContextMenu` | Opens a widget's context menu below it, as a menu bar's buttons do; closes the one open |

What windows and menus do is in [Widget](widget.md#windows-and-popups).

## With the game

- **`Hovered`** tells whether the pointer is on one of the interface's widgets, so the game passes clicks to its world only when not. `widget.TakesPointerAt` tells it of one widget and a point: whether the widget, or one it holds, acts on the pointer or draws a box there.
- **`Typing`** tells whether the keys typed go to a text input, so the game keeps its own keys off meanwhile.
- **`Changed`** tells a game that draws only frames showing something new when widgets changed the picture by themselves, such as a caret blinking.
- **`Layout(width, height)`** lays the interface out without drawing it, so the game can place things by its widgets before the first frame.
- **`Input`** is what the interface made of the devices this frame (see [Input](input.md)). `Input().LastDevice()` is the device the player last used: the interface's prompts follow it, and with `DeviceHandler`, so do the game's own hints.

## Several interfaces

A game may have several, side by side or one over another. Each owns its theme, its settings, its input, its focus, its windows, its events and its text cache, so they share nothing but the devices.

- Give `KeyFocus` and `ManageCursor` to one of them at a time.
- Read the devices once and give them to each, so each sees every press:

```go
g.snapshot.Read(nil) // Ebitengine's devices
g.left.UpdateFrom(&g.snapshot)
g.right.UpdateFrom(&g.snapshot)
```

A widget moved into another interface takes that one's theme and input. Interfaces update one after another on the game's goroutine, not at once on several. Windows that stack and share the focus belong in one interface.

Demos: `demo`, `focus`, `touch`.

## Files

The tests of each file are in one of the same name, such as `ui_layout_test.go`.

| File | Contents |
|---|---|
| `ui.go` | `UI`: its settings, `Update` and `Draw` |
| `ui_state.go` | What its widgets share, made by `widget` (see [Architecture](architecture.md#what-a-ui-owns)) |
| `ui_layout.go` | `Layout`, and laying out what asked for it |
| `ui_theme.go` | The theme and the root container joining the interface; the system's color mode |
| `ui_focus.go` | The focus: who can take it, and where it moves |
| `ui_navigation.go` | Keys and gamepads into actions, and the actions no widget takes |
| `ui_window.go` | Windows: opened, updated, sorted and closed; tooltips and drags; input layers |
| `ui_window_keys.go` | Moving and resizing a window by keys and gamepads |
| `ui_context_menu.go` | Context menus |
