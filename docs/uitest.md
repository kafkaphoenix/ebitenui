# Uitest

`uitest` plays the user in tests. A test clicks, types and presses gamepad buttons where a player would, then checks what the player would see or what the game is told, instead of firing widget events by hand.

```go
func TestPlay(t *testing.T) {
	menu := newMenu()
	ui := &ebitenui.UI{Container: menu.root, KeyFocus: true}
	drv := uitest.New(t, 640, 480, ui)
	drv.Frames(1)                           // laid out
	drv.ClickIn(menu.play.GetWidget().Rect) // pressed and released over two frames
	if !menu.started {
		t.Error("clicked Play: the game didn't start")
	}
}
```

## The driver

A `Driver` runs an interface on a screen of its own, an update and then a draw each frame, as a game's loop does. The draw lays the interface out, so after any frame a widget's `Rect` is where it shows.

| Method | What the player does |
|---|---|
| `Frames(n)` | Nothing, for `n` frames |
| `Click`, `ClickIn`, `DoubleClick` | Clicks at a point, in the middle of a rectangle, or twice |
| `Press`, `Release` | Presses the left button and keeps it down; lets go |
| `Drag(from, to, steps)` | Drags with the mouse, over that many frames |
| `Wheel(dx, dy)` | Turns the wheel, in notches; a negative `dy` turns it down |
| `Tap`, `Hold`, `Swipe` | Uses a finger: taps, holds it down, swipes |
| `Key`, `HoldKey` | Presses a key for one frame or several, with others held, such as Ctrl |
| `Type(s)` | Types text, all in one frame |
| `Button`, `Stick` | Presses a gamepad's buttons, pushes a stick; connects a gamepad if none is |
| `Resize(width, height)` | Resizes the game's window |

`New` drives one `UI` and gives it the driver's devices. `NewGame` drives a game's own loop, or several interfaces: its two functions run a frame's update and draw, and the test gives each `UI` the driver's devices.

Each interface has its own input, so a new one starts as a new window does: nothing held, hovered or just let go. Give it `KeyFocus` for it to take the keys and the gamepads.

## The devices

`Devices` is the mouse, the keyboard, the gamepads, the touch screen, the window's focus and the platform's text input, as fields a test may also set by hand between frames. Each update, it tells every reader the same: each `UI` given it, and a game's own input, which can read the same devices (see [Input](input.md#devices)).

The wheel and the typed text last for one update. A `Driver` clears them after each; a test that updates its `UI` by itself calls `AfterUpdate` once everything has read them.

`Pointer` stands in for a cursor updater (`UI.CursorUpdater`), such as a gamepad's virtual pointer. `Face` returns Go Regular, the themes' font, at any size, its source parsed once for all tests.

## Files

| File | Contents |
|---|---|
| `uitest.go` | `Devices`, `Pad` |
| `driver.go` | `Driver`: `New`, `NewGame` and what the player does |
| `pointer.go` | `Pointer` |
| `face.go` | `Face` |
