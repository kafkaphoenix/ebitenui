package widget_test

import (
	img "image"
	"testing"

	"github.com/ebitenui/ebitenui/widget"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/matryer/is"
)

// recordingWidget remembers the image it was last drawn onto, and calls
// drew, when set, as it draws.
type recordingWidget struct {
	*simpleWidget
	drawnOn *ebiten.Image
	drew    func()
}

// newRecordingWidget returns a recording widget 10 by 10, calling drew, if
// not nil, as it draws.
func newRecordingWidget(drew func()) *recordingWidget {
	return &recordingWidget{simpleWidget: newSimpleWidget(10, 10, nil), drew: drew}
}

func (r *recordingWidget) Render(screen *ebiten.Image) {
	r.drawnOn = screen
	if r.drew != nil {
		r.drew()
	}
}

func newRecordingContainer(t *testing.T) (*widget.Container, *recordingWidget) {
	t.Helper()
	child := newRecordingWidget(nil)
	c := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewAnchorLayout()))
	c.AddChild(child)
	c.Validate()
	c.SetLocation(img.Rect(10, 10, 60, 40))
	return c, child
}

func TestContainer_DrawsDirectlyWhenOpaque(t *testing.T) {
	is := is.New(t)

	screen := ebiten.NewImage(100, 100)
	c, child := newRecordingContainer(t)
	c.Render(screen)

	is.Equal(c.Opacity(), float32(1))
	is.Equal(child.drawnOn, screen) // drawn onto the screen
	is.Equal(c.EffectBuffer(), nil) // no off-screen image
}

func TestContainer_OpacityDrawsOffScreen(t *testing.T) {
	is := is.New(t)

	screen := ebiten.NewImage(100, 100)
	c, child := newRecordingContainer(t)
	c.SetOpacity(0.5)
	c.Render(screen)

	is.True(child.drawnOn != screen)                           // drawn off screen
	is.Equal(child.drawnOn.Bounds(), img.Rect(10, 10, 60, 40)) // covering the container

	buffer := c.EffectBuffer()
	c.SetLocation(img.Rect(30, 20, 80, 50)) // sliding, as a window opening
	c.Render(screen)
	is.True(c.EffectBuffer() == buffer)                        // the same off-screen image
	is.Equal(child.drawnOn.Bounds(), img.Rect(30, 20, 80, 50)) // at the new place

	c.SetOpacity(1)
	is.Equal(c.EffectBuffer(), nil) // released
}

// The off-screen image covers the container and a margin around it, within
// the screen: a short slide keeps it, a move past the margin makes another.
func TestContainer_EffectBufferFitsTheContainer(t *testing.T) {
	is := is.New(t)

	screen := ebiten.NewImage(1000, 600)
	c, _ := newRecordingContainer(t)
	c.SetLocation(img.Rect(300, 200, 500, 300))
	c.SetOpacity(0.5)
	c.Render(screen)
	is.Equal(c.EffectBuffer().Bounds(), img.Rect(236, 136, 564, 364)) // 64 px around it, not the screen

	buffer := c.EffectBuffer()
	c.SetLocation(img.Rect(340, 200, 540, 300)) // 40 px along, as a popup easing in
	c.Render(screen)
	is.True(c.EffectBuffer() == buffer) // kept

	c.SetLocation(img.Rect(700, 200, 900, 300))
	c.Render(screen)
	is.True(c.EffectBuffer() != buffer) // made again around it
	is.Equal(c.EffectBuffer().Bounds(), img.Rect(636, 136, 964, 364))

	c.SetLocation(img.Rect(950, 550, 1050, 650)) // partly off the screen
	c.Render(screen)
	is.Equal(c.EffectBuffer().Bounds(), img.Rect(886, 486, 1000, 600)) // up to its edge
}

// A fading container keeps its off-screen image; an invisible one, such as
// a window faded out as it closes, keeps none and makes none.
func TestContainer_InvisibleKeepsNoBuffer(t *testing.T) {
	is := is.New(t)

	screen := ebiten.NewImage(100, 100)
	c, _ := newRecordingContainer(t)
	c.SetOpacity(0.5)
	c.Render(screen)
	buffer := c.EffectBuffer()
	is.True(buffer != nil)
	c.SetOpacity(0.25) // fading
	c.Render(screen)
	is.True(c.EffectBuffer() == buffer) // kept through the fade

	c.SetOpacity(0)
	is.Equal(c.EffectBuffer(), nil) // released
	c.Render(screen)
	is.Equal(c.EffectBuffer(), nil) // and none made
}

