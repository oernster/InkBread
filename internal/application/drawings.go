package application

import (
	"math"

	"remarkablepro-common/application/leaves"
)

// steady are numbers from 0 to 1 that never fall in line: the nth of a golden row, for what is strewn in a drawing.
func steady(n int, row float64) float64 { return math.Mod(float64(n)*.618034+row, 1) }

// kernelDrawn is a grain of wheat cut lengthwise with its parts named (FR-039).
func kernelDrawn(r leaves.Room) (out []leaves.Mark) {
	const hairs, turn, ten = 9, 40, 10
	x, tall := r.W/2, r.H*.42
	wide, y := min(tall*.62, r.W*.18), r.H*.54
	for i := range hairs {
		a := float64(ten*i - turn)
		out = append(out, leaves.Line(x+a*wide/130, y-tall+14, x+a*wide/60, y-tall-r.H*.07, 4, ""))
	}
	out = append(out, filled(oval(x, y, wide, tall), leaves.Fill{Hue: leaves.Orange}, 6), filled(oval(x, y, wide*.87, tall*.92), flourFill, 4), filled(oval(x, y, wide*.78, tall*.865), white, 4),
		filled(oval(x-wide*.26, y+tall*.66, wide*.42, tall*.2), leaves.Fill{Hue: leaves.Green, Pattern: "up"}, 5))
	return append(out, leaves.Named(r, []leaves.Label{
		{Words: "bran: the hard outer layers", To: [2]float64{x - wide*.93, y - tall*.2}}, {Words: "germ: the young plant", To: [2]float64{x - wide*.3, y + tall*.68}},
		{Words: "brush", Right: true, To: [2]float64{x + 8, y - tall - r.H*.03}}, {Words: "aleurone: the innermost layer of the bran", Right: true, To: [2]float64{x + wide*.82, y - tall*.05}},
		{Words: "endosperm: starch and protein, the white flour", Right: true, To: [2]float64{x + wide*.3, y + tall*.3}},
	}, 10, r.H-6, r.W*.27)...)
}

var (
	stoneTurns = leaves.Fill{Hue: leaves.White, Pattern: "up"}
	stoneLies  = leaves.Fill{Hue: leaves.White, Pattern: "cross"}
	grainFill  = leaves.Fill{Hue: leaves.Yellow}
)

// stones are a pair of millstones cut through the middle (FR-044).
func stones(r leaves.Room) (out []leaves.Mark) {
	const grains = 7
	x, half := r.W/2, r.W*.175
	top, deep := r.H*.4, r.H*.16
	out = append(out, filled([][2]float64{{x - half*.55, r.H * .08}, {x + half*.55, r.H * .08}, {x + half*.16, r.H * .3}, {x - half*.16, r.H * .3}}, grainFill, 5),
		filled([][2]float64{{x - half, top}, {x - .14*half, top}, {x - .14*half, top + deep}, {x - half, top + deep*.86}}, stoneTurns, 5),
		filled([][2]float64{{x + .14*half, top}, {x + half, top}, {x + half, top + deep*.86}, {x + .14*half, top + deep}}, stoneTurns, 5))
	low := top + deep + r.H*.045
	out = append(out, filled([][2]float64{{x - half, low - deep*.1}, {x, low}, {x + half, low - deep*.1}, {x + half, low + deep}, {x - half, low + deep}}, stoneLies, 5),
		leaves.Box(x-9, r.H*.3, 18, low+deep*1.55-r.H*.3, leaves.Fill{Hue: leaves.Grey}, 4))
	for _, s := range []float64{-1, 1} {
		for i := range grains {
			n := float64(i)
			out = append(out, leaves.Disc{X: x + s*half*(.24+.11*n), Y: top + deep + r.H*.012 - n*1.4, R: 7 - n*.6, Fill: grainFill, Edge: 2})
		}
		out = append(out, line([][2]float64{{x + s*half*1.04, top + deep}, {x + s*half*1.2, top + deep*1.3}, {x + s*half*1.24, low + deep*1.2}}, "", 5),
			filled([][2]float64{{x + s*half*1.08, low + deep*1.55}, {x + s*half*1.26, low + deep*1.15}, {x + s*half*1.44, low + deep*1.55}}, white, 4))
	}
	return append(out, leaves.Named(r, []leaves.Label{
		{Words: "hopper with the grain", To: [2]float64{x - half*.3, r.H * .14}}, {Words: "runner stone: it turns", To: [2]float64{x - half*.7, top + deep*.4}}, {Words: "bedstone: it lies still", To: [2]float64{x - half*.8, low + deep*.6}},
		{Words: "spindle", Right: true, To: [2]float64{x, r.H * .335}}, {Words: "grain cut between the stones", Right: true, To: [2]float64{x + half*.8, top + deep + r.H*.008}},
		{Words: "meal runs out", Right: true, To: [2]float64{x + half*1.26, low + deep*1.4}},
	}, 8, r.H-8, r.W*.23)...)
}

