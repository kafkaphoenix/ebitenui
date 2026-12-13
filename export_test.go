package ebitenui

import (
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

// What the external tests reach inside the package.

func (x *UI) KeyboardWindow() *widget.Window { return x.keyboardWindow }

// SetColorMode has the UI read the system's color mode from f.
func (x *UI) SetColorMode(f func() ebiten.ColorMode) { x.colorMode = f }

// WindowCount is the number of windows open in the UI.
func (x *UI) WindowCount() int { return len(x.windows) }

// WindowsKept is the number of windows the UI keeps a record of.
func (x *UI) WindowsKept() int { return len(x.opened) }
