package widget

import (
	"github.com/hajimehoshi/ebiten/v2"
)

// fitMask keeps the widget's mask, for In, while IgnoreTransparentPixels
// is set: the alpha of the Idle image drawn at the button's size. It reads
// the mask back from the GPU as the button draws, never before the game
// starts, and only as the image or the size changes.
func (b *Button) fitMask() {
	w := b.widget
	if !b.IgnoreTransparentPixels {
		w.mask, b.maskOf = nil, nil
		return
	}
	idle, size := b.computedParams.Image.Idle, w.Rect.Size()
	if size.X <= 0 || size.Y <= 0 || idle == b.maskOf && size == b.maskSize {
		return
	}
	drawn := ebiten.NewImage(size.X, size.Y)
	defer drawn.Deallocate()
	idle.Draw(drawn, size.X, size.Y, func(*ebiten.DrawImageOptions) {})
	pix := make([]byte, 4*size.X*size.Y)
	drawn.ReadPixels(pix)
	mask := make([]byte, size.X*size.Y)
	for i := range mask {
		mask[i] = pix[4*i+3]
	}
	w.mask, b.maskOf, b.maskSize = mask, idle, size
}
