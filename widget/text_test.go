package widget_test

import (
	"bufio"
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/ebitenui/ebitenui"
	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/themes"
	"github.com/ebitenui/ebitenui/uitest"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/matryer/is"
)

// A text has a line for each of its label's, empty ones too, laid out
// whole or wrapped within a width, its BBCode shown, stripped or processed.
func TestText_Lines(t *testing.T) {
	for _, m := range []struct {
		name string
		opts []widget.TextOpt
	}{
		{"whole", nil},
		{"within a width", []widget.TextOpt{widget.TextOpts.MaxWidth(1000)}},
		{"BBCode stripped", []widget.TextOpt{widget.TextOpts.StripBBCode(true)}},
		{"BBCode", []widget.TextOpt{widget.TextOpts.ProcessBBCode(true)}},
	} {
		t.Run(m.name, func(t *testing.T) {
			is := is.New(t)
			for _, label := range []string{"", "one", "one\ntwo", "one\r\ntwo", "one\n", "one\n\ntwo", "\n", "\n\n"} {
				tw := newText(t, label, m.opts...)

				want := []string{}
				s := bufio.NewScanner(strings.NewReader(label))
				for s.Scan() {
					want = append(want, s.Text())
				}
				is.Equal(shownLines(tw), want) // lines of label
			}
		})
	}
}

func TestText_WrappedLinesKeepEveryCharacter(t *testing.T) {
	is := is.New(t)

	label := "a wrapped label with enough words in it to run over several lines"
	tw := newText(t, label, widget.TextOpts.MaxWidth(120))

	is.True(len(tw.Measurements().ProcessedLineTexts()) > 1)
	is.Equal(strings.Join(tw.Measurements().ProcessedLineTexts(), ""), label)
}

// A link is hovered where it is drawn, telling its id, its arguments, its
// text and where the pointer is from the text's corner.
func TestText_LinkHover(t *testing.T) {
	is := is.New(t)

	var entered []widget.LinkEventArgs
	tw := newText(t, "go [link=home To=door]there[/link] now",
		widget.TextOpts.ProcessBBCode(true),
		widget.TextOpts.LinkCursorEnteredHandler(func(args *widget.LinkEventArgs) {
			entered = append(entered, *args)
		}))
	tw.SetLocation(image.Rect(20, 10, 420, 110))

	// Move the link right; it is hovered where it is now drawn.
	tw.Label = "go further [link=home To=door]there[/link] now"
	render(tw)

	face := *loadFont(t)
	before, _ := text.Measure("go further ", face, 0)
	link, _ := text.Measure("there", face, 0)
	at := image.Pt(int(before+link/2), int(tw.Measurements().LineHeight()/2)) // from the text's corner
	inputOf(tw).point(uitest.Use(t), 20+at.X, 10+at.Y, false)

	tw.Update(&widget.UpdateObject{})
	tw.GetWidget().Queue().Run()

	is.Equal(len(entered), 1) // link entered
	is.Equal(entered[0].ID, "home")
	is.Equal(entered[0].Args, map[string]string{"to": "door"})
	is.Equal(entered[0].Value, "there")
	is.Equal(image.Pt(entered[0].OffsetX, entered[0].OffsetY), at)
}

// Two links of the same id are two links: the pointer going from one to
// the other tells it left the one and entered the other, only the one
// under it showing hovered.
func TestText_LinksOfOneID(t *testing.T) {
	is := is.New(t)
	var told []string
	txt := widget.NewText(widget.TextOpts.ProcessBBCode(true), widget.TextOpts.TextLabel("[link=more]here[/link] or [link=more]there[/link]"),
		widget.TextOpts.LinkCursorEnteredHandler(func(a *widget.LinkEventArgs) { told = append(told, "entered "+a.Value) }),
		widget.TextOpts.LinkCursorExitedHandler(func(a *widget.LinkEventArgs) { told = append(told, "left "+a.Value) }))
	_, drv := column(t, txt)
	r := txt.GetWidget().Rect
	here, _ := text.Measure("here or ", *themes.GetBasicDarkTheme().DefaultFace, 0)
	drv.Cursor = r.Min.Add(image.Pt(5, r.Dy()/2))
	drv.Frames(1)
	drv.Cursor = r.Min.Add(image.Pt(int(here)+5, r.Dy()/2))
	drv.Frames(1)
	is.Equal(told, []string{"entered here", "left here", "entered there"})
	pieces := txt.Measurements().ProcessedLines()[0]
	is.True(!txt.ShownHovered(pieces[0]))            // the one left
	is.True(txt.ShownHovered(pieces[len(pieces)-1])) // the one under the pointer
}

