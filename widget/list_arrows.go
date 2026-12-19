package widget

import (
	"image/color"
	"math"

	"github.com/ebitenui/ebitenui/image"
)

// listArrowHeight is a list's arrows' height unless set (ArrowHeight).
const listArrowHeight = 20

// Arrows shows an arrow above the list's view and one under it, in place
// of its vertical scrollbar, while its entries don't all fit: each brings
// the next entry its way to the view's top, faded while there is none, so
// a few entries show at a time, as a game's notices paged one by one. The
// wheel, a drag, the keys and a gamepad scroll the entries as ever, and the
// arrows take no focus of their own. Their look is ArrowImage, ArrowColor
// and ArrowHeight, from the options or the theme, or else the scrollbar's
// handle and the entries' text color; ArrowGraphics puts icons of the
// game's in place of the arrows drawn.
func (o ListOptions) Arrows() ListOpt {
	return func(l *List) { l.arrows = true }
}

// ArrowImage sets the images of the arrows' buttons (Arrows).
func (o ListOptions) ArrowImage(i *ButtonImage) ListOpt {
	return func(l *List) { l.definedParams.ArrowImage = i }
}

// ArrowColor sets the color of the arrows the list draws (Arrows).
func (o ListOptions) ArrowColor(c color.Color) ListOpt {
	return func(l *List) { l.definedParams.ArrowColor = c }
}

// ArrowHeight sets the arrows' buttons' height, in pixels; 20 by default.
// The arrows drawn on them are half as tall, and three times as wide as
// that.
func (o ListOptions) ArrowHeight(h int) ListOpt {
	return func(l *List) { l.definedParams.ArrowHeight = &h }
}

// ArrowGraphics sets the arrows' icons, in place of the arrows the list
// draws: each with its Idle image, and its Disabled one for an arrow with
// no entry further its way.
func (o ListOptions) ArrowGraphics(up, down *GraphicImage) ListOpt {
	return func(l *List) { l.definedParams.UpGraphic, l.definedParams.DownGraphic = up, down }
}

// listArrowKey is what a list's own arrows are drawn for.
type listArrowKey struct {
	color  [4]uint32
	height int
}

// makeArrows makes the list's arrow buttons, once, hidden until the
// entries overflow (fitArrows). They take no focus: the list gives the
// focus order itself, or its entries' widgets, never its own parts.
func (l *List) makeArrows() {
	if l.arrowButtons[0] != nil {
		return
	}
	for i, up := range []bool{true, false} {
		b := NewButton(ButtonOpts.ClickedHandler(func(*ButtonClickedEventArgs) { l.step(up) }))
		b.GetWidget().SetVisibility(VisibilityNone)
		l.arrowButtons[i] = b
	}
}

// lookArrows gives the arrows the list's look: its arrow images and
// height, and the icons given or arrows drawn once for its color and
// height.
func (l *List) lookArrows() {
	p := l.computedParams
	h := *p.ArrowHeight
	k := listArrowKey{rgba(p.ArrowColor), h}
	if l.ownArrows[0] == nil || l.arrowsFor != k {
		w := 3 * h / 2
		l.ownArrows = [2]*GraphicImage{drawnArrow(arrowUp, w, h/2, p.ArrowColor), drawnArrow(arrowDown, w, h/2, p.ArrowColor)}
		l.arrowsFor = k
	}
	for i, icon := range []*GraphicImage{p.UpGraphic, p.DownGraphic} {
		if icon == nil {
			icon = l.ownArrows[i]
		}
		b := l.arrowButtons[i]
		b.definedParams.Image, b.definedParams.GraphicImage = p.ArrowImage, icon
		b.GetWidget().MinHeight = h
		b.Validate()
	}
}

// arrowLook fills in the arrows' look the options and the theme left out:
// the scrollbar's handle, or nothing drawn, the entries' text color, or
// white, and 20 pixels. The images a button needs, Idle and Pressed, are
// filled in, Pressed as Hover or Idle; a button shows Idle for the others
// left out, faded while disabled.
func (p *ListParams) arrowLook() {
	var look ButtonImage
	switch {
	case p.ArrowImage != nil:
		look = *p.ArrowImage
	case p.Slider != nil && p.Slider.HandleImage != nil:
		look = *p.Slider.HandleImage
	}
	look.Idle = first(look.Idle, image.NewNineSliceColor(color.Transparent))
	look.Pressed = first(look.Pressed, look.Hover, look.Idle)
	p.ArrowImage = &look
	if p.ArrowColor == nil {
		p.ArrowColor = color.White
		if p.EntryColor != nil && p.EntryColor.Unselected != nil {
			p.ArrowColor = p.EntryColor.Unselected
		}
	}
	if p.ArrowHeight == nil {
		p.ArrowHeight = new(listArrowHeight)
	}
}

// fitArrows shows the arrows while the entries overflow the view, hiding
// them once they fit in it with the room the arrows would leave, and fades
// the one with no entry further its way.
func (l *List) fitArrows() {
	if !l.arrows || l.pane == nil {
		return
	}
	v := l.view()
	if v.ViewRect().Empty() {
		return // not laid out yet
	}
	_, span := v.scrollSpan()
	room := 0 // what the arrows shown take from the view
	if l.arrowsShown {
		room = l.arrowButtons[0].GetWidget().Rect.Dy() + l.arrowButtons[1].GetWidget().Rect.Dy()
	}
	over := span > room
	if over != l.arrowsShown {
		l.arrowsShown = over
		shown, rows := VisibilityNone, []bool{true}
		if over {
			shown, rows = VisibilityShow, []bool{false, true, false}
		}
		for _, a := range l.arrowButtons {
			a.GetWidget().SetVisibility(shown)
		}
		GridLayoutOpts.Stretch([]bool{true}, rows)(l.grid) // the hidden arrows leave the grid: the view's row is the first
		l.container.RequestRelayout()
	}
	l.arrowButtons[0].GetWidget().Disabled = v.ScrollTop <= 0
	l.arrowButtons[1].GetWidget().Disabled = v.ScrollTop >= 1
}

// step brings the next entry up or down to the view's top: down, the one
// after the entry at the top; up, the entry at the top if the view cuts
// it, or else the one before. The view goes no further than its ends.
func (l *List) step(up bool) {
	v := l.view()
	_, span := v.scrollSpan()
	n := len(l.entries)
	if span <= 0 || n == 0 {
		return
	}
	at := int(math.Round(v.ScrollTop * float64(span))) // the pixels scrolled, as the view rounds them
	i := max(0, l.rows.entryAt(l.rows.widget.Rect.Min.Y+at))
	top, _ := l.rows.rowSpan(i)
	to := top
	switch {
	case up && top >= at && i > 0:
		to, _ = l.rows.rowSpan(i - 1)
	case !up && i+1 < n:
		to, _ = l.rows.rowSpan(i + 1)
	case !up:
		to = span
	}
	l.setScrollTop(min(1, max(0, float64(to)/float64(span))))
	v.GetWidget().markChanged()
}
