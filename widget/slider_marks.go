package widget

import (
	img "image"
	"math"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
)

// SliderMark is a mark along a slider's track at Value, with Label shown
// beside the track, if any.
type SliderMark struct {
	Value int
	Label string
}

// markLabelGap is the room, in pixels, between a slider's track and its
// mark labels.
const markLabelGap = 2

// Marks shows marks along the slider's track, under its handle, where the
// handle shows their values, in the look's MarkImage, MarkWidth wide.
// Their labels, if any, show beside the track, in MarkLabelFace and
// MarkLabelColor: under a horizontal slider, each centered on its mark,
// the end ones reaching past the track's ends, and at a vertical one's
// end side, each level with its mark; the slider is taller or wider by
// their room.
func (o SliderOptions) Marks(marks ...SliderMark) SliderOpt {
	return func(s *Slider) {
		s.marks = slices.SortedFunc(slices.Values(marks), func(a, b SliderMark) int { return a.Value - b.Value })
	}
}

// SnapToMarks keeps the slider on its marks: dragged, it shows and takes
// the mark nearest the pointer; its keys, a press on its track and the
// wheel move it to the next mark that way. A value the game sets stays as
// set until then.
func (o SliderOptions) SnapToMarks() SliderOpt {
	return func(s *Slider) { s.snap = true }
}

// snapping reports whether the slider keeps to its marks.
func (s *Slider) snapping() bool { return s.snap && len(s.marks) > 0 }

// nearestMark is the value of the mark nearest v, the lower of two as near.
func (s *Slider) nearestMark(v int) int {
	i, _ := slices.BinarySearchFunc(s.marks, v, func(m SliderMark, v int) int { return m.Value - v })
	switch {
	case i == len(s.marks):
		return s.marks[i-1].Value
	case i > 0 && v-s.marks[i-1].Value <= s.marks[i].Value-v:
		return s.marks[i-1].Value
	default:
		return s.marks[i].Value
	}
}

// nextMark is the value of the next mark from v the way way goes, toward
// larger values when positive, or v at the last mark that way.
func (s *Slider) nextMark(v, way int) int {
	if way > 0 {
		for _, m := range s.marks {
			if m.Value > v {
				return m.Value
			}
		}
		return v
	}
	for _, m := range slices.Backward(s.marks) {
		if m.Value < v {
			return m.Value
		}
	}
	return v
}

// createMarkLabels makes a text for each labeled mark, under the slider.
func (s *Slider) createMarkLabels() {
	s.ticks = make([]img.Rectangle, len(s.marks))
	s.markLabels = make([]*Text, len(s.marks))
	for i, m := range s.marks {
		if m.Label != "" {
			s.markLabels[i] = NewText(TextOpts.TextLabel(m.Label))
			s.markLabels[i].GetWidget().setParent(s.widget)
		}
	}
}

// validateMarkLabels gives the labels their look, centered on their marks
// along the track, and keeps the room they take beside it: the tallest's
// height under a horizontal slider, the widest's width at a vertical
// one's side, with the gap.
func (s *Slider) validateMarkLabels() {
	s.labelRoom = 0
	position := &TextPositioning{HTextPosition: TextPositionCenter, VTextPosition: TextPositionStart}
	if *s.computedParams.Orientation == DirectionVertical {
		position = &TextPositioning{HTextPosition: TextPositionStart, VTextPosition: TextPositionCenter}
	}
	for _, l := range s.markLabels {
		if l == nil {
			continue
		}
		l.SetFace(s.computedParams.MarkLabelFace)
		l.SetColor(s.computedParams.MarkLabelColor)
		l.Validate()
		l.SetPosition(position)
		w, h := l.PreferredSize()
		if *s.computedParams.Orientation == DirectionVertical {
			s.labelRoom = max(s.labelRoom, w+markLabelGap)
		} else {
			s.labelRoom = max(s.labelRoom, h+markLabelGap)
		}
	}
}

// trackRect is the slider's rect less its mark labels' room: where its
// track and handle show.
func (s *Slider) trackRect() img.Rectangle {
	r := s.widget.Rect
	if *s.computedParams.Orientation == DirectionVertical {
		r.Max.X -= s.labelRoom
	} else {
		r.Max.Y -= s.labelRoom
	}
	return r
}

// along returns where along the slider's axis the handle's middle is when
// it shows v, its length and the track's handleLength and trackLength.
func (s *Slider) along(v int, handleLength, trackLength float64) int {
	start := math.Floor(handleLength / 2)
	end := start + math.Ceil(trackLength-handleLength)
	i := s.currentToInternal(v)
	at := int(math.Round(start*(1-i) + end*i))
	r, p := s.trackRect(), s.computedParams.TrackPadding
	if *s.computedParams.Orientation == DirectionVertical {
		return r.Min.Y + p.Top + at
	}
	return r.Min.X + p.Left + at
}

// drawMarks draws each mark across the track where the handle shows its
// value, and its label beside the track.
func (s *Slider) drawMarks(screen *ebiten.Image, handleLength, trackLength float64) {
	r, p := s.trackRect(), s.computedParams.TrackPadding
	w := *s.computedParams.MarkWidth
	vertical := *s.computedParams.Orientation == DirectionVertical
	for i, m := range s.marks {
		c := s.along(m.Value, handleLength, trackLength)
		tick := img.Rect(c-w/2, r.Min.Y+p.Top, c-w/2+w, r.Max.Y-p.Bottom)
		if vertical {
			tick = img.Rect(r.Min.X+p.Left, c-w/2, r.Max.X-p.Right, c-w/2+w)
		}
		s.ticks[i] = tick
		if n := s.computedParams.MarkImage; n != nil {
			drawAt(screen, n, tick)
		}
		l := s.markLabels[i]
		if l == nil {
			continue
		}
		lw, lh := l.PreferredSize()
		at := img.Rect(c-lw/2, r.Max.Y+markLabelGap, c-lw/2+lw, r.Max.Y+markLabelGap+lh)
		if vertical {
			at = img.Rect(r.Max.X+markLabelGap, c-lh/2, r.Max.X+markLabelGap+lw, c-lh/2+lh)
		}
		l.SetLocation(at)
		l.Render(screen)
	}
}