// rollers are three pairs with a sieve under each: the way of the grain from left to right.
func rollers(r leaves.Room) (out []leaves.Mark) {
	const pieces, lying = 5, 12
	each := r.W / 3
	for i, pair := range [][2]string{{"first pair", "cracks the grain"}, {"second pair", "crushes the grist further"}, {"last pair", "grinds the husk-free grits"}} {
		n := float64(i)
		x, round, y := each*(n+.5), min(each*.17, r.H*.13), r.H*.28
		fill := white
		if i == 0 {
			fill = leaves.Fill{Hue: leaves.White, Pattern: "upright"}
		}
		for _, s := range []float64{-1, 1} {
			from, to := 340.0, 210.0
			if s < 0 {
				from, to = 200, 330
			}
			out = append(out, leaves.Disc{X: x + s*(round+5), Y: y, R: round, Fill: fill, Edge: 6}, leaves.Disc{X: x + s*(round+5), Y: y, R: 8, Fill: black})
			out = append(out, arrow(arc(x+s*(round+5), y, round*.62, round*.62, from, to), "", 5)...)
		}
		for k := range pieces {
			out = append(out, leaves.Disc{X: x + float64(k-2)*9, Y: r.H*.05 + float64(k%2)*16, R: 8 - 2*n, Fill: grainFill, Edge: 3})
		}
		sieve := y + round + r.H*.1
		for k := range lying {
			out = append(out, leaves.Disc{X: x - round*1.4 + float64(k)*round*.255, Y: sieve - 14 - float64(k%3)*9, R: 5 - n, Fill: grainFill, Edge: 2})
		}
		out = append(out, leaves.Poly{At: [][2]float64{{x - round*1.7, sieve}, {x + round*1.7, sieve}}, Edge: 7, Dash: [2]float64{16, 9}},
			filled([][2]float64{{x - round*.9, sieve + r.H*.13}, {x, sieve + r.H*.045}, {x + round*.9, sieve + r.H*.13}}, white, 4),
			text("flour", x, sieve+r.H*.13+36, 34, leaves.Middle, leaves.Plain, 0), text(pair[0], x, r.H-84, 38, leaves.Middle, leaves.Bold, each-20))
		for k, l := range r.Broken(pair[1], 34, leaves.Plain, each-30) {
			out = append(out, text(l, x, r.H-46+38*float64(k), 34, leaves.Middle, leaves.Plain, each-16))
		}
		if i < 2 {
			on := x + each - round*1.2
			out = append(out, arrow([][2]float64{{x + round*1.8, sieve - 8}, {on, sieve - 8}, {on, r.H * .16}}, "", 5)...)
			out = append(out, text("goes on", x+each/2+round*.3, sieve+34, 30, leaves.Middle, leaves.Plain, each-round*2))
		}
	}
	return out
}

