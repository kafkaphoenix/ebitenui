package widget

import (
	img "image"
	"image/color"
	"math"
	"strings"
	"time"

	"github.com/ebitenui/ebitenui/event"
	eimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/input"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// PromptParams are a prompt's look: its key cap's fill, the key or
// button's name in it in CapFace and CapTextColor, the text after it in
// TextFace and TextColor, the room between them, the ring a hold fills
// around the cap, RingWidth wide, in RingColor, and a Background behind
// all, Padding around them, none by default: a prompt over the world
// shows no box, one in a menu or a hint bar may. With RingRoom, a prompt
// without a hold keeps the ring's room around its cap too, so a column or
// a bar of prompts, some holding, lines up.
type PromptParams struct {
	Background   *eimage.NineSlice
	Padding      *Insets
	CapColor     color.Color
	CapFace      *text.Face
	CapTextColor color.Color
	TextFace     *text.Face
	TextColor    color.Color
	Spacing      *int
	RingColor    color.Color
	RingWidth    *int
	RingRoom     *bool
}

func (p *PromptParams) over(base *PromptParams) *PromptParams {
	return overlay(p, base, func(m, p *PromptParams) {
		m.CapColor, m.CapFace, m.CapTextColor = first(p.CapColor, m.CapColor), first(p.CapFace, m.CapFace), first(p.CapTextColor, m.CapTextColor)
		m.TextFace, m.TextColor, m.Spacing = first(p.TextFace, m.TextFace), first(p.TextColor, m.TextColor), first(p.Spacing, m.Spacing)
		m.RingColor, m.RingWidth = first(p.RingColor, m.RingColor), first(p.RingWidth, m.RingWidth)
		m.RingRoom = first(p.RingRoom, m.RingRoom)
		m.Background, m.Padding = first(p.Background, m.Background), first(p.Padding, m.Padding)
	})
}

// PromptActivatedEventArgs tell of a prompt's key or button pressed, or
// held for its hold, and on which device.
type PromptActivatedEventArgs struct {
	Prompt *Prompt
	Device input.Device
}

// Prompt shows an input and what it does, as games show over the world:
// "[F] Pay respects", a cap with the key's or the gamepad button's name in
// it before a text, on no background. Given both, it shows the one of the
// device the player last used, in the room the wider takes. It tells of
// its input going down (ActivatedEvent), or with Hold, of it held for the
// hold, a ring filling around the cap meanwhile; a press begun before the
// prompt showed tells nothing. Hidden or disabled, it takes nothing. Its
// caps are drawn once for its look.
type Prompt struct {
	definedParams  PromptParams
	computedParams PromptParams

	// ActivatedEvent tells of the prompt's input pressed, or held for its
	// hold, with PromptActivatedEventArgs.
	ActivatedEvent *event.Event

	label         string
	key           ebiten.Key
	keyName       string // "" for no key
	button        ebiten.StandardGamepadButton
	buttonName    string // "" for no button
	hold          time.Duration
	held          int  // updates the input has been held
	activated     bool // told of, until let go
	device        input.Device
	widgetOpts    []WidgetOpt
	init          *MultiOnce
	widget        *Widget
	capText, text *Text
	caps          [2]*ebiten.Image // each device's cap
	capsFor       promptCapsKey    // what the caps were drawn for
	capSize       [2]img.Point
	capSlot       img.Point // the room the wider cap takes
	slot          img.Point // the cap's room with the ring's
	capRect       img.Rectangle
	ring          arcDraw // a hold's ring
}

// promptCapsKey is what a prompt's caps are drawn from.
type promptCapsKey struct {
	key, button string
	face        *text.Face
	fill        [4]uint32
}

type PromptOpt func(p *Prompt)

type PromptOptions struct{}

var PromptOpts PromptOptions

// NewPrompt makes a prompt from opts.
func NewPrompt(opts ...PromptOpt) *Prompt {
	p := &Prompt{ActivatedEvent: &event.Event{}, init: &MultiOnce{}}
	p.init.Append(p.createWidget)
	for _, o := range opts {
		o(p)
	}
	return p
}

// Text sets what the input does, shown after the cap.
func (o PromptOptions) Text(label string) PromptOpt {
	return func(p *Prompt) { p.label = label }
}

// Key sets the keyboard's key, shown in the cap by name, or by its own
// name, as "F" or "Space", without one.
func (o PromptOptions) Key(k ebiten.Key, name string) PromptOpt {
	return func(p *Prompt) {
		if name == "" {
			name = strings.TrimPrefix(k.String(), "Digit")
		}
		p.key, p.keyName = k, name
	}
}

// Button sets the gamepad's button, shown in the cap by name, as the
// gamepad's layout calls it: "A", "X", "△".
func (o PromptOptions) Button(b ebiten.StandardGamepadButton, name string) PromptOpt {
	return func(p *Prompt) { p.button, p.buttonName = b, name }
}

// Hold has the player hold the input for d to confirm, a ring filling
// around the cap meanwhile; let go early, it starts over.
func (o PromptOptions) Hold(d time.Duration) PromptOpt {
	return func(p *Prompt) { p.hold = d }
}

// Params sets the prompt's look over its theme's PromptTheme.
func (o PromptOptions) Params(params *PromptParams) PromptOpt {
	return func(p *Prompt) { p.definedParams = *params }
}

// ActivatedHandler is told as the prompt's input is pressed, or held for
// its hold.
func (o PromptOptions) ActivatedHandler(f func(args *PromptActivatedEventArgs)) PromptOpt {
	return func(p *Prompt) {
		p.ActivatedEvent.AddHandler(func(args any) {
			if a, ok := args.(*PromptActivatedEventArgs); ok {
				f(a)
			}
		})
	}
}

func (o PromptOptions) WidgetOpts(opts ...WidgetOpt) PromptOpt {
	return func(p *Prompt) { p.widgetOpts = append(p.widgetOpts, opts...) }
}

func (p *Prompt) GetWidget() *Widget {
	p.init.Do()
	return p.widget
}

// HoldProgress is how far the input has been held, from 0 to 1 once held
// for the hold; 0 without one.
func (p *Prompt) HoldProgress() float64 {
	n := updatesIn(p.hold)
	if p.hold <= 0 || n == 0 {
		return 0
	}
	return min(1, float64(p.held)/float64(n))
}

// Validate takes the prompt's look, its PromptParams over its theme's over
// defaults: a white cap, a black name, white text and ring, in the theme's
// face and text color; it draws its caps when what they show changed.
func (p *Prompt) Validate() {
	p.init.Do()
	var themed *PromptParams
	defaults := &PromptParams{CapColor: color.White, CapTextColor: color.Black, TextColor: color.White, RingColor: color.White,
		Spacing: new(8), RingWidth: new(3), Padding: &Insets{}}
	if theme := p.widget.GetTheme(); theme != nil {
		defaults.CapFace, defaults.TextFace, defaults.TextColor = theme.DefaultFace, theme.DefaultFace, theme.DefaultTextColor
		themed = theme.PromptTheme
	}
	p.computedParams = *p.definedParams.over(themed.over(defaults))
	c := &p.computedParams
	p.capText.SetFace(c.CapFace)
	p.capText.SetColor(c.CapTextColor)
	p.capText.Validate()
	p.text.SetFace(c.TextFace)
	p.text.SetColor(c.TextColor)
	p.text.Validate()
	p.drawCaps()
	p.slot = p.capSlot
	if p.hold > 0 || c.RingRoom != nil && *c.RingRoom { // the ring's room around
		e := 2 * (*c.RingWidth + 2)
		p.slot = p.slot.Add(img.Pt(e, e))
	}
	p.place()
}

// drawCaps draws each device's cap once for what it shows: a key's a box
// with round corners, at least as wide as tall, a button's round, wider
// for a longer name.
func (p *Prompt) drawCaps() {
	c := &p.computedParams
	k := promptCapsKey{key: p.keyName, button: p.buttonName, face: c.CapFace, fill: rgba(c.CapColor)}
	if k == p.capsFor && (p.caps[0] != nil || p.caps[1] != nil) {
		return
	}
	p.capsFor = k
	m := (*c.CapFace).Metrics()
	const pad = 5
	h := int(math.Ceil(m.HAscent+m.HDescent)) + 2*pad
	p.capSlot = img.Point{}
	for d, name := range [2]string{p.keyName, p.buttonName} {
		if p.caps[d] != nil {
			p.caps[d].Deallocate()
			p.caps[d] = nil
		}
		if name == "" {
			continue
		}
		nw, _ := text.Measure(name, *c.CapFace, 0)
		w := max(h, int(math.Ceil(nw))+2*pad)
		r := float32(h) / 5 // a key's corners
		if input.Device(d) == input.DeviceGamepad {
			r = float32(h) / 2 // a button's round
		}
		p.caps[d] = ebiten.NewImage(w, h)
		var path vector.Path
		outline(&path, 0, 0, float32(w), float32(h), r, 1)
		op := &vector.DrawPathOptions{AntiAlias: true}
		op.ColorScale.ScaleWithColor(c.CapColor)
		vector.FillPath(p.caps[d], &path, &vector.FillOptions{}, op)
		p.capSize[d] = img.Pt(w, h)
		p.capSlot = img.Pt(max(p.capSlot.X, w), h)
	}
}

// shows is the device whose cap the prompt shows: the one last used when
// it has both a key and a button, else the one it has.
func (p *Prompt) shows(last input.Device) input.Device {
	switch {
	case p.keyName != "" && p.buttonName != "":
		return last
	case p.buttonName != "":
		return input.DeviceGamepad
	default:
		return input.DeviceKeyboardMouse
	}
}

func (p *Prompt) PreferredSize() (int, int) {
	p.init.Do()
	tw, th := p.text.PreferredSize()
	pad := p.computedParams.Padding
	w, h := p.slot.X+*p.computedParams.Spacing+tw+pad.Dx(), max(p.slot.Y, th)+pad.Dy()
	return max(w, p.widget.MinWidth), max(h, p.widget.MinHeight)
}

func (p *Prompt) SetLocation(rect img.Rectangle) {
	p.init.Do()
	p.widget.Rect = rect
	p.place()
}

// place lays out the cap, centered in its slot at the start of the
// prompt's padding, and the text after it, both level with its middle.
func (p *Prompt) place() {
	if p.computedParams.Spacing == nil {
		return // not validated yet
	}
	r := p.computedParams.Padding.Apply(p.widget.Rect)
	size := p.capSize[p.device]
	at := img.Pt(r.Min.X+(p.slot.X-size.X)/2, r.Min.Y+(r.Dy()-size.Y)/2)
	p.capRect = img.Rectangle{Min: at, Max: at.Add(size)}
	p.capText.SetLocation(p.capRect)
	tw, th := p.text.PreferredSize()
	x, y := r.Min.X+p.slot.X+*p.computedParams.Spacing, r.Min.Y+(r.Dy()-th)/2
	p.text.SetLocation(img.Rect(x, y, x+tw, y+th))
}

// Update follows the device the player last used, and the input: held,
// it fills the ring and tells of it once held for the hold, or at once
// without one.
func (p *Prompt) Update(updObj *UpdateObject) {
	p.init.Do()
	p.widget.Update(updObj)
	if !p.widget.IsVisible() {
		p.letGo()
		return // no work hidden: shown, it follows the device at once
	}
	in := p.widget.Input()
	if d := p.shows(in.LastDevice()); d != p.device {
		p.device = d
		p.capText.Label = [2]string{p.keyName, p.buttonName}[d]
		p.place()
		p.widget.markChanged()
	}
	if p.widget.Disabled {
		p.letGo()
		return
	}
	keyDown := p.keyName != "" && in.KeyPressed(p.key)
	buttonDown := p.buttonName != "" && in.GamepadButtonPressed(p.button)
	just := p.keyName != "" && in.KeyJustPressed(p.key) || p.buttonName != "" && in.GamepadButtonJustPressed(p.button)
	if just { // a new press starts over
		p.held, p.activated = 0, false
	}
	switch {
	case !keyDown && !buttonDown:
		p.letGo()
		return
	case p.activated || p.held == 0 && !just: // told, or held from before
		return
	}
	p.held++
	if p.hold > 0 {
		p.widget.markChanged()
	}
	if p.held >= updatesIn(p.hold) {
		by := input.DeviceGamepad
		if keyDown {
			by = input.DeviceKeyboardMouse
		}
		p.activated = true
		p.ActivatedEvent.Fire(&PromptActivatedEventArgs{Prompt: p, Device: by})
	}
}

// letGo empties the ring as the input is let go, telling of it while
// shown.
func (p *Prompt) letGo() {
	if p.held != 0 && p.hold > 0 && p.widget.IsVisible() {
		p.widget.markChanged()
	}
	p.held, p.activated = 0, false
}

// drawRing draws the hold's ring around the cap as far as it has been
// held, from the middle of the cap's top clockwise.
func (p *Prompt) drawRing(screen *ebiten.Image) {
	if p.held == 0 || p.hold <= 0 {
		return
	}
	width := float32(*p.computedParams.RingWidth)
	radius := float32(p.capRect.Dy()) / 5
	if p.device == input.DeviceGamepad {
		radius = float32(p.capRect.Dy()) / 2
	}
	r := p.capRect.Inset(-(*p.computedParams.RingWidth + 2)) // the ring's room around the cap
	p.ring.draw(screen, p.widget.uiStateOf(), r, radius+width/2+2, width, 0, float32(p.HoldProgress()), p.computedParams.RingColor)
}

func (p *Prompt) Render(screen *ebiten.Image) {
	p.init.Do()
	p.widget.Render(screen)
	if b := p.computedParams.Background; b != nil {
		b.Draw(screen, p.widget.Rect.Dx(), p.widget.Rect.Dy(), p.widget.drawImageOptions)
	}
	if c := p.caps[p.device]; c != nil {
		var op ebiten.DrawImageOptions
		op.GeoM.Translate(float64(p.capRect.Min.X), float64(p.capRect.Min.Y))
		screen.DrawImage(c, &op)
	}
	p.drawRing(screen)
	p.capText.Render(screen)
	p.text.Render(screen)
}

// outline adds to path the outline of the w by h box at x, y, its corners
// r round, from the middle of its top clockwise t of the way round, from
// 0 to 1, closed when all of it.
func outline(path *vector.Path, x, y, w, h, r, t float32) {
	q := math.Pi / 2 * r
	lengths := [9]float32{w/2 - r, q, h - 2*r, q, w - 2*r, q, h - 2*r, q, w/2 - r}
	var total float32
	for _, l := range lengths {
		total += l
	}
	left := t * total
	path.MoveTo(x+w/2, y)
	// the straight sides' ends, and the corners' centers and starting angles
	lines := [5][4]float32{{x + w/2, y, x + w - r, y}, {x + w, y + r, x + w, y + h - r}, {x + w - r, y + h, x + r, y + h}, {x, y + h - r, x, y + r}, {x + r, y, x + w/2, y}}
	corners := [4][3]float32{{x + w - r, y + r, -math.Pi / 2}, {x + w - r, y + h - r, 0}, {x + r, y + h - r, math.Pi / 2}, {x + r, y + r, math.Pi}}
	for i, l := range lengths {
		if left <= 0 {
			break
		}
		f := float32(1)
		if l > 0 {
			f = min(1, left/l)
		}
		left -= l
		if i%2 == 0 {
			s := lines[i/2]
			path.LineTo(s[0]+(s[2]-s[0])*f, s[1]+(s[3]-s[1])*f)
		} else {
			c := corners[i/2]
			path.Arc(c[0], c[1], r, c[2], c[2]+f*math.Pi/2, vector.Clockwise)
		}
	}
	if t >= 1 {
		path.Close()
	}
}

func (p *Prompt) createWidget() {
	p.widget = NewWidget(p.widgetOpts...)
	p.widgetOpts = nil
	p.capText = NewText(TextOpts.TextLabel(p.keyName), TextOpts.Position(TextPositionCenter, TextPositionCenter))
	if p.keyName == "" {
		p.capText.Label = p.buttonName
		p.device = input.DeviceGamepad
	}
	p.text = NewText(TextOpts.TextLabel(p.label))
	p.capText.GetWidget().parent = p.widget
	p.text.GetWidget().parent = p.widget
}
