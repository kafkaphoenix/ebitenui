// Package uistate is how ebitenui.UI gets what the widget package makes for it
// alone, out of widget's API: as log gives log/slog its output through
// log/internal.
package uistate

// New makes what the widgets of one UI share. The widget package, which
// alone can, sets it; it returns any, as this package can't name widget's
// types.
var New func() any