// tandoorDrawn is the oven cut through (FR-046).
func tandoorDrawn(r leaves.Room) (out []leaves.Mark) {
	const coals = 7
	x, round := r.W/2, min(r.W*.165, r.H*.36)
	top, foot := r.H*.1, r.H*.9
	tall := foot - top
	out = append(out, filled([][2]float64{{x - round*.95, top}, {x - round*1.25, top + tall*.35}, {x - round*1.3, foot}, {x + round*1.3, foot}, {x + round*1.25, top + tall*.35}, {x + round*.95, top}}, crustFill, 5),
		filled([][2]float64{{x - round*.5, top}, {x - round*.86, top + tall*.38}, {x - round*.92, foot - 26}, {x + round*.92, foot - 26}, {x + round*.86, top + tall*.38}, {x + round*.5, top}}, white, 5))
	for i := range coals {
		out = append(out, filled(oval(x-round*.62+float64(i)*round*.21, foot-48, round*.12, 16), leaves.Fill{Hue: leaves.Red}, 4))
	}
	for _, s := range []float64{-.5, -.17, .17, .5} {
		a, b := x+s*round, foot-74
		out = append(out, line([][2]float64{{a, b}, {a + 14, b - 26}, {a - 10, b - 50}, {a + 6, b - 82}}, leaves.Red, 7))
	}
	for _, s := range []float64{-1, 1} {
		for k := range 2 {
			n := float64(k)
			out = append(out, filled(oval(x+s*round*(.76+.03*n), top+tall*(.34+.25*n), round*.1, round*.2), grainFill, 5))
		}
	}
	return append(out, leaves.Named(r, []leaves.Label{
		{Words: "clay wall, hot from the fire", To: [2]float64{x - round*1.1, top + tall*.52}}, {Words: "fire on the floor", To: [2]float64{x - round*.3, foot - 48}},
		{Words: "open mouth", Right: true, To: [2]float64{x + round*.1, top + 4}}, {Words: "flat dough stuck to the wall", Right: true, To: [2]float64{x + round*.77, top + tall*.34}},
	}, 8, r.H-8, r.W*.24)...)
}

// heatWays is a loaf in a brick oven with the three ways that heat reaches it; each differs by its line as well as by
// its hue (FR-056).
func heatWays(r leaves.Room) (out []leaves.Mark) {
	const wall, rising, wave = 34, 3, 20
	x := r.W / 2
	foot, round := r.H*.84, min(r.W*.2, r.H*.74)
	vault := append([][2]float64{{x - round*1.2, foot}}, arc(x, r.H*.46, round*1.2, r.H*.42, 180, 360)...)
	out = append(out, leaves.Box(r.W*.23, 4, r.W*.54, foot-4, leaves.Fill{Hue: leaves.White, Pattern: "level"}, 5), filled(append(vault, [2]float64{x + round*1.2, foot}), white, 6),
		leaves.Box(r.W*.23, foot, r.W*.54, wall, leaves.Fill{Hue: leaves.Orange, Pattern: "cross"}, 5))
	wide, tall := round*.5, r.H*.2*1.35
	out = append(out, filled(arc(x, foot-6, wide, tall, 180, 360), grainFill, 6))
	for i := -rising; i <= rising; i++ {
		a := x + float64(i)*wide*.27
		out = append(out, arrow([][2]float64{{a, foot + wall + 26}, {a, foot - 34}}, leaves.Red, 7)...)
	}
	for i := -2; i <= 2; i++ {
		n := float64(i)
		a, top := x+n*wide*.42, r.H*(.1+.025*n*n)
		end := foot - 6 - tall*math.Sqrt(1-n*n*.42*.42) - 16
		out = append(out, leaves.Poly{At: [][2]float64{{a, top}, {a, end}}, Edge: 7, Ink: leaves.Orange, Dash: [2]float64{18, 12}}, line([][2]float64{{a - 12, end - 18}, {a, end}, {a + 12, end - 18}}, leaves.Orange, 7))
	}
	for _, s := range []float64{-1, 1} {
		var at [][2]float64
		for t := range wave {
			at = append(at, [2]float64{x + s*round*.84 + s*16*math.Sin(float64(t)/3), foot - 26 - float64(t)*r.H*.026})
		}
		out = append(out, arrow(at, leaves.Blue, 7)...)
	}
	return append(out, leaves.Named(r, []leaves.Label{
		{Words: "conduction: from the hot floor straight into the loaf", To: [2]float64{x - wide*.54, foot + 10}}, {Words: "radiation: from the hot vault across the air", Right: true, To: [2]float64{x + wide*.42, r.H * .2}},
		{Words: "convection: hot air that moves", Right: true, To: [2]float64{x + round*.84, foot - r.H*.22}},
	}, 20, r.H-4, r.W*.19)...)
}

