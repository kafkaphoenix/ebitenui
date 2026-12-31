# Image

`image` has what widgets draw with: nine-slices, for backgrounds, borders and button faces, and the clipping and masks that keep content inside its place.

```go
panel := image.NewNineSliceRounded(fill, 6, border, 2)                      // drawn from colors
button := image.NewNineSlice(buttonImage, [3]int{8, 32, 8}, [3]int{8, 16, 8}) // cut from an image
```

## Nine-slices

A `NineSlice` is an image that stretches to any size while its corners and edges stay as they are: the corners are drawn as they are, the edges stretch one way and the middle both.

| Constructor | Makes |
|---|---|
| `NewNineSliceColor` | A plain color |
| `NewBorderedNineSliceColor` | A color with a border |
| `NewAdvancedNineSliceColor` | A color with a border of a width for each side (`NewBorder`) |
| `NewNineSliceRounded` | A color with round corners, and a border or none |
| `NewNineSlice` | Your image, cut into three columns and three rows |
| `NewNineSliceBorder`, `NewNineSliceSimple` | Your image, cut with one width for every edge |
| `NewBorderedNineSliceImage`, `NewAdvancedNineSliceImage` | Your image with a border drawn around it |
| `NewFixedNineSlice` | Your image at its own size, not stretched |

`Draw` draws one at a size. Placed at whole pixels, as widgets place them, its nine parts are drawn in one call. Scaled, turned or at a fraction of a pixel, it is drawn part by part, so no part takes its neighbors' pixels at its edges. Below `MinSize`, the corners overlap.

## Clipping and masks

Content larger than its place, as in a scroll container or a text input, is drawn in one of two ways.

- **Clipped.** `Clip` returns the part of the screen inside a rectangle, to draw on directly. It needs no image of its own.
- **Through a mask.** `MaskedRenderBuffer.DrawIn` draws the content and the mask on two images the size of the place, then the content through the mask onto the screen. It is for a mask with a shape, such as round corners.

A mask of one opaque color lets everything through (`NineSlice.Covers`), so `DrawClipped` draws the same without the two images. The images of a `MaskedRenderBuffer` are kept from frame to frame, and `Release` gives them back once the widget stops showing.

`BufferedImage` is an image kept while its size stays the same and made again when it changes.

## Files

| File | Contents |
|---|---|
| `nineslice.go` | `NineSlice`, its constructors and `Draw`; `Border`; `NewImageColor` |
| `nineslice_rounded.go` | `NewNineSliceRounded` |
| `buffer.go` | `BufferedImage`, `MaskedRenderBuffer`, `Clip` |
