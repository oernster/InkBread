package application

import (
	"fmt"
	"strings"

	"remarkablepro-common/application/leaves"
)

// places are where in the baking a line of the thermometer is told of.
var places = []struct {
	name string
	fill leaves.Fill
}{
	{"dough", waterFill}, {"crumb", flourFill}, {"crust", crustFill}, {"oven", leaves.Fill{Hue: leaves.Red, Pattern: "upright"}},
}

func fillOf(name string) leaves.Fill {
	for _, p := range places {
		if p.name == name {
			return p.fill
		}
	}
	return white
}

// degreesOf says a heat; from which to which for a range.
func degreesOf(least, most float64) string {
	if least == most {
		return leaves.Num(least) + " °C"
	}
	return leaves.Num(least) + " to " + leaves.Num(most) + " °C"
}

// ladder is a thermometer from 20 to 240 °C with a card for each thing that happens (FR-054).
func (b *Book) ladder(r leaves.Room) (out []leaves.Mark) {
	const lo, hi, by, labelled = 20, 240, 20, 40
	const top, under, x, glass, bulb = 30, 74, 120, 44, 40
	foot := r.H - under
	at := func(t float64) float64 { return foot - (t-lo)/(hi-lo)*(foot-top) }
	out = append(out, leaves.Box(x, top-14, glass, foot-top+24, white, 5), leaves.Disc{X: x + glass/2, Y: foot + 34, R: bulb, Fill: leaves.Fill{Hue: leaves.Red}, Edge: 5}, leaves.Box(x+12, foot-6, 20, 24, leaves.Fill{Hue: leaves.Red}, 0))
	for t := lo; t <= hi; t += by {
		y := at(float64(t))
		out = append(out, leaves.Line(x-16, y, x, y, 4, ""))
		if t%labelled == lo {
			out = append(out, text(figure(t), x-24, y+11, 32, leaves.End, leaves.Plain, x-28))
		}
	}
	out = append(out, text("°C", x-24, at(hi)+11, 32, leaves.End, leaves.Plain, x-28))
	const stem, whoRoom, side = 34, 330, 20
	card := float64(x + 130)
	if r.W > r.H {
		card += side
	}
	each := (r.H - 8) / float64(len(b.Sets.Heats))
	for i, h := range b.Sets.Heats {
		mid, y := each*(float64(i)+.5), at((h.Least+h.Most)/2)
		fill := fillOf(h.Where)
		out = append(out, leaves.Box(x+6, min(at(h.Most), y-5), 32, max(10, at(h.Least)-at(h.Most)), fill, 3), line([][2]float64{{x + glass, y}, {x + 74, y}, {card - 26, mid}, {card, mid}}, "", 4),
			leaves.Box(card, mid-each*.4, r.W-card, each*.8, white, 4), leaves.Box(card, mid-each*.4, stem, each*.8, fill, 4),
			text(degreesOf(h.Least, h.Most), card+stem+side, mid-4, 44, leaves.Start, leaves.Bold, 0), text(h.Who, r.W-16, mid-6, 32, leaves.End, leaves.Slanted, whoRoom), text(h.What, card+stem+side, mid+40, 38, leaves.Start, leaves.Plain, r.W-card-stem-2*side))
	}
	return out
}

// moments are the minutes in the oven at which the loaf is drawn.
var moments = []float64{0, 4, 8, 12, 20, 28}

const secondsInMinute = 60

// sixLoaves are one loaf at six moments, drawn to the heights measured (FR-055).
func (b *Book) sixLoaves(r leaves.Room) (out []leaves.Mark) {
	const inWide, inTall, under, side, scaleMost, tallest, oneRow = 6, 3, 100, 45, 7.5, 54, 2.5
	const browned, opens, open, opened = 20, 12, .35, .5
	across := inTall
	if r.W > r.H*oneRow {
		across = inWide
	}
	down := len(moments) / across
	each, deep := r.W/float64(across), r.H/float64(down)
	scale := min((deep-under-side/2)/tallest, scaleMost)
	middle, edge, heat := b.Sets.Curve("height-middle"), b.Sets.Curve("height-side"), b.Sets.Curve("dough-heat")
	for i, m := range moments {
		x, foot := each*float64(i%across), deep*float64(i/across+1)-under
		mid, low := middle.At(m*secondsInMinute), edge.At(m*secondsInMinute)
		fill, said, high := leaves.Fill{Hue: leaves.Yellow}, fmt.Sprintf("%.0f minutes", m), fmt.Sprintf("%.0f mm", mid)
		if m >= browned {
			fill.Hue = leaves.Orange
		}
		if m == 0 {
			said = "into the oven"
		} else {
			high += fmt.Sprintf(", %.0f °C", heat.At(m*secondsInMinute))
		}
		out = append(out, loaf(x+side, foot, each-2*side, mid*scale, low*scale, fill, open+opened*min(m, opens)/opens)...)
		out = append(out, leaves.Line(x+28, foot, x+28, foot-mid*scale, 4, ""), leaves.Line(x+16, foot, x+40, foot, 4, ""), leaves.Line(x+16, foot-mid*scale, x+40, foot-mid*scale, 4, ""),
			text(said, x+each/2, foot+46, 38, leaves.Middle, leaves.Bold, each-6), text(high, x+each/2, foot+86, 34, leaves.Middle, leaves.Plain, each-6))
	}
	return out
}