// glutenDrawn is dough before and after the kneading: long glutenin that links up with round gliadin between (FR-049).
func glutenDrawn(r leaves.Room) (out []leaves.Mark) {
	const gap, under, rows, points = 40, 54, 5, 6
	half := (r.W - gap) / 2
	tall := r.H - under
	for i, title := range []string{"mixed", "kneaded"} {
		x := (half + gap) * float64(i)
		out = append(out, leaves.Box(x, 0, half, tall, white, 4), text(title, x+half/2, r.H-10, 36, leaves.Middle, leaves.Bold, half))
	}
	glutenin := func(at [][2]float64) leaves.Mark { return line(at, leaves.Blue, 9) }
	gliadin := func(x, y float64) leaves.Mark {
		return leaves.Disc{X: x, Y: y, R: 13, Fill: leaves.Fill{Hue: leaves.Red}, Edge: 3}
	}
	const strands, loose, long = 7, 14, 8
	for q := range strands {
		n := float64(q)
		x, y, turn := (.1+.52*steady(q, .3))*half, tall*(.12+.125*n), steady(q, .7)-.5
		at := make([][2]float64, long)
		for k := range at {
			a := float64(k)
			at[k] = [2]float64{x + a*half*.045, y + 16*math.Sin(a*1.4+n) + a*turn*7}
		}
		out = append(out, glutenin(at))
	}
	for q := range loose {
		out = append(out, gliadin((.07+.86*steady(q, .11))*half, (.07+.83*math.Mod(float64(q)*.754878+.2, 1))*tall))
	}
	at := func(q, c int) (x, y float64) {
		return half + gap + 26 + (half-52)*float64(c)/(points-1), 30 + (tall-60)*float64(q)/(rows-1) + 12*math.Sin(float64(c)*1.7+float64(q))
	}
	for q := range rows {
		row := make([][2]float64, points)
		for c := range row {
			row[c][0], row[c][1] = at(q, c)
		}
		out = append(out, glutenin(row))
	}
	for q := range rows - 1 {
		for c := range points {
			ax, ay := at(q, c)
			if (q+c)%2 == 0 {
				bx, by := at(q+1, c)
				out = append(out, line([][2]float64{{ax, ay}, {(ax+bx)/2 + 9, (ay + by) / 2}, {bx, by}}, leaves.Blue, 6), leaves.Box((ax+bx)/2-6, (ay+by)/2-9, 28, 18, grainFill, 3))
			} else if c < points-1 {
				bx, by := at(q+1, c+1)
				out = append(out, gliadin((ax+bx)/2, (ay+by)/2))
			}
		}
	}
	return out
}

// toolsMark tells what the Laboratory holds: bars, a thermometer and a jar.
func toolsMark(r leaves.Room) (out []leaves.Mark) {
	for i, p := range []struct {
		of   float64
		fill leaves.Fill
	}{{1, flourFill}, {.7, waterFill}, {.1, yeastFill}, {.02, saltFill}} {
		out = append(out, leaves.Box(4, r.H*(.06+.23*float64(i)), max(8, r.W*.46*p.of), r.H*.17, p.fill, 4))
	}
	const ticks = 6
	x := r.W * .6
	out = append(out, leaves.Box(x-15, 6, 30, r.H*.72, white, 5), leaves.Box(x-7, r.H*.3, 14, r.H*.5, leaves.Fill{Hue: leaves.Red}, 0), leaves.Disc{X: x, Y: r.H * .84, R: 30, Fill: leaves.Fill{Hue: leaves.Red}, Edge: 5})
	for i := range ticks {
		y := 22 + float64(i)*r.H*.11
		out = append(out, leaves.Line(x+15, y, x+34, y, 4, ""))
	}
	a, wide := r.W*.73, r.W*.22
	return append(out, leaves.Box(a+3, r.H*.3, wide-6, r.H*.62, gasFill, 3), line([][2]float64{{a, 6}, {a, r.H * .92}, {a + wide, r.H * .92}, {a + wide, 6}}, "", 6))
}
