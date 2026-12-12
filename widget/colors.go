package widget

import "image/color"

// toNRGBA returns c as a color.NRGBA.
func toNRGBA(c color.Color) color.NRGBA {
	n, _ := color.NRGBAModel.Convert(c).(color.NRGBA)
	return n
}