// A link the pointer rests on is told entered once, its label changing
// before or after its UI updates, and shows hovered as it draws; another
// link coming under the pointer is told left and entered.
func TestText_LinkToldOnceAsItsLabelChanges(t *testing.T) {
	is := is.New(t)
	var told []string
	txt := widget.NewText(widget.TextOpts.ProcessBBCode(true), widget.TextOpts.TextLabel("[link=a]go[/link] 0"),
		widget.TextOpts.LinkCursorEnteredHandler(func(a *widget.LinkEventArgs) { told = append(told, "entered "+a.ID) }),
		widget.TextOpts.LinkCursorExitedHandler(func(a *widget.LinkEventArgs) { told = append(told, "left "+a.ID) }))
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	root.AddChild(txt)
	ui := &ebitenui.UI{Container: root, PrimaryTheme: themes.GetBasicDarkTheme()}
	drv, change := changer(t, ui)
	drv.Frames(1)
	r := txt.GetWidget().Rect
	drv.Cursor = r.Min.Add(image.Pt(5, r.Dy()/2))
	drv.Frames(1)
	is.Equal(told, []string{"entered a"})

	for i := range 3 {
		txt.Label = fmt.Sprintf("[link=a]go[/link] %d", i+1) // before the update
		drv.Frames(1)
		change(func() { txt.Label = fmt.Sprintf("[link=a]go[/link] %d", i+10) }) // after it
		is.True(txt.ShownHovered(txt.Measurements().ProcessedLines()[0][0]))     // drawn hovered
	}
	is.Equal(told, []string{"entered a"}) // told once

	change(func() { txt.Label = "[link=b]go[/link] 0" })
	drv.Frames(1)
	is.Equal(told, []string{"entered a", "left a", "entered b"})
}

func TestText_GlyphsFollowText(t *testing.T) {
	is := is.New(t)

	small := *loadFont(t)
	goFace, ok := small.(*text.GoTextFace)
	is.True(ok)
	var big text.Face = &text.GoTextFace{Source: goFace.Source, Size: 30}

	screen := ebiten.NewImage(400, 200)
	draw := func(tw *widget.Text) {
		tw.Validate()
		tw.Render(screen)
	}

	plain := newText(t, "first line\nsecond line")
	bbcode := newText(t, "a [color=#ff0000]red[/color] word", widget.TextOpts.ProcessBBCode(true))
	for _, change := range []func(tw *widget.Text){
		func(*widget.Text) {},
		func(tw *widget.Text) { tw.Label = "another label\nwith [color=#00ff00]two[/color] lines" },
		func(tw *widget.Text) { tw.SetFace(&big) },
	} {
		change(plain)
		draw(plain)
		total := 0
		for i, line := range plain.Measurements().ProcessedLineTexts() {
			want := visibleGlyphs(line, *plain.ComputedParams().Face)
			is.True(slices.Equal(plain.Measurements().ProcessedLineGlyphs()[i], want)) // line glyphs
			total += len(want)
		}
		is.Equal(len(plain.Glyphs()), total) // the buffer holds only the current glyphs

		change(bbcode)
		draw(bbcode)
		for _, pieces := range bbcode.Measurements().ProcessedLines() {
			for _, piece := range pieces {
				is.True(slices.Equal(piece.Glyphs(), visibleGlyphs(piece.Text(), *bbcode.ComputedParams().Face))) // piece glyphs
			}
		}
	}
}

func TestText_LaysOutOnlyLinesDrawn(t *testing.T) {
	is := is.New(t)

	tw := newText(t, "first line\nsecond line") // drawn on a 1x1 screen

	is.Equal(tw.Measurements().ProcessedLinesLaid(), []bool{true, false})
	is.Equal(tw.Measurements().ProcessedLineGlyphs()[1], nil) // the line below the screen
}

// A label set in place that the game measures before the text's next
// update is laid out as that frame draws: the measure takes nothing from
// its layout.
func TestText_LabelSetInPlaceAndMeasured(t *testing.T) {
	is := is.New(t)
	txt := widget.NewText(widget.TextOpts.TextLabel("short"))
	ui, _ := column(t, txt)
	_, change := changer(t, ui)
	change(func() {
		txt.Label = "a label far longer than it was"
		txt.PreferredSize() // the game's measure
	})
	w, _ := txt.PreferredSize()
	is.Equal(txt.GetWidget().Rect.Dx(), w)
}

