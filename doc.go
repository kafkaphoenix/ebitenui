// Package ebitenui renders complete user interfaces in Ebitengine games. A UI
// holds a tree of widgets, of package widget, in the look of a theme:
//
//	ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme()}
//
// The game calls ui.Update in its Update and ui.Draw in its Draw, over what
// it draws itself. See docs/ebitenui.md, and docs/architecture.md for how
// the packages fit together.
package ebitenui
