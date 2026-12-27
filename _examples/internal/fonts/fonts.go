// Package fonts gives the examples Go Regular, the face the library's
// themes use, parsed once.
package fonts

import (
	"bytes"
	"sync"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/gofont/goregular"
)

var goRegular = sync.OnceValue(func() *text.GoTextFaceSource {
	s, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		panic(err) // bundled with the program, it always parses
	}
	return s
})

// Regular returns Go Regular at size pixels.
func Regular(size float64) text.Face {
	return &text.GoTextFace{Source: goRegular(), Size: size}
}