func TestText_FaceChangedInPlace(t *testing.T) {
	is := is.New(t)

	goFace, ok := (*loadFont(t)).(*text.GoTextFace)
	is.True(ok)
	face := *goFace
	var tf text.Face = &face
	tw := widget.NewText(widget.TextOpts.Text("Hello", &tf, color.White))
	render(tw)
	before := tw.Measurements().BoundingBoxWidth()

	face.Size *= 2 // a new size, without SetFace
	render(tw)

	is.True(tw.Measurements().BoundingBoxWidth() > 1.5*before)                                    // measured again
	is.True(slices.Equal(tw.Measurements().ProcessedLineGlyphs()[0], visibleGlyphs("Hello", tf))) // laid out again
}

func TestText_SetFaceLaysOutAgain(t *testing.T) {
	is := is.New(t)

	limited := text.NewLimitedFace(*loadFont(t))
	limited.AddUnicodeRange('a', 'b') // 'c' falls back to the missing glyph
	var tf text.Face = limited
	tw := widget.NewText(widget.TextOpts.Text("abc", &tf, color.White))
	render(tw)
	before := slices.Clone(tw.Measurements().ProcessedLineGlyphs()[0])

	limited.AddUnicodeRange('c', 'c') // the same metrics
	tw.SetFace(&tf)
	render(tw)

	got := tw.Measurements().ProcessedLineGlyphs()[0]
	is.True(slices.Equal(got, visibleGlyphs("abc", tf))) // laid out again
	is.True(!slices.Equal(got, before))                  // with the real 'c'
}

// A link and the punctuation after it move to the next line together.
func TestText_WrapKeepsALinkWithItsPunctuation(t *testing.T) {
	is := is.New(t)

	face := *loadFont(t)
	fits, _ := text.Measure("Something about a very important thing", face, 0)
	dot, _ := text.Measure(".", face, 0)
	tw := newText(t, "Something about a very important [link=foo]thing[/link].",
		widget.TextOpts.ProcessBBCode(true), widget.TextOpts.MaxWidth(fits+dot/2))

	is.Equal(shownLines(tw), []string{"Something about a very important ", "thing."})
}

// Text without spaces, as Chinese and Japanese are written, wraps between
// its characters, within MaxWidth, keeping every one.
func TestText_WrapWithoutSpaces(t *testing.T) {
	is := is.New(t)

	const label = "日本語の文章は空白なしで折り返します"
	face := *loadFont(t)
	five, _ := text.Measure("日本語の文", face, 0)
	tw := newText(t, label, widget.TextOpts.MaxWidth(five+1))

	is.True(len(tw.Measurements().ProcessedLineTexts()) > 2) // wrapped
	for _, w := range tw.Measurements().ProcessedLineWidths() {
		is.True(w < five+1) // line within MaxWidth
	}
	is.Equal(strings.Join(tw.Measurements().ProcessedLineTexts(), ""), label) // every character kept
}

// A padded text wraps where a line and its padding no longer fit within
// MaxWidth, and each line is as wide as its words.
func TestText_WrapsWithItsPadding(t *testing.T) {
	is := is.New(t)
	face := *loadFont(t)
	pad := widget.Insets{Left: 10, Right: 30}
	long, _ := text.Measure("abcdefghij", face, 0)
	tw := newText(t, "ab abcdefghij", widget.TextOpts.MaxWidth(long+40+1), widget.TextOpts.Padding(&pad))

	is.Equal(tw.DrawnLines(), []string{"ab ", "abcdefghij"}) // wrapped, though the words alone fit
	w, _ := tw.PreferredSize()
	is.Equal(w, int(math.Ceil(long))+40) // the longer line and its padding
}

// A text takes its theme's shadow unless it sets its own, and SetShadow
// replaces it; set nil, it draws none, validated again too.
func TestText_Shadow(t *testing.T) {
	is := is.New(t)

	themed := &widget.TextShadow{Color: color.Black, OffsetX: 1, OffsetY: 1}
	parent := widget.NewContainer()
	parent.GetWidget().SetTheme(&widget.Theme{TextTheme: &widget.TextParams{Shadow: themed}})

	plain := newText(t, "a")
	own := newText(t, "b", widget.TextOpts.Shadow(color.White, 2, 3))
	parent.AddChild(plain, own)
	plain.Validate()
	own.Validate()

	is.Equal(plain.ComputedParams().Shadow, themed) // the theme's
	is.Equal(*own.ComputedParams().Shadow, widget.TextShadow{Color: color.White, OffsetX: 2, OffsetY: 3})

	own.SetShadow(nil)
	is.Equal(own.ComputedParams().Shadow, nil) // removed
	own.Validate()
	is.Equal(own.ComputedParams().Shadow, nil) // still, though its theme has one
	own.SetShadow(themed)
	own.Validate()
	is.Equal(own.ComputedParams().Shadow, themed)
}

