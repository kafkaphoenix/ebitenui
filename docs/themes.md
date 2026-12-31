# Themes

`themes` has the built-in themes, a dark one and a light one, ready to use or to start your own from. What a theme is, and how a widget's own options go over it, is in [Widget](widget.md#looks).

```go
ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme()}
```

## The basic themes

| Function | Theme |
|---|---|
| `GetBasicDarkTheme()`, `GetBasicLightTheme()` | Square boxes with the theme's own borders |
| `GetBasicDarkThemeWith(opts...)`, `GetBasicLightThemeWith(opts...)` | The same, shaped by options |

They are one theme in two palettes, so every widget the one styles the other styles too. Text is in Go Regular at 20 pixels. Each call returns a new theme, yours to change.

Two options shape the boxes:

- `Rounded(radius)` rounds their corners. Small parts, such as a slider's handle or a check box, are rounded less, so the corners fit.
- `Borders(width)` draws every border that wide, or none with 0. Boxes without a border stay so.

## Your own theme

The simplest way is to start from a basic theme and change what you want:

```go
theme := themes.GetBasicDarkTheme()
theme.ButtonTheme.Image = &widget.ButtonImage{
	Idle:    image.NewNineSlice(buttonIdle, [3]int{8, 32, 8}, [3]int{8, 16, 8}),
	Hover:   image.NewNineSlice(buttonHover, [3]int{8, 32, 8}, [3]int{8, 16, 8}),
	Pressed: image.NewNineSlice(buttonPressed, [3]int{8, 32, 8}, [3]int{8, 16, 8}),
}
theme.CarouselTheme.PrevGraphic = &widget.GraphicImage{Idle: leftIcon}
theme.CarouselTheme.NextGraphic = &widget.GraphicImage{Idle: rightIcon}
ui := &ebitenui.UI{Container: root, PrimaryTheme: theme}
```

A theme can also be written from nothing, as a `&widget.Theme{...}` with the parts your interface uses. Change a theme before building the interface with it.

## Using themes

- **Switching**, such as from a settings menu: set `UI.PrimaryTheme` to a different theme. The interface takes it as it next updates or draws, laid out for it in that frame.
- **The system's light or dark mode**: give the UI both, `ui.DarkTheme` and `ui.LightTheme`. It sets its `PrimaryTheme` to the one for the mode, which it checks twice a second.
- **Windows** take the interface's theme unless they have their own.
- **One widget** can have a theme of its own with `GetWidget().SetTheme(theme)`. If it already shows, it takes it at once, with what it holds.
- **Two interfaces** side by side can have different themes.

Demo: `theming`.

## Files

| File | Contents |
|---|---|
| `theme_basic.go` | The basic theme, drawn in a palette |
| `theme_basic_dark.go`, `theme_basic_light.go` | The two palettes, and the functions that give them |
| `theme_base.go` | The font, and `ThemeOpt`: `Rounded` and `Borders` |