func TestWindow_SetOpacity(t *testing.T) {
	is := is.New(t)

	w := widget.NewWindow(widget.WindowOpts.Contents(widget.NewContainer()))
	w.SetOpacity(0.25)

	c, ok := w.GetContainer().(*widget.Container)
	is.True(ok)
	is.Equal(c.Opacity(), float32(0.25))
}

// Types that embed a Container, as Panel and TabBookTab do, draw their
// children straight onto the screen: a Container's zero value is opaque.
func TestContainer_EmbeddedDrawsDirectly(t *testing.T) {
	is := is.New(t)

	ns := newNineSliceEmpty(t)
	for _, c := range []interface {
		widget.Containerer
		widget.Renderer
	}{
		widget.NewPanel(widget.ContainerOpts.Layout(widget.NewAnchorLayout()), widget.ContainerOpts.BackgroundImage(ns)),
		widget.NewTabBookTab(widget.TabBookTabOpts.ContainerOpts(widget.ContainerOpts.Layout(widget.NewAnchorLayout()))),
	} {
		child := newRecordingWidget(nil)
		c.AddChild(child)
		c.Validate()
		c.SetLocation(img.Rect(10, 10, 60, 40))
		screen := ebiten.NewImage(100, 100)
		c.Render(screen)
		is.True(child.drawnOn == screen) // drawn, onto the screen
	}
}

// passShader returns a shader drawing its image as it is.
func passShader(t *testing.T) *ebiten.Shader {
	t.Helper()
	s, err := ebiten.NewShader([]byte(`//kage:unit pixels
package main

func Fragment(dst vec4, src vec2, color vec4) vec4 {
	return imageSrc0At(src) * color
}`))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// A shader set on a container (SetShader) draws it and its children off
// screen, through it; set to nil, they draw onto the screen again, the
// off-screen image released. A window's goes to its container.
func TestContainer_SetShader(t *testing.T) {
	is := is.New(t)
	screen := ebiten.NewImage(100, 100)
	c, child := newRecordingContainer(t)
	shader := &widget.ContainerShader{Shader: passShader(t)}
	c.SetShader(shader)
	c.Render(screen)
	is.Equal(c.Shader(), shader)
	is.True(child.drawnOn != nil && child.drawnOn != screen) // off screen

	c.SetShader(nil)
	is.Equal(c.EffectBuffer(), nil) // released
	c.Render(screen)
	is.Equal(child.drawnOn, screen)

	w := widget.NewWindow(widget.WindowOpts.Contents(widget.NewContainer()))
	w.SetShader(shader)
	wc, ok := w.GetContainer().(*widget.Container)
	is.True(ok)
	is.Equal(wc.Shader(), shader)
}

// Drawn through a shader without an opacity set, an embedded Container
// draws its children, at full alpha.
func TestContainer_EmbeddedShaderIsOpaque(t *testing.T) {
	is := is.New(t)

	s := passShader(t)
	p := widget.NewPanel(widget.ContainerOpts.Layout(widget.NewAnchorLayout()), widget.ContainerOpts.BackgroundImage(newNineSliceEmpty(t)),
		widget.ContainerOpts.Shader(&widget.ContainerShader{Shader: s}))
	child := newRecordingWidget(nil)
	p.AddChild(child)
	p.Validate()
	p.SetLocation(img.Rect(10, 10, 60, 40))
	p.Render(ebiten.NewImage(100, 100))
	is.True(child.drawnOn != nil) // drawn, off screen
	is.Equal(p.EffectShaderOp().ColorScale.A(), float32(1))
}

// A container made with an opacity below 1 draws off screen.
func TestContainer_OpacityOptionDrawsOffScreen(t *testing.T) {
	is := is.New(t)

	child := newRecordingWidget(nil)
	c := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewAnchorLayout()), widget.ContainerOpts.Opacity(0.5))
	c.AddChild(child)
	c.Validate()
	c.SetLocation(img.Rect(10, 10, 60, 40))
	screen := ebiten.NewImage(100, 100)
	c.Render(screen)
	is.True(child.drawnOn != nil && child.drawnOn != screen)
}