// A text takes its theme's face and text color, as every widget does,
// under its theme's text look: one without a text look validates with
// them, and a text look's color wins over the default.
func TestText_TakesTheThemesDefaults(t *testing.T) {
	is := is.New(t)
	red := color.NRGBA{255, 0, 0, 255}
	face := loadFont(t)
	x := widget.NewText(widget.TextOpts.TextLabel("t"))
	x.GetWidget().SetTheme(&widget.Theme{DefaultFace: face, DefaultTextColor: color.White})
	x.Validate()
	is.Equal([]any{x.ComputedParams().Face, x.ComputedParams().Color}, []any{face, color.Color(color.White)})
	x.GetWidget().SetTheme(&widget.Theme{DefaultFace: face, DefaultTextColor: color.White, TextTheme: &widget.TextParams{Color: red}})
	x.Validate()
	is.Equal(x.ComputedParams().Color, color.Color(red))
}

// A text's setters give it what Validate would with the same options: a
// value its own, nil its theme's.
func TestText_SettersFallBackToTheTheme(t *testing.T) {
	is := is.New(t)
	face := loadFont(t)
	theme := &widget.TextParams{Color: color.White, Face: loadFont(t), Padding: widget.NewInsetsSimple(3),
		Position: &widget.TextPositioning{HTextPosition: widget.TextPositionEnd}}
	parent := widget.NewContainer()
	parent.GetWidget().SetTheme(&widget.Theme{TextTheme: theme})
	tx := newText(t, "a")
	parent.AddChild(tx)
	tx.Validate()

	red, pad, pos := color.NRGBA{255, 0, 0, 255}, widget.NewInsetsSimple(9), &widget.TextPositioning{VTextPosition: widget.TextPositionEnd}
	tx.SetColor(red)
	tx.SetFace(face)
	tx.SetPadding(pad)
	tx.SetPosition(pos)
	p := tx.ComputedParams()
	is.Equal(p.Color, red)
	is.True(p.Face == face && p.Padding == pad && p.Position == pos)

	tx.SetColor(nil)
	tx.SetFace(nil)
	tx.SetPadding(nil)
	tx.SetPosition(nil)
	p = tx.ComputedParams()
	is.Equal(p.Color, theme.Color)
	is.True(p.Face == theme.Face && p.Padding == theme.Padding && p.Position == theme.Position)
}

// visibleGlyphs returns the glyphs text.AppendGlyphs lays out for s, without
// those that have no image.
func visibleGlyphs(s string, face text.Face) []text.Glyph {
	var glyphs []text.Glyph
	for _, g := range text.AppendGlyphs(nil, s, face, nil) {
		if g.Image != nil {
			glyphs = append(glyphs, g)
		}
	}
	return glyphs
}

func newText(t *testing.T, label string, opts ...widget.TextOpt) *widget.Text {
	t.Helper()

	tw := widget.NewText(append(opts, widget.TextOpts.Text(label, loadFont(t), color.White))...)
	render(tw)
	return tw
}

// A text prefers the size of its lines, as wide as its widest, with its
// padding around them: one line or more, processing BBCode or wrapping
// within a MaxWidth, or none.
func TestText_PreferredSize(t *testing.T) {
	pad := widget.Insets{Left: 10, Right: 30, Top: 5, Bottom: 15}
	for name, tc := range map[string]struct {
		label  string
		opts   []widget.TextOpt
		widest string
	}{
		"empty":           {"", nil, ""},
		"a line":          {"go", nil, "go"},
		"lines":           {"go\nlonger line", nil, "longer line"},
		"BBCode":          {"[color=#ff0000]go[/color] on\nup", []widget.TextOpt{widget.TextOpts.ProcessBBCode(true)}, "go on"},
		"within MaxWidth": {"go\nlonger line", []widget.TextOpt{widget.TextOpts.MaxWidth(1000)}, "longer line"},
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)
			w, h := newText(t, tc.label, tc.opts...).PreferredSize()
			pw, ph := newText(t, tc.label, append(tc.opts, widget.TextOpts.Padding(&pad))...).PreferredSize()
			wide, _ := text.Measure(tc.widest, *loadFont(t), 0)
			is.Equal(w, int(math.Ceil(wide)))  // as wide as its widest line
			is.Equal(pw-w, pad.Left+pad.Right) // its padding at the sides
			is.Equal(ph-h, pad.Top+pad.Bottom) // and above and below
		})
	}
}

