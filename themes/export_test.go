package themes

import "image/color"

// What the external tests reach inside the package.

var EntryImages = entryImages

// LinkBackgrounds returns what the basic dark and light themes' links are
// drawn on: their panel and a text area's field.
func LinkBackgrounds() (dark, light [2]color.Color) {
	d, l := darkPalette(), lightPalette()
	return [2]color.Color{d.panel, d.field.fill}, [2]color.Color{l.panel, l.field.fill}
}
