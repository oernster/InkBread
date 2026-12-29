package application

import (
	"math"

	"remarkablepro-common/application/leaves"
)

// looksAt are what each of the senses looks at, in their order: a whole loaf for its crust, a slice for its crumb
// and one bitten into for its flavour.
var looksAt = []leaves.Drawing{wholeLoaf, slice, bitten}

// centred is how large a drawing of the width and height given stands in its box and where its foot is.
func centred(r leaves.Room, wide, tall float64) (scale, middle, foot float64) {
	const air = 12
	s := min((r.W-2*air)/wide, (r.H-2*air)/tall)
	return s, r.W / 2, r.H/2 + s*tall/2
}

// wholeLoaf is a round loaf from the side with three cuts in its crust.
func wholeLoaf(r leaves.Room) (out []leaves.Mark) {
	const wide, tall, edge, cut, lean, over = 400, 190, 6, 5, 34, 86
	s, x, foot := centred(r, wide, tall)
	at := arc(x, foot, s*wide/2, s*tall, 180, 360)
	out = append(out, filled(append(at, at[0]), leaves.Fill{Hue: leaves.Orange, Pattern: "dots"}, edge))
	for i := range 3 {
		mid := x + s*over*float64(i-1)
		leaf := arc(mid, foot-s*tall*.62, s*13, s*tall*.22, 0, 360)
		for k := range leaf { // each leans
			leaf[k][0] -= (leaf[k][1] - (foot - s*tall*.62)) / (s * tall * .22) * s * lean / 2
		}
		out = append(out, filled(leaf, leaves.Fill{Hue: leaves.Yellow}, cut))
	}
	return out
}

// slice is one with its holes.
func slice(r leaves.Room) []leaves.Mark {
	const wide, tall, side, holes, least, more, inside, lowest = 320, 200, 150, 24., 4, 10, .9, 3
	s, x, foot := centred(r, wide, tall)
	out := loaf(x-s*wide/2, foot, s*wide, s*tall, s*side, leaves.Fill{Hue: leaves.Yellow}, 0)
	for i := range int(holes) {
		// Strewn with no chance in it: along by the golden ratio, up by even steps.
		along, up := math.Mod(float64(i)*.618034+.21, 1), (float64(i)+lowest)/(holes+lowest)
		size := s * (least + more*math.Mod(float64(i)*.5698+.3, 1))
		out = append(out, leaves.Disc{X: x + s*wide*(along-.5)*inside, Y: foot - s*side*up*inside, R: size, Fill: white, Edge: 3})
	}
	return out
}

// bitten is a slice with two bites gone from its corner.
func bitten(r leaves.Room) []leaves.Mark {
	const wide, tall, side, edge, small, points = 320, 200, 150, 5, 46, 20
	s, x, foot := centred(r, wide, tall)
	left, right := x-s*wide/2, x+s*wide/2
	at := [][2]float64{{left, foot}}
	// The top as far as the first bite, then both bites, then the rest of the side.
	first, second := [2]float64{right - s*small*.4, foot - s*side}, [2]float64{right - s*small*.1, foot - s*(side-small*1.5)}
	size := s * small
	for i := range points + 1 {
		a := float64(i) / points
		px := left + a*(first[0]-size-left)
		of := 2*(px-left)/(s*wide) - 1
		at = append(at, [2]float64{px, foot - s*(side+(tall-side)*(1-of*of))})
	}
	// They meet at 119 degrees of the first and 219 of the second.
	at = append(at, arc(first[0], first[1], size, size, 195, 119)...)
	at = append(at, arc(second[0], second[1], size, size, 219, 85)...)
	at = append(at, [2]float64{right, foot}, [2]float64{left, foot})
	return []leaves.Mark{filled(at, leaves.Fill{Hue: leaves.Yellow}, edge)}
}