// A link scrolled out of a scroll container's view is neither hovered nor
// clicked, though the cursor is where it is laid out.
func TestText_LinkOutOfViewTakesNoInput(t *testing.T) {
	is := is.New(t)

	var entered, clicked []string
	tw := widget.NewText(
		widget.TextOpts.Text("[link=away]there[/link]", loadFont(t), color.White),
		widget.TextOpts.ProcessBBCode(true),
		widget.TextOpts.LinkCursorEnteredHandler(func(args *widget.LinkEventArgs) { entered = append(entered, args.ID) }),
		widget.TextOpts.LinkClickedHandler(func(args *widget.LinkEventArgs) { clicked = append(clicked, args.ID) }),
	)
	content := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical))))
	content.AddChild(newSimpleWidget(100, 200, nil), tw)
	scroll := widget.NewScrollContainer(
		widget.ScrollContainerOpts.Content(content),
		widget.ScrollContainerOpts.Image(emptyView()),
	)
	scroll.SetLocation(image.Rect(0, 0, 100, 50))
	render(scroll)
	d := uitest.Use(t)
	var layers input.Layers
	layers.Setup([]input.Layerer{scroll})
	press := func() { // and let go
		r := tw.GetWidget().Rect
		for _, down := range []bool{true, false} {
			pointAt(tw, d, image.Pt(r.Min.X+5, r.Min.Y+r.Dy()/2), down)
		}
	}

	press()
	is.Equal(entered, nil) // out of view: not hovered
	is.Equal(clicked, nil) // out of view: not clicked

	scroll.ScrollTop = 1
	render(scroll)
	press()
	is.Equal(entered, []string{"away"}) // in view: hovered
	is.Equal(clicked, []string{"away"}) // in view: clicked
}

// A text moved outside its parent, as negative padding moves it, draws
// wherever the image it is drawn on covers it; only lines off that image,
// such as those scrolled out of a scroll container's view, are skipped.
func TestText_DrawsOutsideItsParent(t *testing.T) {
	laidAfterDraw := func(top int, on *ebiten.Image) []bool {
		tw := widget.NewText(widget.TextOpts.Text("one\ntwo", loadFont(t), color.White),
			widget.TextOpts.Padding(&widget.Insets{Top: top}))
		parent := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
		parent.AddChild(tw)
		parent.SetLocation(image.Rect(0, 100, 200, 120))
		parent.Validate()
		parent.Render(on)
		return tw.Measurements().ProcessedLinesLaid()
	}
	if laid := laidAfterDraw(-60, ebiten.NewImage(200, 200)); !laid[0] || !laid[1] {
		t.Errorf("a text 60 pixels above its parent, on the image, drew lines %v, want both", laid)
	}
	if laid := laidAfterDraw(-300, ebiten.NewImage(200, 200)); laid[0] || laid[1] {
		t.Errorf("a text above the image drew lines %v, want none", laid)
	}
	part := as[*ebiten.Image](t, ebiten.NewImage(200, 200).SubImage(image.Rect(0, 150, 200, 200)))
	if laid := laidAfterDraw(-60, part); laid[0] || laid[1] {
		t.Errorf("a text above the part of the image drawn on drew lines %v, want none", laid)
	}

	area := widget.NewText(widget.TextOpts.Text(strings.Repeat("a line\n", 40), loadFont(t), color.White))
	scroll := widget.NewScrollContainer(
		widget.ScrollContainerOpts.Content(area),
		widget.ScrollContainerOpts.Image(emptyView()),
	)
	scroll.SetLocation(image.Rect(0, 0, 100, 50))
	scroll.Validate()
	scroll.Render(ebiten.NewImage(100, 200))
	if laid := area.Measurements().ProcessedLinesLaid(); !laid[0] || laid[39] {
		t.Errorf("a long text in a 50 pixel view laid out line 0 %v and line 39 %v, want only the first", laid[0], laid[39])
	}
}

// A text whose label changes its size asks its UI to lay its tree out
// again; one whose size stays does not.
func TestText_RelayoutWhenResized(t *testing.T) {
	is := is.New(t)

	tw := newText(t, "short")
	parent := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
	parent.AddChild(tw)
	parent.Validate()
	relayout := relayoutAsked(parent)
	relayout() // added: lays out anyway

	tw.Label = "a much longer label"
	is.True(relayout())  // grown
	is.True(!relayout()) // the same since
	tw.Label = "a much longer label"
	is.True(!relayout()) // set to what it was
	tw.MaxWidth = 60
	is.True(relayout()) // wrapped onto more lines
}

