package main

import (
	"bytes"
	"fmt"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

const (
	fontFaceRegular = "assets/fonts/notosans-regular.ttf"
	fontFaceBold    = "assets/fonts/notosans-bold.ttf"
)

type fonts struct {
	face         *text.Face
	titleFace    *text.Face
	bigTitleFace *text.Face
	toolTipFace  *text.Face
}

func loadFonts() (*fonts, error) {
	fontFace, err := loadFont(fontFaceRegular, 20)
	if err != nil {
		return nil, err
	}

	titleFontFace, err := loadFont(fontFaceBold, 24)
	if err != nil {
		return nil, err
	}

	bigTitleFontFace, err := loadFont(fontFaceBold, 28)
	if err != nil {
		return nil, err
	}

	toolTipFace, err := loadFont(fontFaceRegular, 15)
	if err != nil {
		return nil, err
	}

	return &fonts{
		face:         &fontFace,
		titleFace:    &titleFontFace,
		bigTitleFace: &bigTitleFontFace,
		toolTipFace:  &toolTipFace,
	}, nil
}

// loadFont returns the embedded font at path at size pixels.
func loadFont(path string, size float64) (text.Face, error) {
	b, err := embeddedAssets.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	s, err := text.NewGoTextFaceSource(bytes.NewReader(b))
	if err != nil {
		return nil, fmt.Errorf("parsing %s: %w", path, err)
	}
	return &text.GoTextFace{Source: s, Size: size}, nil
}
