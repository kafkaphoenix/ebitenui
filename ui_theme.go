package ebitenui

import (
	"github.com/hajimehoshi/ebiten/v2"
)

// followColorMode sets PrimaryTheme to DarkTheme or LightTheme by the
// system's color mode, read every half second, when either is set.
func (u *UI) followColorMode() {
	if u.DarkTheme == nil && u.LightTheme == nil {
		return
	}
	if u.modeIn > 0 {
		u.modeIn--
		return
	}
	u.modeIn = max(1, ebiten.TPS()/2) - 1
	mode := ebiten.SystemColorMode
	if u.colorMode != nil {
		mode = u.colorMode
	}
	th := u.LightTheme
	if th == nil || u.DarkTheme != nil && mode() == ebiten.ColorModeDark {
		th = u.DarkTheme
	}
	u.PrimaryTheme = th
}

// setTheme gives the container and the open windows a theme set since,
// or the container one set since, validating them with it: they are laid
// out again before they next draw, their sizes changed with it.
func (u *UI) setTheme() {
	if u.Container == nil || u.PrimaryTheme == u.previousTheme && u.Container == u.themed {
		return
	}
	u.state().SetTheme(u.Container.GetWidget(), u.PrimaryTheme)
	u.previousTheme, u.themed = u.PrimaryTheme, u.Container
	u.Container.Validate()
	u.Container.RequestRelayout()
	for _, w := range u.windows {
		u.state().SetTheme(w.GetContainer().GetWidget(), u.PrimaryTheme)
		w.GetContainer().Validate()
		w.RequestRelayout()
	}
	u.retheme = true
}