// A label set before the text joins a UI, given a face or not, shows once
// it does; one set later is laid out in its frame
// (TestSetters_TextLaidOutInItsFrame).
func TestText_SetLabelBeforeItsUI(t *testing.T) {
	is := is.New(t)
	early := widget.NewText(widget.TextOpts.TextLabel("before"))
	early.SetLabel("set before")
	faced := widget.NewText()
	faced.SetFace(loadFont(t))
	faced.SetLabel("given a face first")
	is.Equal(faced.Measurements().ProcessedLineTexts(), []string{"given a face first"})
	column(t, early)
	is.Equal(early.DrawnLines(), []string{"set before"})
}

// A text wrapping at its room, given another width, is laid out at its
// height there in that frame, the widget under it moving with it, by a draw
// or by the UI's Layout; without a face, it is placed measuring nothing.
func TestText_WrapFollowsItsWidth(t *testing.T) {
	is := is.New(t)
	txt := widget.NewText(widget.TextOpts.TextLabel("a line long enough to wrap on a narrow screen"),
		widget.TextOpts.Overflow(widget.TextOverflowWrap),
		widget.TextOpts.WidgetOpts(widget.Opts.LayoutData(widget.RowLayoutData{Stretch: true})))
	under := widget.NewText(widget.TextOpts.TextLabel("under"))
	ui, drv := column(t, txt, under)
	below := func() bool { return under.GetWidget().Rect.Min.Y == txt.GetWidget().Rect.Max.Y+10 } // the column's spacing
	one := txt.GetWidget().Rect.Dy()
	drv.Resize(200, 480)
	drv.Frames(1)
	is.True(txt.GetWidget().Rect.Dy() > one)
	is.True(below())
	ui.Layout(640, 480)
	is.Equal(txt.GetWidget().Rect.Dy(), one)
	is.True(below())

	bare := widget.NewText(widget.TextOpts.TextLabel("no face"), widget.TextOpts.Overflow(widget.TextOverflowWrap))
	bare.SetLocation(image.Rect(0, 0, 50, 20))
}

// A text keeps no color tag open between draws, however often it is
// validated, as on each change of theme.
func TestText_NoColorTagOpenAcrossValidations(t *testing.T) {
	is := is.New(t)
	txt := widget.NewText(widget.TextOpts.ProcessBBCode(true),
		widget.TextOpts.Text("[color=ff0000]red[/color] plain", nil, nil))
	ui, drv := column(t, txt)
	for _, theme := range []*widget.Theme{themes.GetBasicLightTheme(), themes.GetBasicDarkTheme(), themes.GetBasicLightTheme()} {
		ui.PrimaryTheme = theme
		drv.Frames(1)
	}
	is.Equal(txt.OpenColorTags(), 0)
}

// tagged is a word of a text processing BBCode as last measured: its
// color, its tag's or the text's own, and the link it is in, "" for none.
type tagged struct {
	color color.Color
	link  string
}

// taggedWord returns how word, a piece of txt's lines but for spaces, is
// tagged.
func taggedWord(t *testing.T, txt *widget.Text, word string) tagged {
	t.Helper()
	for _, line := range txt.Measurements().ProcessedLines() {
		for _, piece := range line {
			if strings.TrimSpace(piece.Text()) == word {
				return tagged{txt.PieceColor(piece), piece.Link()}
			}
		}
	}
	t.Fatalf("no piece %q", word)
	return tagged{}
}

// shownLines returns the text of each of txt's lines, its pieces joined.
func shownLines(txt *widget.Text) []string {
	lines := make([]string, 0, len(txt.Measurements().ProcessedLines()))
	for _, line := range txt.Measurements().ProcessedLines() {
		lines = append(lines, widget.JoinPieces(line))
	}
	return lines
}

