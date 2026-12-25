//go:build gpu

package gputest_test

import (
	"image"
	"image/color"
	"runtime"
	"runtime/debug"
	"strings"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/internal/gputest"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// A cached text too tall for the cache's pages draws on a texture of its
// own; grown past it, it takes another, and emptied, it gives each back:
// the GPU's image memory as before it drew on them. A collection gives back
// the images other tests left, so they go first, and none runs while it
// measures.
func TestText_OwnTexturesGivenBack(t *testing.T) {
	defer debug.SetGCPercent(debug.SetGCPercent(-1))
	runtime.GC()
	face := text.Face(uitest.Face(13))
	txt := widget.NewText(widget.TextOpts.TextFace(&face), widget.TextOpts.TextColor(color.White))
	root := widget.NewContainer()
	root.AddChild(txt)
	ui := &ebitenui.UI{Container: root, TextCache: true}
	memory := func(label string) (used int64) {
		gputest.Frame(func(screen *ebiten.Image) {
			var d ebiten.DebugInfo
			ebiten.ReadDebugInfo(&d) // after the frame before
			used = d.TotalGPUImageMemoryUsageInBytes
			txt.Label = label
			w, h := txt.PreferredSize()
			txt.SetLocation(image.Rect(0, 0, w, h))
			ui.Update()
			ui.Draw(screen)
		})
		return used
	}
	// Over a page's 256 px; past twice that.
	tall, taller := strings.Repeat("line\n", 20), strings.Repeat("line\n", 60)
	memory(tall) // its glyphs cached
	memory("")
	before := memory(tall)
	memory(taller)
	memory("")
	if after := memory(""); after != before {
		t.Errorf("image memory %d bytes, %d before the text drew on textures of its own", after, before)
	}
}
