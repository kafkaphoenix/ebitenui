//go:build gpu

package gputest_test

import (
	"bytes"
	"image"
	"image/color"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/internal/gputest"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// drawn is a piece of text text.Draw draws: s at (x, y) from the text's
// corner, tinted clr, color glyphs keeping their colors at clr's alpha; or
// as a silhouette, color glyphs too, all in clr.
type drawn struct {
	s          string
	x, y       float64
	clr        color.Color
	silhouette bool
}

// A text draws as text.Draw draws its pieces from its rect's corner: in
// its color, a color glyph keeping its colors at the text's alpha; with a
// shadow, drawn first at its offset as a silhouette in the shadow's color,
// color glyphs too; processing BBCode, each piece in its color, a link in
// the link's, idle or hovered. Its texts cached or not.
func TestText_DrawsAsTextDraw(t *testing.T) {
	d := &uitest.Devices{} // the pointer where the test puts it
	face := uitest.Face(13)
	src, err := text.NewGoTextFaceSource(bytes.NewReader(colorFont))
	if err != nil {
		t.Fatal(err)
	}
	colored := &text.GoTextFace{Source: src, Size: 24}
	ink := color.NRGBA{R: 140, G: 150, B: 170, A: 153}
	red := color.NRGBA{R: 255, A: 255}
	black := color.NRGBA{A: 255}
	links := widget.TextOpts.LinkColor(&widget.TextLinkColor{Idle: color.NRGBA{B: 255, A: 255}, Hover: color.NRGBA{G: 255, A: 255}})
	gold, _ := text.Measure("Gold", face, 0)
	for _, tc := range []struct {
		name   string
		label  string
		face   text.Face
		opts   []widget.TextOpt
		over   bool // the pointer over the text's first word
		pieces []drawn
	}{
		{"plain", "Harbor", face, nil, false, []drawn{{"Harbor", 0, 0, ink, false}}},
		{"shadowed", "Harbor", face, []widget.TextOpt{widget.TextOpts.Shadow(black, 2, 1)}, false,
			[]drawn{{"Harbor", 2, 1, black, true}, {"Harbor", 0, 0, ink, false}}},
		{"a color glyph", "\uE900", colored, nil, false, []drawn{{"\uE900", 0, 0, ink, false}}},
		{"a color glyph, shadowed", "\uE900", colored, []widget.TextOpt{widget.TextOpts.Shadow(black, 2, 2)}, false,
			[]drawn{{"\uE900", 2, 2, black, true}, {"\uE900", 0, 0, ink, false}}},
		{"BBCode, shadowed", "[color=#ff0000]Gold[/color] Silver", face,
			[]widget.TextOpt{widget.TextOpts.ProcessBBCode(true), widget.TextOpts.Shadow(black, 1, 1)}, false,
			[]drawn{{"Gold", 1, 1, black, true}, {" Silver", gold + 1, 1, black, true}, {"Gold", 0, 0, red, false}, {" Silver", gold, 0, ink, false}}},
		{"a link", "[link=a]Gold[/link] Silver", face, []widget.TextOpt{widget.TextOpts.ProcessBBCode(true), links}, false,
			[]drawn{{"Gold", 0, 0, color.NRGBA{B: 255, A: 255}, false}, {" Silver", gold, 0, ink, false}}},
		{"a link, hovered", "[link=a]Gold[/link] Silver", face, []widget.TextOpt{widget.TextOpts.ProcessBBCode(true), links}, true,
			[]drawn{{"Gold", 0, 0, color.NRGBA{G: 255, A: 255}, false}, {" Silver", gold, 0, ink, false}}},
	} {
		d.Cursor = image.Point{} // away
		if tc.over {
			d.Cursor = drawAt.Add(image.Pt(int(gold/2), 6))
		}
		for _, cached := range []bool{false, true} {
			got, want := textDrawn(d, tc.label, tc.face, ink, tc.opts, cached), drawnAsTextDraw(tc.face, tc.pieces)
			if bytes.Equal(want, make([]byte, len(want))) {
				t.Fatalf("%s: text.Draw drew nothing", tc.name)
			}
			if i := firstDiff(got, want); i >= 0 {
				p := i / 4
				t.Errorf("%s, cached %v: pixel (%d, %d) is %v, text.Draw's %v", tc.name, cached, p%drawW, p/drawW, got[4*p:4*p+4], want[4*p:4*p+4])
			}
		}
	}
}

// The texts are drawn at drawAt on images drawW by drawH.
const drawW, drawH = 200, 48

var drawAt = image.Pt(10, 6)

// textDrawn returns the pixels of a text of label, in face and ink, with
// opts, drawn by its UI on its second frame, its texts cached or not: the
// first lays it out, as its UI first draws.
func textDrawn(d *uitest.Devices, label string, face text.Face, ink color.Color, opts []widget.TextOpt, cached bool) []byte {
	txt := widget.NewText(append([]widget.TextOpt{widget.TextOpts.Text(label, face, ink)}, opts...)...)
	root := widget.NewContainer() // no layout: the text stays where it is put
	root.AddChild(txt)
	ui := &ebitenui.UI{Container: root, TextCache: cached, Devices: d}
	txt.SetLocation(image.Rectangle{Min: drawAt, Max: image.Pt(drawW, drawH)})
	pix := make([]byte, 4*drawW*drawH)
	gputest.Frame(func(*ebiten.Image) {
		dst := ebiten.NewImage(drawW, drawH)
		defer dst.Deallocate()
		for range 2 {
			dst.Clear()
			ui.Update()
			ui.Draw(dst)
		}
		dst.ReadPixels(pix)
	})
	return pix
}

// drawnAsTextDraw returns the pixels of pieces drawn by text.Draw in face,
// one after another, from drawAt.
func drawnAsTextDraw(face text.Face, pieces []drawn) []byte {
	pix := make([]byte, 4*drawW*drawH)
	gputest.Frame(func(*ebiten.Image) {
		dst := ebiten.NewImage(drawW, drawH)
		defer dst.Deallocate()
		plain := ebiten.NewImage(drawW, drawH) // a silhouette's piece, untinted
		defer plain.Deallocate()
		for _, p := range pieces {
			op := &text.DrawOptions{}
			op.GeoM.Translate(float64(drawAt.X)+p.x, float64(drawAt.Y)+p.y)
			if !p.silhouette {
				op.ColorScale.ScaleWithColor(p.clr)
				text.Draw(dst, p.s, face, op)
				continue
			}
			plain.Clear()
			text.Draw(plain, p.s, face, op)
			shade := &ebiten.DrawImageOptions{}
			shade.ColorScale.ScaleWithColor(p.clr)
			dst.DrawImage(plain, shade)
		}
		dst.ReadPixels(pix)
	})
	return pix
}

// firstDiff returns the index of the first byte in which a and b differ, -1
// for none.
func firstDiff(a, b []byte) int {
	for i := range a {
		if a[i] != b[i] {
			return i
		}
	}
	return -1
}