// A color or a link goes on over the lines after the one it opens on until
// its tag ends it; a color tag naming no color keeps the color it is in
// until it closes. Tags nest, the innermost open showing, and closing it
// goes back to the one it is in. A color is written as CSS writes it, in
// three, four, six or eight digits.
func TestText_TaggedWords(t *testing.T) {
	red, green, blue := color.NRGBA{255, 0, 0, 255}, color.NRGBA{0, 255, 0, 255}, color.NRGBA{0, 0, 255, 255}
	for name, tc := range map[string]struct {
		label string
		want  map[string]tagged // each word's color and link
	}{
		"over lines": {"[color=#ff0000]one\ntwo [link=a]three[/color] four\nfive[/link] six", map[string]tagged{
			"one": {red, ""}, "two": {red, ""}, "three": {red, "a"}, "four": {color.White, "a"}, "five": {color.White, "a"}, "six": {color.White, ""}}},
		"a color naming none": {"[color=#ff0000]one [color=none]two[/color] three[/color] four", map[string]tagged{
			"one": {red, ""}, "two": {red, ""}, "three": {red, ""}, "four": {color.White, ""}}},
		"every form of a color": {"[color=#f80]one[/color] [color=#F808]two[/color] [color=ff880088]three[/color] [color=#12345]four[/color]", map[string]tagged{
			"one": {color.NRGBA{255, 136, 0, 255}, ""}, "two": {color.NRGBA{255, 136, 0, 136}, ""}, "three": {color.NRGBA{255, 136, 0, 136}, ""}, "four": {color.White, ""}}},
		"colors nested over lines": {"[color=#ff0000]one [color=#00ff00]two [color=#0000ff]three\nfour[/color] five[/color] six\nseven[/color] eight", map[string]tagged{
			"one": {red, ""}, "two": {green, ""}, "three": {blue, ""}, "four": {blue, ""}, "five": {green, ""}, "six": {red, ""}, "seven": {red, ""}, "eight": {color.White, ""}}},
		"links nested over lines": {"[link=a]one [link=b]two\nthree[/link] four\nfive[/link] six", map[string]tagged{
			"one": {color.White, "a"}, "two": {color.White, "b"}, "three": {color.White, "b"}, "four": {color.White, "a"}, "five": {color.White, "a"}, "six": {color.White, ""}}},
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)
			txt := newText(t, tc.label, widget.TextOpts.ProcessBBCode(true))
			for word, want := range tc.want {
				is.Equal(taggedWord(t, txt, word), want) // the word's color and link
			}
		})
	}
}

// Colors and links a label leaves open end with it: the next label is in
// the text's own color, in no link, no color tag open.
func TestText_TagsLeftOpenEndWithTheLabel(t *testing.T) {
	is := is.New(t)
	txt := newText(t, "[color=#ff0000]red [link=a]linked", widget.TextOpts.ProcessBBCode(true))
	is.Equal(taggedWord(t, txt, "linked"), tagged{color.NRGBA{255, 0, 0, 255}, "a"})
	txt.Label = "plain"
	render(txt)
	is.Equal(taggedWord(t, txt, "plain"), tagged{color.White, ""})
	is.Equal(txt.OpenColorTags(), 0)
}

// Words in no color tag are in the text's own color as it changes, by
// SetColor or a theme, though the label is not measured again; a word in a
// tag keeps the tag's.
func TestText_UntaggedWordsTakeItsColor(t *testing.T) {
	is := is.New(t)
	red, blue := color.NRGBA{255, 0, 0, 255}, color.NRGBA{0, 0, 255, 255}
	txt := widget.NewText(widget.TextOpts.ProcessBBCode(true), widget.TextOpts.TextLabel("plain [color=#ff0000]red[/color]"))
	ui, drv := column(t, txt)
	txt.SetColor(blue)
	drv.Frames(1)
	is.Equal(taggedWord(t, txt, "plain"), tagged{blue, ""})
	is.Equal(taggedWord(t, txt, "red"), tagged{red, ""})

	txt.SetColor(nil) // the theme's, then another theme's
	ui.PrimaryTheme = themes.GetBasicLightTheme()
	drv.Frames(1)
	is.Equal(taggedWord(t, txt, "plain"), tagged{themes.GetBasicLightTheme().TextTheme.Color, ""})
	is.Equal(taggedWord(t, txt, "red"), tagged{red, ""})
}

