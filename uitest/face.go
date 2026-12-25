package uitest

import (
	"bytes"
	"fmt"
	"sync"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/gofont/goregular"
)

// goRegular is Go Regular's source, parsed once for every test: parsing is
// most of what making a face costs.
var goRegular = sync.OnceValue(func() *text.GoTextFaceSource {
	s, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		panic(fmt.Sprintf("uitest: Go Regular doesn't parse: %v", err)) // bundled, it always does
	}
	return s
})

// Face returns Go Regular, the font the library's themes use, at size
// pixels: a face for tests that lay out or draw text with no theme, or
// measure what a theme's text takes. Every face it returns shares one
// source.
func Face(size float64) *text.GoTextFace {
	return &text.GoTextFace{Source: goRegular(), Size: size}
}
