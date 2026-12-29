package application

import "remarkablepro-common/application/leaves"

// sign is a small drawing for a tool of the bench, by its place there, about the middle of its box.
func sign(n int, x, y, w, h float64) []leaves.Mark {
	const wide, tall = 300, 190 // what each is drawn within
	s := min(w/wide, h/tall)
	of := []func() []leaves.Mark{
		func() []leaves.Mark { return lying(s, []float64{1, .7, .2}, flourFill, waterFill, yeastFill) },
		func() []leaves.Mark { return twoLoaves(s, .6, 1, leaves.Yellow, leaves.Yellow) },
		func() []leaves.Mark { return jar(s, 110, 20) }, func() []leaves.Mark { return jar(s, 130, 40) },
		func() []leaves.Mark { return thermometer(s) },
		func() []leaves.Mark { return twoLoaves(s, 1, .82, leaves.Yellow, leaves.Orange) },
		func() []leaves.Mark {
			return lying(s, []float64{.66, .34, 1}, flourFill, crustFill, leaves.Fill{Hue: leaves.Green, Pattern: "upright"})
		},
		func() []leaves.Mark { return balance(s) },
	}[n]()
	return leaves.Shifted(of, x+w/2, y+h/2)
}

// lying are three bars, each so much of the widest.
func lying(s float64, of []float64, fills ...leaves.Fill) (out []leaves.Mark) {
	for i, p := range of {
		out = append(out, leaves.Box(-130*s, (-78+56*float64(i))*s, 260*s*p, 44*s, fills[i], 4))
	}
	return out
}

// twoLoaves are two half rounds of two sizes.
func twoLoaves(s, first, second float64, hues ...string) (out []leaves.Mark) {
	for i, size := range []float64{first, second} {
		x := (-75 + 145*float64(i)) * s
		at := arc(x, 60*s, 62*s*size, 110*s*size, 180, 360)
		out = append(out, filled(append(at, at[0]), leaves.Fill{Hue: hues[i]}, 5))
	}
	return out
}

// jar is one half full, its seed at the foot.
func jar(s, deep, top float64) []leaves.Mark {
	return []leaves.Mark{
		leaves.Box(-60*s, -top*s, 120*s, deep*s, gasFill, 3), leaves.Box(-60*s, 45*s, 120*s, 45*s, yeastFill, 3),
		line([][2]float64{{-64 * s, -90 * s}, {-64 * s, 92 * s}, {64 * s, 92 * s}, {64 * s, -90 * s}}, "", 6),
	}
}

func thermometer(s float64) []leaves.Mark {
	red := leaves.Fill{Hue: leaves.Red}
	return []leaves.Mark{leaves.Box(-16*s, -90*s, 32*s, 140*s, white, 5), leaves.Box(-8*s, -20*s, 16*s, 74*s, red, 0), leaves.Disc{Y: 66 * s, R: 28 * s, Fill: red, Edge: 5}}
}

func balance(s float64) []leaves.Mark {
	out := []leaves.Mark{leaves.Line(-110*s, -50*s, 110*s, -50*s, 8, ""), leaves.Line(0, -80*s, 0, 80*s, 8, ""), leaves.Line(-60*s, 80*s, 60*s, 80*s, 8, "")}
	for _, x := range []float64{-95 * s, 95 * s} {
		pan := arc(x, -10*s, 46*s, 34*s, 0, 180)
		out = append(out, filled(append(pan, pan[0]), leaves.Fill{Hue: leaves.Yellow}, 5), leaves.Line(x, -50*s, x, -10*s, 4, ""))
	}
	return out
}
