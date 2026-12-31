package input_test

import (
	"regexp"
	"slices"
	"testing"

	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// pressedOf returns the commands of cs that u holds.
func pressedOf(u *ui, cs ...input.Command) []input.Command {
	var held []input.Command
	for _, c := range cs {
		if u.CommandPressed(c) {
			held = append(held, c)
		}
	}
	return held
}

// A binding with modifiers needs them held, and more held do no harm,
// unless a longer combination on the same key is held, which wins: with
// Tab moving the focus on, Shift+Tab back and Ctrl+Shift+Tab pressing,
// Ctrl+Tab still moves it on, and Ctrl+Shift+Tab only presses.
func TestBindings_LongestCombinationWins(t *testing.T) {
	is := is.New(t)
	d := &uitest.Devices{}
	u := newUI(d)
	var b input.Bindings
	b[input.CommandFocusNext] = []input.Binding{input.Key(ebiten.KeyTab)}
	b[input.CommandFocusPrevious] = []input.Binding{input.Key(ebiten.KeyTab).With(input.ModShift)}
	b[input.CommandPress] = []input.Binding{input.Key(ebiten.KeyTab).With(input.ModCtrl | input.ModShift)}
	u.SetBindings(&b)
	next, prev, press := input.CommandFocusNext, input.CommandFocusPrevious, input.CommandPress
	for _, c := range []struct {
		held []ebiten.Key
		want []input.Command
	}{
		{[]ebiten.Key{ebiten.KeyTab}, []input.Command{next}},
		{[]ebiten.Key{ebiten.KeyShift, ebiten.KeyTab}, []input.Command{prev}},
		{[]ebiten.Key{ebiten.KeyControl, ebiten.KeyTab}, []input.Command{next}},                   // Ctrl more: no harm
		{[]ebiten.Key{ebiten.KeyControl, ebiten.KeyShift, ebiten.KeyTab}, []input.Command{press}}, // the longest wins
		{[]ebiten.Key{ebiten.KeyAlt, ebiten.KeyShift, ebiten.KeyTab}, []input.Command{prev}},      // Alt more
		{[]ebiten.Key{ebiten.KeyMeta, ebiten.KeyControl, ebiten.KeyTab}, []input.Command{next}},   // no Shift: not the longest
		{[]ebiten.Key{ebiten.KeyShift}, nil},                                                      // modifiers alone
		{[]ebiten.Key{ebiten.KeyControl, ebiten.KeyShift}, nil},
	} {
		d.Keys = [ebiten.KeyMax + 1]bool{}
		for _, k := range c.held {
			d.Keys[k] = true
		}
		u.update()
		is.Equal(pressedOf(u, next, prev, press), c.want)
		u.AfterUpdate()
	}
}

// A modifier's key is a binding of its own, held as the key is: Shift
// selecting as the text moves. A key bound alone acts with it held.
func TestBindings_ModifierKeyAlone(t *testing.T) {
	is := is.New(t)
	d := &uitest.Devices{}
	u := newUI(d)
	d.Keys[ebiten.KeyShift] = true
	u.update()
	is.Equal(pressedOf(u, input.CommandTextSelect, input.CommandTextLeft), []input.Command{input.CommandTextSelect})
	d.Keys[ebiten.KeyArrowLeft] = true
	u.update()
	is.Equal(pressedOf(u, input.CommandTextSelect, input.CommandTextLeft), []input.Command{input.CommandTextSelect, input.CommandTextLeft})
}

// Keys give commands always, a gamepad's buttons and sticks only with
// GamepadCommands; each command tells which gave it.
func TestBindings_GamepadsOnlyWithGamepadCommands(t *testing.T) {
	is := is.New(t)
	d := &uitest.Devices{}
	d.Pads = make([]uitest.Pad, 1)
	u := newUI(d)
	back := input.CommandBack
	d.Pads[0].Buttons[ebiten.StandardGamepadButtonRightRight] = true
	u.update()
	is.True(!u.CommandPressed(back) && !u.CommandByPad(back)) // the pads off
	u.GamepadCommands = true
	u.update()
	is.Equal([]bool{u.CommandPressed(back), u.CommandByPad(back), u.CommandByKey(back)}, []bool{true, true, false})
	d.Pads[0].Buttons[ebiten.StandardGamepadButtonRightRight] = false
	d.Keys[ebiten.KeyEscape] = true
	u.update()
	is.Equal([]bool{u.CommandPressed(back), u.CommandByPad(back), u.CommandByKey(back)}, []bool{true, false, true})

	u.GamepadCommands = false
	d.Pads[0].Axes[ebiten.StandardGamepadAxisLeftStickVertical] = -1
	u.update()
	is.Equal(u.CommandStick(input.CommandUp), 0.0) // the pads off
}

// A stick's binding is how far it is pushed its way, from 0 to 1: pressed
// once past half, until it falls under a third; pushed the other way, 0.
func TestBindings_StickPushedItsWay(t *testing.T) {
	is := is.New(t)
	d := &uitest.Devices{}
	d.Pads = make([]uitest.Pad, 1)
	u := newUI(d)
	u.GamepadCommands = true
	up := input.CommandUp // the left stick pushed up, negative
	for i, s := range []struct {
		axis, push float64
		pressed    bool
	}{
		{-0.4, 0.4, false},
		{-0.6, 0.6, true}, // past half
		{-0.4, 0.4, true}, // over a third: still held
		{-0.3, 0.3, false},
		{0.8, 0, false}, // the other way
	} {
		d.Pads[0].Axes[ebiten.StandardGamepadAxisLeftStickVertical] = s.axis
		u.update()
		is.Equal([]any{i, u.CommandStick(up), u.CommandPressed(up)}, []any{i, s.push, s.pressed})
	}
}

// A command is just pressed as the first of its bindings goes down: a
// second while the first is held presses nothing new.
func TestBindings_JustPressedAsACommand(t *testing.T) {
	is := is.New(t)
	d := &uitest.Devices{}
	u := newUI(d)
	press := input.CommandPress // Enter or Space
	for i, s := range []struct {
		enter, space, just bool
	}{
		{true, false, true},
		{true, true, false}, // Space as Enter is held
		{false, true, false},
		{false, false, false},
		{false, true, true},
	} {
		d.Keys[ebiten.KeyEnter], d.Keys[ebiten.KeySpace] = s.enter, s.space
		u.update()
		is.Equal([]any{i, u.CommandJustPressed(press)}, []any{i, s.just})
	}
}

// Every command has a name of its own, stable, for a game to match its own
// bindings to: "text_backspace".
func TestCommand_Names(t *testing.T) {
	is := is.New(t)
	names := map[string]bool{}
	snake := regexp.MustCompile(`^[a-z]+(_[a-z]+)*$`)
	for c := range input.DefaultBindings() {
		name := input.Command(c).String()
		is.True(snake.MatchString(name)) // a name for each
		is.True(!names[name])            // and its own
		names[name] = true
	}
	is.Equal(input.CommandTextBackspace.String(), "text_backspace")
	is.Equal(input.Command(-1).String(), "command(-1)")
}

// The default bindings, pinned: a change to one shows here.
func TestBindings_DefaultsPinned(t *testing.T) {
	key, pad, stick := input.Key, input.Pad, input.Stick
	lsx, lsy := ebiten.StandardGamepadAxisLeftStickHorizontal, ebiten.StandardGamepadAxisLeftStickVertical
	rsx, rsy := ebiten.StandardGamepadAxisRightStickHorizontal, ebiten.StandardGamepadAxisRightStickVertical
	want := input.Bindings{
		input.CommandUp:            {key(ebiten.KeyArrowUp), pad(ebiten.StandardGamepadButtonLeftTop), stick(lsy, true)},
		input.CommandDown:          {key(ebiten.KeyArrowDown), pad(ebiten.StandardGamepadButtonLeftBottom), stick(lsy, false)},
		input.CommandLeft:          {key(ebiten.KeyArrowLeft), pad(ebiten.StandardGamepadButtonLeftLeft), stick(lsx, true)},
		input.CommandRight:         {key(ebiten.KeyArrowRight), pad(ebiten.StandardGamepadButtonLeftRight), stick(lsx, false)},
		input.CommandPageUp:        {key(ebiten.KeyPageUp)},
		input.CommandPageDown:      {key(ebiten.KeyPageDown)},
		input.CommandScrollUp:      {stick(rsy, true)},
		input.CommandScrollDown:    {stick(rsy, false)},
		input.CommandScrollLeft:    {stick(rsx, true)},
		input.CommandScrollRight:   {stick(rsx, false)},
		input.CommandFocusNext:     {key(ebiten.KeyTab)},
		input.CommandFocusPrevious: {key(ebiten.KeyTab).With(input.ModShift)},
		input.CommandPreviousTab:   {key(ebiten.KeyTab).With(input.ModCtrl | input.ModShift), key(ebiten.KeyPageUp).With(input.ModCtrl), pad(ebiten.StandardGamepadButtonFrontTopLeft)},
		input.CommandNextTab:       {key(ebiten.KeyTab).With(input.ModCtrl), key(ebiten.KeyPageDown).With(input.ModCtrl), pad(ebiten.StandardGamepadButtonFrontTopRight)},
		input.CommandActivate:      {pad(ebiten.StandardGamepadButtonRightBottom)},
		input.CommandBack:          {key(ebiten.KeyEscape), pad(ebiten.StandardGamepadButtonRightRight)},
		input.CommandMenu:          {key(ebiten.KeyContextMenu), key(ebiten.KeyF10).With(input.ModShift), pad(ebiten.StandardGamepadButtonCenterRight)},
		input.CommandPress:         {key(ebiten.KeyEnter), key(ebiten.KeySpace)},
		input.CommandOpen:          {key(ebiten.KeyArrowDown), key(ebiten.KeyArrowUp)},
		input.CommandAddSortKey:    {key(ebiten.KeyShift), pad(ebiten.StandardGamepadButtonRightLeft)},
		input.CommandResize:        {key(ebiten.KeyControl)},
		input.CommandTextLeft:      {key(ebiten.KeyArrowLeft)},
		input.CommandTextRight:     {key(ebiten.KeyArrowRight)},
		input.CommandTextUp:        {key(ebiten.KeyArrowUp)},
		input.CommandTextDown:      {key(ebiten.KeyArrowDown)},
		input.CommandTextStart:     {key(ebiten.KeyHome)},
		input.CommandTextEnd:       {key(ebiten.KeyEnd)},
		input.CommandTextBackspace: {key(ebiten.KeyBackspace)},
		input.CommandTextDelete:    {key(ebiten.KeyDelete)},
		input.CommandTextSubmit:    {key(ebiten.KeyEnter), key(ebiten.KeyNumpadEnter)},
		input.CommandTextDeselect:  {key(ebiten.KeyEscape)},
		input.CommandTextSelect:    {key(ebiten.KeyShift)},
	}
	is.New(t).Equal(input.DefaultBindings(), want)
}

// hold holds binding b on the stand-in devices, after letting go of all:
// its key with its modifiers, its button on the first gamepad, or its
// stick pushed all the way its way.
func hold(d *uitest.Devices, b input.Binding) {
	letGo(d)
	switch b.Source {
	case input.SourceKey:
		d.Keys[b.Key] = true
		for m, k := range map[input.Mod]ebiten.Key{input.ModCtrl: ebiten.KeyControl, input.ModShift: ebiten.KeyShift,
			input.ModAlt: ebiten.KeyAlt, input.ModMeta: ebiten.KeyMeta} {
			d.Keys[k] = d.Keys[k] || b.Mods&m != 0
		}
	case input.SourcePad:
		d.Pads[0].Buttons[b.Pad] = true
	case input.SourceStick:
		d.Pads[0].Axes[b.Axis] = 1
		if b.Negative {
			d.Pads[0].Axes[b.Axis] = -1
		}
	}
}

// With no bindings set, each default binding held gives its command.
func TestBindings_EveryDefaultGivesItsCommand(t *testing.T) {
	is := is.New(t)
	d := &uitest.Devices{}
	u := newUI(d)
	u.GamepadCommands = true
	for c, bs := range input.DefaultBindings() {
		for _, b := range bs {
			hold(d, b)
			u.update()
			is.True(u.CommandPressed(input.Command(c))) // its own binding
			u.AfterUpdate()
		}
	}
}

// letGo lets go of every key, button and stick on the stand-in devices,
// leaving one gamepad.
func letGo(d *uitest.Devices) {
	d.Keys = [ebiten.KeyMax + 1]bool{}
	d.Pads = make([]uitest.Pad, 1)
}

// stickFree returns a stick's direction none of bs is.
func stickFree(bs []input.Binding) input.Binding {
	for _, a := range []ebiten.StandardGamepadAxis{ebiten.StandardGamepadAxisRightStickHorizontal, ebiten.StandardGamepadAxisLeftStickHorizontal} {
		for _, negative := range []bool{false, true} {
			if s := input.Stick(a, negative); !slices.Contains(bs, s) {
				return s
			}
		}
	}
	panic("every direction bound")
}

// The kinds of binding, by source, for the tests' names.
var sourceNames = map[input.Source]string{input.SourceKey: "key", input.SourcePad: "pad", input.SourceStick: "stick"}

// Every command, rebound to a combination (Ctrl+F13), a gamepad's button
// (Select) or a stick's direction, is given by it and by none of its
// default bindings, the other commands keeping theirs: the combination
// with more modifiers held, and not by F13 alone, the gamepad's only with
// GamepadCommands. It lets go as its binding does: with nothing held, with
// a key bound to nothing held, with the combination's Ctrl let go and F13
// still down, and with GamepadCommands off and the gamepad's still held;
// held again, it is just pressed again.
func TestBindings_EveryCommandRebinds(t *testing.T) {
	defaults := input.DefaultBindings()
	for i := range defaults {
		c := input.Command(i)
		for _, to := range []input.Binding{input.Key(ebiten.KeyF13).With(input.ModCtrl),
			input.Pad(ebiten.StandardGamepadButtonCenterLeft), stickFree(defaults[c])} {
			t.Run(c.String()+"/"+sourceNames[to.Source], func(t *testing.T) {
				is := is.New(t)
				d := &uitest.Devices{}
				u := newUI(d)
				u.GamepadCommands = true
				b := input.DefaultBindings()
				b[c] = []input.Binding{to}
				u.SetBindings(&b)
				now := func() [2]bool { // c pressed, and just pressed, this update
					u.update()
					defer u.AfterUpdate()
					return [2]bool{u.CommandPressed(c), u.CommandJustPressed(c)}
				}
				gives := func(in input.Binding) bool {
					hold(d, in)
					return now()[0]
				}
				is.True(gives(to)) // the new binding
				if to.Source == input.SourceKey {
					is.True(gives(to.With(input.ModAlt)))     // with more held
					is.True(!gives(input.Key(ebiten.KeyF13))) // its modifier needed
				} else {
					u.GamepadCommands = false
					is.True(!gives(to)) // the gamepads off
					u.GamepadCommands = true
				}
				for _, old := range defaults[c] {
					is.True(!gives(old)) // its old bindings no more
				}

				letGo(d)
				is.Equal(now(), [2]bool{false, false})
				hold(d, to)
				is.Equal(now(), [2]bool{true, true})
				is.Equal(now(), [2]bool{true, false})
				hold(d, input.Key(ebiten.KeyF14)) // bound to nothing
				is.Equal(now(), [2]bool{false, false})
				hold(d, to)
				is.Equal(now(), [2]bool{true, true})
				letGo(d) // nothing held
				is.Equal(now(), [2]bool{false, false})
				hold(d, to)
				is.Equal(now(), [2]bool{true, true})
				if to.Source == input.SourceKey {
					d.Keys[ebiten.KeyControl] = false // F13 still down
				} else {
					u.GamepadCommands = false // the gamepad's still held
				}
				is.Equal(now(), [2]bool{false, false})

				other := (c + 1) % input.Command(len(defaults))
				u.GamepadCommands = true
				hold(d, defaults[other][0])
				u.update()
				is.True(u.CommandPressed(other)) // the others keep theirs
			})
		}
	}
}

// Bindings set take effect as the next update begins, and nil gives the
// defaults back; the State keeps a pointer, so a game changing the table
// it set changes them too.
func TestBindings_Set(t *testing.T) {
	is := is.New(t)
	d := &uitest.Devices{}
	u := newUI(d)
	b := input.DefaultBindings()
	b[input.CommandFocusNext] = []input.Binding{input.Key(ebiten.KeyF)}
	u.SetBindings(&b)
	d.Keys[ebiten.KeyTab] = true
	u.update()
	is.True(!u.CommandPressed(input.CommandFocusNext)) // Tab no more
	d.Keys[ebiten.KeyTab], d.Keys[ebiten.KeyF] = false, true
	u.update()
	is.True(u.CommandPressed(input.CommandFocusNext)) // but F

	b[input.CommandFocusNext] = []input.Binding{input.Key(ebiten.KeyG)}
	u.update()
	is.True(!u.CommandPressed(input.CommandFocusNext)) // the table changed

	u.SetBindings(nil)
	d.Keys[ebiten.KeyF], d.Keys[ebiten.KeyTab] = false, true
	u.update()
	is.True(u.CommandPressed(input.CommandFocusNext)) // the defaults
}

// A pad's button and a stick take no modifiers: With leaves them as they
// are.
func TestBinding_WithOnPads(t *testing.T) {
	is := is.New(t)
	is.Equal(input.Pad(ebiten.StandardGamepadButtonRightBottom).With(input.ModCtrl).Mods, input.Mod(0))
	is.Equal(input.Stick(ebiten.StandardGamepadAxisLeftStickVertical, true).With(input.ModCtrl).Mods, input.Mod(0))
	is.Equal(input.Key(ebiten.KeyS).With(input.ModCtrl).With(input.ModShift).Mods, input.ModCtrl|input.ModShift)
}

// The input of a widget in no UI gives no command.
func TestBindings_NilState(t *testing.T) {
	is := is.New(t)
	var st *input.State
	is.True(!st.CommandPressed(input.CommandBack) && !st.CommandJustPressed(input.CommandBack))
	is.True(!st.CommandByKey(input.CommandBack) && !st.CommandByPad(input.CommandBack))
	is.Equal(st.CommandStick(input.CommandUp), 0.0)
}
