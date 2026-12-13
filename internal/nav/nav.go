// Package nav finds the rectangle nearest another a way on the screen, as
// the keys and the gamepads move the focus from widget to widget, and a
// drag from drop target to drop target.
package nav

import "image"

// Nearest returns the candidate nearest to from the way way points, and
// whether one lies that way. way is a step on the screen, each coordinate
// -1, 0 or 1; rect gives a candidate's rectangle, and whether it is one to
// go to. For the four sides it follows the rules of Android's focus search:
// a candidate must lie beyond from's edge that way; one overlapping from's
// row (or column, going up or down) wins over one beside it; among those,
// the nearest wins, by 13 times the square of the distance along the way
// plus the square of the offset across it, so a candidate straight ahead
// beats a nearer one off to the side. For the diagonals it takes the
// nearest candidate whose center lies in that quarter. Ties go to the
// earlier candidate.
func Nearest[T any](from image.Rectangle, way image.Point, candidates []T, rect func(T) (image.Rectangle, bool)) (T, bool) {
	var best T
	found, bestInBeam, bestScore := false, false, 0
	for _, c := range candidates {
		dst, ok := rect(c)
		if !ok {
			continue
		}
		ok, inBeam, score := Score(from, dst, way)
		if !ok {
			continue
		}
		if !found || (inBeam && !bestInBeam) || (inBeam == bestInBeam && score < bestScore) {
			best, found, bestInBeam, bestScore = c, true, inBeam, score
		}
	}
	return best, found
}

// Score reports whether dst lies the way way points from src, whether it
// overlaps src's row or column across way, and its distance score, lower
// being nearer (Nearest).
func Score(src, dst image.Rectangle, way image.Point) (ok, inBeam bool, score int) {
	sc, dc := center(src), center(dst)
	dx, dy := dc.X-sc.X, dc.Y-sc.Y
	rows := dst.Min.Y < src.Max.Y && dst.Max.Y > src.Min.Y
	cols := dst.Min.X < src.Max.X && dst.Max.X > src.Min.X
	var major, minor int
	switch way {
	case image.Pt(1, 0):
		ok = (src.Min.X < dst.Min.X || src.Max.X <= dst.Min.X) && src.Max.X < dst.Max.X
		major, minor, inBeam = max(0, dst.Min.X-src.Max.X), dy, rows
	case image.Pt(-1, 0):
		ok = (src.Max.X > dst.Max.X || src.Min.X >= dst.Max.X) && src.Min.X > dst.Min.X
		major, minor, inBeam = max(0, src.Min.X-dst.Max.X), dy, rows
	case image.Pt(0, 1):
		ok = (src.Min.Y < dst.Min.Y || src.Max.Y <= dst.Min.Y) && src.Max.Y < dst.Max.Y
		major, minor, inBeam = max(0, dst.Min.Y-src.Max.Y), dx, cols
	case image.Pt(0, -1):
		ok = (src.Max.Y > dst.Max.Y || src.Min.Y >= dst.Max.Y) && src.Min.Y > dst.Min.Y
		major, minor, inBeam = max(0, src.Min.Y-dst.Max.Y), dx, cols
	default: // a diagonal: the quarter it points to; no way: none
		return dx*way.X > 0 && dy*way.Y > 0, false, dx*dx + dy*dy
	}
	return ok, inBeam, 13*major*major + minor*minor
}

func center(r image.Rectangle) image.Point {
	return image.Pt((r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y)/2)
}