// A text shows tags other than color and link as written, in a link when
// in one, unless it strips them; stripping, it shows no tag, wrapping or
// not, processing BBCode or not, and as soon as it is set.
func TestText_OtherTagsShownUnlessStripped(t *testing.T) {
	const label = "[b]bold[/b] [link=a]in [i]it[/i][/link]"
	for name, tc := range map[string]struct {
		opts []widget.TextOpt
		want string
	}{
		"processed":                 {[]widget.TextOpt{widget.TextOpts.ProcessBBCode(true)}, "[b]bold[/b] in [i]it[/i]"},
		"processed, stripped":       {[]widget.TextOpt{widget.TextOpts.ProcessBBCode(true), widget.TextOpts.StripBBCode(true)}, "bold in it"},
		"stripped":                  {[]widget.TextOpt{widget.TextOpts.StripBBCode(true)}, "bold in it"},
		"stripped, within MaxWidth": {[]widget.TextOpt{widget.TextOpts.StripBBCode(true), widget.TextOpts.MaxWidth(1000)}, "bold in it"},
		"as written":                {nil, label},
	} {
		t.Run(name, func(t *testing.T) {
			is := is.New(t)
			txt := newText(t, label, tc.opts...)
			is.Equal(shownLines(txt), []string{tc.want})
		})
	}
	t.Run("in a link", func(t *testing.T) {
		is := is.New(t)
		txt := newText(t, label, widget.TextOpts.ProcessBBCode(true))
		is.Equal(taggedWord(t, txt, "[i]").link, "a") // a tag shown in the link
	})
	t.Run("stripped once shown", func(t *testing.T) {
		is := is.New(t)
		txt := newText(t, label)
		txt.StripBBCode = true
		render(txt)
		is.Equal(shownLines(txt), []string{"bold in it"})
	})
}

// heldPast reports whether s holds anything in the room past its length,
// which it keeps for reuse: what it dropped, kept from the collector.
func heldPast[E comparable](s []E) bool {
	var zero E
	return slices.ContainsFunc(s[len(s):cap(s)], func(e E) bool { return e != zero })
}

// A text measures a new label, or a wrapping text a new room, into the
// slices and pieces it keeps: nothing allocated once it has measured one
// as long, whole, wrapped within a width or to its room.
func TestText_MeasuresWithoutAllocating(t *testing.T) {
	if raceEnabled {
		t.Skip("text/v2 lays text out through pools, which drop items at random under the race detector")
	}
	const long = "Loading the terrain of the whole map, 41% of it so far"
	labels := [2]string{long, strings.Replace(long, "41", "42", 1)}
	relabel := func(txt *widget.Text, i int) { txt.Label = labels[i%2] }
	for _, c := range []struct {
		name   string
		opts   []widget.TextOpt
		change func(txt *widget.Text, i int)
	}{
		{"relabeled", nil, relabel},
		{"relabeled within a width", []widget.TextOpt{widget.TextOpts.MaxWidth(150)}, relabel},
		{"resized wrapping", []widget.TextOpt{widget.TextOpts.Overflow(widget.TextOverflowWrap)},
			func(txt *widget.Text, i int) { txt.SetLocation(image.Rect(0, 0, 150+i%2*20, 200)) }},
	} {
		t.Run(c.name, func(t *testing.T) {
			txt := newText(t, labels[0], c.opts...)
			txt.SetLocation(image.Rect(0, 0, 150, 200))
			i := 0
			measure := func() {
				i++
				c.change(txt, i)
				txt.PreferredSize()
			}
			measure()
			measure() // each way once
			if n := testing.AllocsPerRun(20, measure); n != 0 {
				t.Errorf("%v allocations a measure", n)
			}
		})
	}
}

// The slices a widget reuses keep nothing they dropped: a text's glyphs,
// lines and pieces once its label is shorter, a checklist's items and rows
// once it has fewer.
func TestReuse_KeepsNothingDropped(t *testing.T) {
	txt := widget.NewText(widget.TextOpts.Text(strings.Repeat("a long label ", 8), loadFont(t), color.White), widget.TextOpts.MaxWidth(120))
	txt.Validate()
	screen := ebiten.NewImage(300, 400) // every line drawn, its glyphs laid out
	txt.Render(screen)
	is.New(t).True(len(txt.Measurements().ProcessedLineGlyphs()) > 2 && txt.Measurements().ProcessedLineGlyphs()[2] != nil)
	txt.Label = "short"
	txt.Render(screen)
	list := newChecklist(t, 200, widget.ChecklistOpts.Items(widget.ChecklistItem{Label: "a"}, widget.ChecklistItem{Label: "b"}, widget.ChecklistItem{Label: "c"}))
	list.SetItems([]widget.ChecklistItem{{Label: "a"}})
	render(list)
	for name, held := range map[string]bool{
		"glyphs": heldPast(txt.Glyphs()), "line pieces": heldPast(txt.LinePieces()),
		"line texts": heldPast(txt.Measurements().ProcessedLineTexts()), "lines": txt.Measurements().LinesHeld(),
		"spare pieces": txt.SparePiecesHold(),
		"items":        heldPast(list.ItemsHeld()), "rows": heldPast(list.RowsHeld()),
	} {
		if held {
			t.Errorf("the %s held past their length", name)
		}
	}
}
