# Input

`input` turns what the devices do into what each interface makes of it: what was just pressed, where the pointer is, which command a key gives, which widget is on top.

```mermaid
flowchart LR
    devices["Devices: mouse, keyboard, gamepads, fingers"] -- "Read, once a frame" --> snapshot[Snapshot]
    snapshot -- Update --> state["State, one for each UI"]
    state -- "GetWidget().Input()" --> widgets
    state -- "ui.Input()" --> game[the game]
```

- A **`Snapshot`** is the devices in one frame. A `UI` reads one by itself; a game with several interfaces reads one and gives it to each (`UI.UpdateFrom`).
- A **`State`** is what one interface makes of it, compared with its own frame before: pressed, just pressed, let go, a finger's gesture. Each `UI` has its own, so two side by side each see every press once.

A widget reads its interface's `State`, never Ebitengine's functions. The `State` maps the pointer through `UI.ScreenTransform`, and without `UI.KeyFocus` the keys, the typed text and the gamepads read as untouched. A widget in no `UI` has a nil `State`, whose methods are safe to call: nothing is pressed.

## What a state tells

| About | Methods |
|---|---|
| The pointer | `CursorPosition`, `MouseButtonPressed`, `MouseButtonJustPressed`, `MouseButtonJustReleased`, `Hovered` |
| The wheel | `Wheel` in its own units, `ScrollDelta` in pixels |
| The keys | `KeyPressed`, `KeyJustPressed`, `AnyKeyPressed`, and `Chars` for the typed text |
| The gamepads | `GamepadButtonPressed`, `GamepadButtonJustPressed`, `GamepadAxis`; `Pads`, `PadConnected`, `PadDisconnected` |
| Commands | `CommandPressed`, `CommandJustPressed`, `CommandByKey`, `CommandByPad`, `CommandStick` |
| The fingers | `TouchCount`, `TouchCenter`, `TouchPan`, `TouchPinch`, `TouchGesture` |
| The device in hand | `LastDevice` |
| The screen | `Size`, the interface's; `WindowFocused`, whether the game's window has the focus |

Gamepads count when they have the standard layout, and all of them read as one: a button is held if any holds it, and an axis is where the gamepad pushing it furthest has it.

One finger is the pointer, with its left button held. A second finger makes the touch a gesture, which clicks nothing as it lifts. A game that takes a touch for a gesture of its own says so with `SetTouchGesture`.

## Commands and bindings

Widgets act on commands, not on keys. A `Command` is something the player does in an interface, such as Back, and the interface's `Bindings` say which keys, gamepad buttons and stick directions give each one. `UI.Bindings` sets them; unset, they are `DefaultBindings()`. The gamepads give commands only with `UI.GamepadFocus`.

| Command | Keys | Gamepad (Xbox names) |
|---|---|---|
| `CommandUp`, `CommandDown`, `CommandLeft`, `CommandRight` | The arrow keys | D-pad, left stick |
| `CommandPageUp`, `CommandPageDown` | PageUp, PageDown | |
| `CommandScrollUp`, `CommandScrollDown`, `CommandScrollLeft`, `CommandScrollRight` | | Right stick |
| `CommandFocusNext`, `CommandFocusPrevious` | Tab, Shift+Tab | |
| `CommandNextTab` | Ctrl+Tab, Ctrl+PageDown | RB |
| `CommandPreviousTab` | Ctrl+Shift+Tab, Ctrl+PageUp | LB |
| `CommandActivate` | | A |
| `CommandPress` | Enter, Space | |
| `CommandOpen` | Down, Up | |
| `CommandBack` | Escape | B |
| `CommandMenu` | The context-menu key, Shift+F10 | Menu |
| `CommandAddSortKey` | Shift | X |
| `CommandResize` | Ctrl | |
| `CommandTextLeft`, `CommandTextRight`, `CommandTextUp`, `CommandTextDown` | The arrow keys | |
| `CommandTextStart`, `CommandTextEnd` | Home, End | |
| `CommandTextBackspace`, `CommandTextDelete` | Backspace, Delete | |
| `CommandTextSubmit` | Enter, the number pad's Enter | |
| `CommandTextDeselect` | Escape | |
| `CommandTextSelect` | Shift | |