// heatOfDough is the heat at one point of the dough by the minute.
func (b *Book) heatOfDough() leaves.Drawing {
	const last, boils = 30, 100
	heat := b.Sets.Curve("dough-heat")
	return leaves.Charted(leaves.Axes{X: [2]float64{0, last}, Y: [2]float64{20, 128}, XTicks: []float64{0, 5, 10, 15, 20, 25, 30}, YTicks: []float64{20, 40, 60, 80, 100, 120}, XName: "minutes in the oven", YName: "°C at one point in the dough", Left: 90},
		func(c leaves.Chart, _ leaves.Room) (out []leaves.Mark) {
			at := make([][2]float64, len(heat.X))
			for i, s := range heat.X {
				at[i] = c.At(s/secondsInMinute, heat.Y[i])
			}
			out = append(out, line(at, leaves.Red, 7))
			for _, m := range moments[1:] {
				p := c.At(m, heat.At(m*secondsInMinute))
				out = append(out, leaves.Dot(p[0], p[1], leaves.Round, leaves.Red, 13)...)
			}
			from, to := c.At(0, boils), c.At(last, boils)
			return append(out, leaves.Poly{At: [][2]float64{from, to}, Edge: 4, Dash: [2]float64{14, 10}}, leaves.Text{Words: "water boils", X: from[0] + 12, Y: from[1] - 12, Px: 34, Halo: true})
		})
}

// middles are the three heats of a loaf's middle that a trial timed.
var middles = []struct {
	at int
	keyed
	by float64 // how far under its mark a figure stands
}{
	{90, keyed{leaves.Round, leaves.Cyan, "middle at 90 °C", false}, 56}, {95, keyed{leaves.Square, leaves.Yellow, "middle at 95 °C", false}, -34}, {98, keyed{leaves.Up, leaves.Red, "middle at 98 °C", false}, -34},
}

// untilDone is how many minutes went by until then, in three ovens (FR-057).
func (b *Book) untilDone() leaves.Drawing {
	return leaves.Charted(leaves.Axes{X: [2]float64{190, 250}, Y: [2]float64{14, 32}, XTicks: []float64{200, 220, 240}, YTicks: []float64{15, 20, 25, 30}, XName: "oven, °C", YName: "minutes until the middle was so hot", Left: 90},
		func(c leaves.Chart, _ leaves.Room) (out []leaves.Mark) {
			for _, m := range middles {
				var at [][2]float64
				var said []string
				for _, k := range b.Sets.Core {
					if k.Middle == m.at {
						at, said = append(at, c.At(float64(k.Oven), k.Minutes)), append(said, leaves.Num(k.Minutes))
					}
				}
				out = append(out, line(at, "", 5))
				for i, p := range at {
					out = append(append(out, leaves.Dot(p[0], p[1], m.shape, m.hue, 19)...), leaves.Text{Words: said[i], X: p[0], Y: p[1] + m.by, Px: 34, Anchor: leaves.Middle, Halo: true})
				}
			}
			return out
		})
}

// molecule is that of one smell of the crust without the hydrogen on its carbon (FR-058).
func (b *Book) molecule() leaves.Drawing {
	m := b.Molecules[0]
	var out leaves.Molecule
	at := map[int]int{}
	for _, a := range m.Atoms {
		if a.Sign != "H" {
			at[a.N] = len(out.Atoms)
			out.Atoms = append(out.Atoms, leaves.Atom{Sign: a.Sign, X: a.X, Y: a.Y})
		}
	}
	for _, o := range m.Bonds {
		from, has := at[o.From]
		if to, also := at[o.To]; has && also {
			out.Bonds = append(out.Bonds, leaves.Bond{A: from, B: to, Order: o.Order})
		}
	}
	return out.Draw
}

// firming is how fast one bread grew firm in four ways of keeping, with the spread (FR-059).
func (b *Book) firming(r leaves.Room) (out []leaves.Mark) {
	const most, over, under, tick, side = .62, 54, 74, 14, 40
	each, room := r.H/float64(len(b.Sets.Firming)), r.W-side
	for i, f := range b.Sets.Firming {
		fill := leaves.Fill{Hue: leaves.Orange, Pattern: "dots"}
		if strings.Contains(f.Name, " 8 °C") {
			fill = waterFill
		}
		y, deep := each*float64(i), each-under
		from, to, mid := room*(f.Rate-f.Spread)/most, room*(f.Rate+f.Spread)/most, y+over+deep/2
		out = append(out, text(f.Name, 0, y+40, 38, leaves.Start, leaves.Bold, r.W), leaves.Box(0, y+over, room*f.Rate/most, deep, fill, 4), leaves.Line(from, mid, to, mid, 5, ""))
		for _, x := range []float64{from, to} {
			out = append(out, leaves.Line(x, mid-tick, x, mid+tick, 5, ""))
		}
		out = append(out, text(leaves.Digits(f.Rate, 2), to+tick, mid+13, 38, leaves.Start, leaves.Bold, 0))
	}
	return out
}