```go
bindings := input.DefaultBindings()
bindings[input.CommandBack] = []input.Binding{input.Key(ebiten.KeyBackspace), input.Pad(ebiten.StandardGamepadButtonRightRight)}
bindings[input.CommandMenu] = []input.Binding{input.Key(ebiten.KeyM).With(input.ModCtrl)}
ui.Bindings = &bindings
```

- **One key, several commands.** Enter presses a button and submits a text field. Only the widget holding the focus acts, on its own commands.
- **Combinations.** A binding's modifiers must be held, and more held do no harm, unless a longer combination on the same key is held too: Shift+Tab holds back Tab.
- **Rebinding.** The interface only reads its table, at each update. A game that lets the player rebind keeps its own bindings, saves them and checks them for clashes, then fills the table from them. `Command.String` gives each command a stable name to match them by, such as `focus_next`.
- **Typed text** is apart from the bindings: a text field takes the characters typed.

## Sticks

`UI.Stick` says what a gamepad's sticks do by how far they are pushed, from 0 to 1. A game may let the player change it, as a worn stick drifts off its middle.

| `StickSettings` | Default | Meaning |
|---|---|---|
| `Press` | 0.5 | Pushed this far, the stick points a way: its commands are held |
| `Release` | 0.33 | It points until it falls under this, so one resting near `Press` doesn't press again and again |
| `DeadZone` | 0.2 | Within this, a stick bound to scrolling scrolls nothing |
| `Scroll` | 12 | How many pixels it scrolls an update, pushed all the way |

## The device in hand

`LastDevice` is the kind of device the player last used, the keyboard and mouse or a gamepad, so what the game shows can follow it, as prompts do. A button going down or a stick pushed past `Press` makes it the gamepad. A key or a mouse button going down, the wheel, the pointer moving or the last gamepad disconnected makes it the keyboard and mouse. A key held changes nothing.

A game that follows the device itself, by its own bindings, gives it to the interface with `UI.Device`. The prompts and `UI.DeviceHandler` then follow the game's, and the interface needs no key focus for it.

## Input layers

Where widgets overlap, an input layer decides which one takes the pointer. A window, an open list or a scroll container's view adds a layer over what is under it, and a press there goes to the topmost.

`Layers` is an interface's stack of them, rebuilt each time it draws, from the bottom to the top. A widget adds its own in `SetupInputLayer(layers *input.Layers)`: `Add` puts a layer on top, and `Defer` adds one above all those being added, such as for a list that opens over everything. The simplest way is `Widget.ElevateLayer`, which gives a widget a layer of its own.

A `Layer` covers a rectangle (`RectFunc`), any shape (`ContainsFunc`) or the whole screen (`FullScreen`). It takes some kinds of events or all of them (`EventTypes`), and the others pass to the layers under it. What it takes reaches those too, unless it blocks them (`BlockLower`).

## The cursor

Widgets wish for a cursor shape with `SetCursorShape`, one of the `Cursor…` names, and each update starts over at the default. With `UI.ManageCursor`, the interface sets the system's cursor to it, or draws the image `SetCursorImage` gave for it. Without, `CursorShape` tells the game.

A `CursorUpdater` (`UI.CursorUpdater`) takes the mouse's place: it says where the pointer is, which of its buttons are pressed, and which image each shape has. It is how a gamepad moves a pointer of its own.

## Devices

`Devices` is where an interface reads its input from and composes its text with: Ebitengine's, unless `UI.Devices` gives others. A type embedding `input.Ebitengine` changes only what differs:

```go
// onePlayer reads the gamepad of one player alone.
type onePlayer struct {
	input.Ebitengine
	pad ebiten.GamepadID
}

func (p onePlayer) AppendGamepadIDs(ids []ebiten.GamepadID) []ebiten.GamepadID {
	return append(ids, p.pad)
}
```

A game's own input can read the same devices, including how far down a trigger is (`StandardGamepadButtonValue`). A test then plays both the game and its interface with one [`uitest.Devices`](uitest.md#the-devices).

## Files

| File | Contents |
|---|---|
| `devices.go` | `Devices` and `Ebitengine` |
| `state.go` | `Snapshot`, and `State`: what one interface makes of it |
| `bindings.go` | `Command`, `Binding`, `Bindings`, `DefaultBindings` |
| `stick.go` | `StickSettings` |
| `layer.go` | `Layer`, `Layers`, `Layerer` |
| `input.go` | `Device`, the cursor's shapes, `CursorUpdater` |
