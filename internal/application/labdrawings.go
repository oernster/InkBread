package application

import (
	"math"
	"strings"

	"remarkablepro-common/application/leaves"

	"inkbread/internal/domain/dough"
)

// percents are parts of a dough as bars beside the flour, every bar on one scale.
func percents(of []weighing, left, top float64) leaves.Drawing {
	const tail, mid, px, big, deepest, share, edge, least = 380, 170, 38, 44, 96, .64, 4, 6
	return func(r leaves.Room) (out []leaves.Mark) {
		each := r.H / float64(len(of))
		for i, p := range of {
			y := each * (float64(i) + .5)
			deep := min(each*share, deepest)
			out = append(append(out, barName(r, p.name, y, px, left-14, each)...), leaves.Box(left, y-deep/2, max(least, (r.W-left-tail)*p.percent/top), deep, p.fill, edge),
				text(percentSaid(p.percent), r.W, y+14, big, leaves.End, leaves.Bold, mid-10), text(gramsSaid(p.grams), r.W-mid, y+13, px-2, leaves.End, leaves.Plain, tail-mid-14))
		}
		return out
	}
}

// largest is the most that any part has in percent.
func largest(of []weighing) (top float64) {
	for _, p := range of {
		top = max(top, p.percent)
	}
	return top
}

// barName is a name before a bar about y, on two lines where one does not hold it and the row is tall enough. What still
// does not go on is left out behind three points: a reader's names are of any length.
func barName(r leaves.Room, name string, y float64, px int, room, tall float64) []leaves.Mark {
	const least, apart, drop, small = 30, 34, 13, 10
	line := func(words string, y float64, px int) leaves.Mark {
		return leaves.Text{Words: words, Y: y, Px: px, Least: least, Room: room, Cut: true}
	}
	if words := strings.Fields(name); len(words) > 1 && tall >= apart+apart && r.Width(strings.Join(words, " "), least, leaves.Plain) > room {
		n := 1
		for r.Width(strings.Join(words[:n+1], " "), least, leaves.Plain) <= room {
			n++
		}
		return []leaves.Mark{line(strings.Join(words[:n], " "), y-apart/2+small, least), line(strings.Join(words[n:], " "), y+apart/2+small, least)}
	}
	return []leaves.Mark{line(name, y+drop, px)}
}

// weights are weights as bars with no share of anything.
func weights(of []weighing) leaves.Drawing {
	rows := make([]across, len(of))
	fills := make([]leaves.Fill, len(of))
	for i, p := range of {
		rows[i], fills[i] = across{name: p.name, said: gramsSaid(p.grams), value: p.grams}, p.fill
	}
	return func(r leaves.Room) (out []leaves.Mark) {
		const left, right, share, deepest, edge, px, drop, gap = 260, 200, .6, 96, 4, 38, 13, 14
		top := 1.0
		for _, p := range rows {
			top = max(top, p.value)
		}
		each := r.H / float64(len(rows))
		for i, p := range rows {
			mid, deep := each*(float64(i)+.5), min(each*share, deepest)
			long := (r.W - left - right) * p.value / top
			out = append(out, text(p.name, 0, mid+drop, px, leaves.Start, leaves.Plain, left-gap), leaves.Box(left, mid-deep/2, long, deep, fills[i], edge), text(p.said, left+long+gap, mid+drop, px, leaves.Start, leaves.Bold, right-gap))
		}
		return out
	}
}

// twice are weights as they are and as they are wanted.
func twice(of []weighing, times float64) leaves.Drawing {
	const tail, head, over, px, small, edge, least = 330, 40, 52, 40, 36, 4, 6
	top := 1.0
	for _, p := range of {
		top = max(top, p.grams, p.grams*times)
	}
	return func(r leaves.Room) (out []leaves.Mark) {
		each := r.H / float64(len(of))
		for i, p := range of {
			y := each * float64(i)
			out = append(out, text(p.name, 0, y+head, px, leaves.Start, leaves.Bold, r.W))
			deep := (each - over - 14) / 2
			for j, v := range []struct {
				tag   string
				of    float64
				fill  leaves.Fill
				looks leaves.Looks
			}{{"now ", p.grams, white, leaves.Plain}, {"wanted ", p.grams * times, p.fill, leaves.Bold}} {
				at := y + over + deep*float64(j)
				out = append(out, leaves.Box(0, at, max(least, (r.W-tail)*v.of/top), deep-6, v.fill, edge), text(v.tag+gramsSaid(v.of), r.W, at+deep/2+9, small, leaves.End, v.looks, tail-14))
			}
		}
		return out
	}
}

// parted is the flour and the water of a dough, each in what the preferment holds and what is still to add.
func parted(of dough.Parted) leaves.Drawing {
	return func(r leaves.Room) (out []leaves.Mark) {
		const gap, name, over, under, px, small, edge, apart = 30, 40, 56, 130, 40, 38, 5, 24
		deep, top := (r.H-gap)/2, max(of.Flour+of.FlourLeft, of.Water+of.WaterLeft)
		for i, p := range []struct {
			name       string
			held, left float64
			fill       leaves.Fill
		}{{"flour", of.Flour, of.FlourLeft, flourFill}, {"water", of.Water, of.WaterLeft, waterFill}} {
			y, unit := (deep+gap)*float64(i), (r.W-10)/top
			held, left := gramsSaid(p.held), gramsSaid(p.left)+" still to add"
			first := r.Width(held, small, leaves.Bold) + apart
			ends := min(r.W, max((p.held+p.left)*unit, first+r.Width(left, small, leaves.Bold)))
			out = append(out, text(p.name+", "+gramsSaid(p.held+p.left)+" in all", 0, y+name, px, leaves.Start, leaves.Bold, r.W),
				leaves.Box(0, y+over, p.held*unit, deep-under, yeastFill, edge), leaves.Box(p.held*unit, y+over, p.left*unit, deep-under, p.fill, edge),
				text(held, 0, y+deep-32, small, leaves.Start, leaves.Bold, 0), text(left, ends, y+deep-32, small, leaves.End, leaves.Bold, r.W-first))
		}
		return out
	}
}

// heldOver is a preferment that holds more than the whole dough may.
func heldOver(what string, held, whole float64) leaves.Drawing {
	return func(r leaves.Room) (out []leaves.Mark) {
		const tail, name, over, under, px, edge = 230, 44, 60, 110, 40, 5
		for i, p := range []struct {
			name string
			of   float64
			fill leaves.Fill
		}{{what + " in the preferment", held, yeastFill}, {what + " in the whole dough", whole, waterFill}} {
			y, deep, long := r.H/2*float64(i), r.H/2-under, (r.W-tail)*p.of/held
			out = append(out, text(p.name, 0, y+name, px, leaves.Start, leaves.Bold, r.W), leaves.Box(0, y+over, long, deep, p.fill, edge), text(gramsSaid(p.of), long+20, y+over+deep/2+14, px, leaves.Start, leaves.Bold, tail-20))
		}
		return out
	}
}

// jars is a starter before its feeding and after it, the parts to scale by weight.
func jars(kept float64, of dough.Fed) leaves.Drawing {
	return func(r leaves.Room) (out []leaves.Mark) {
		const foot, head, air, edge, thin, px, small, apart = 116, 20, 40, 6, 3, 38, 34, 16
		wide, high := min(r.W*.2, r.H*.42), r.H-foot
		type part struct {
			name string
			of   float64
			fill leaves.Fill
		}
		first := part{"kept", kept, yeastFill}
		for i, jar := range []struct {
			title string
			parts []part
		}{{"kept: " + gramsSaid(kept), []part{first}}, {"fed: " + gramsSaid(of.All), []part{first, {"flour", of.Flour, flourFill}, {"water", of.Water, waterFill}}}} {
			x := r.W * (.2 + .47*float64(i))
			at, above := head+high-3, math.Inf(1)
			for _, p := range jar.parts {
				deep := p.of / of.All * (high - air)
				label := min(at-deep/2+12, above-small-4) // thin layers keep their names apart
				above = label
				out = append(out, leaves.Box(x-wide/2+3, at-deep, wide-6, deep, p.fill, thin), text(p.name+" "+gramsSaid(p.of), x+wide/2+apart, label, small, leaves.Start, leaves.Plain, r.W*.47-wide/2-2*apart-wide/2*float64(1-i)))
				at -= deep
			}
			out = append(out, line([][2]float64{{x - wide/2, head}, {x - wide/2, head + high}, {x + wide/2, head + high}, {x + wide/2, head}}, "", edge), text(jar.title, x, r.H-26, px, leaves.Middle, leaves.Bold, r.W*.4))
		}
		y := r.H * .22
		return append(out, arrow([][2]float64{{r.W*.2 + wide*.75, y}, {r.W*.67 - wide*.75, y}}, "", 7)...)
	}
}

// degree is something with its warmth in degrees Celsius.
type degree struct {
	name string
	of   float64
}

// glasses is a thermometer for each part, the last one wider: it is what is asked for.
func glasses(of []degree) leaves.Drawing {
	return func(r leaves.Room) (out []leaves.Mark) {
		const over, under, most, every, usual, wider, edge, inside, bulb, px, big, name = 60, 118, 40, 10, 17, 26, 5, 7, 14, 38, 44, 38
		each, foot := r.W/float64(len(of)), r.H-under
		at := func(t float64) float64 { return foot - t/most*(foot-over) }
		for i, d := range of {
			x, half, size, looks := each*(float64(i)+.5), float64(usual), px, leaves.Plain
			fill := leaves.Fill{Hue: leaves.Red}
			switch {
			case d.name == "water":
				fill = waterFill
			case d.name == "mixing":
				fill = leaves.Fill{Hue: leaves.Orange}
			}
			if i == len(of)-1 {
				half, size, looks = wider, big, leaves.Bold
			}
			out = append(out, leaves.Box(x-half, over-10, 2*half, foot-over+20, white, edge), leaves.Box(x-half+inside, at(d.of), 2*half-2*inside, foot-at(d.of)+14, fill, 0), leaves.Disc{X: x, Y: foot + 24, R: half + bulb, Fill: fill, Edge: edge})
			for t := 0.0; t <= most; t += every {
				out = append(out, leaves.Line(x+half, at(t), x+half+14, at(t), 3, ""))
			}
			out = append(out, text(warmSaid(d.of), x, over-28, size, leaves.Middle, leaves.Bold, each-8), text(d.name, x, r.H-14, name, leaves.Middle, looks, each-8))
		}
		return out
	}
}

// shrunk is a dough beside the loaf it became, with what is gone dashed over it.
func shrunk(raw, baked float64) leaves.Drawing {
	return func(r leaves.Room) (out []leaves.Mark) {
		const under, half, edge, px, small, name = 116, .32, 5, 44, 36, 38
		top := max(raw, baked)
		each, foot, high := r.W/2, r.H-under, r.H-under-20
		for i, p := range []struct {
			name string
			of   float64
			fill leaves.Fill
		}{{"dough", raw, flourFill}, {"loaf, cooled", baked, crustFill}} {
			x, deep := each*(float64(i)+.5), high*p.of/top
			out = append(out, leaves.Box(x-each*half, foot-deep, 2*each*half, deep, p.fill, edge))
			if gone := raw - baked; i == 1 && gone > 0 {
				y, l, w := foot-high*raw/top, x-each*half, 2*each*half
				out = append(out, leaves.Poly{At: [][2]float64{{l, foot - deep}, {l, y}, {l + w, y}, {l + w, foot - deep}}, Edge: 4, Dash: [2]float64{14, 10}})
				if words := gramsSaid(gone) + " gone"; foot-deep-y > small+16 {
					out = append(out, text(words, x, (foot-deep+y)/2+13, small, leaves.Middle, leaves.Plain, w-10))
				}
			}
			out = append(out, text(gramsSaid(p.of), x, r.H-62, px, leaves.Middle, leaves.Bold, each), text(p.name, x, r.H-16, name, leaves.Middle, leaves.Plain, each))
		}
		return out
	}
}

// pieced are pieces of a dough, one round each, with what is over as a small one.
func pieced(pieces int, each, over float64) leaves.Drawing {
	return func(r leaves.Room) (out []leaves.Mark) {
		const px, under, share, edge, least = 38, 60, .42, 4, 8
		n := pieces
		if over > 0 {
			n++
		}
		across := max(1, int(math.Ceil(math.Sqrt(float64(n)*r.W/(r.H-under)))))
		down := (n + across - 1) / across
		wide, deep := r.W/float64(across), (r.H-under)/float64(down)
		radius := min(wide, deep) * share
		for i := range n {
			x, y, size, fill := wide*(float64(i%across)+.5), deep*(float64(i/across)+.5), radius, flourFill
			if i == pieces {
				size, fill = max(least, radius*math.Cbrt(over/each)), restFill
			}
			out = append(out, leaves.Disc{X: x, Y: y, R: size, Fill: fill, Edge: edge})
		}
		said := count(pieces, "piece") + " of " + gramsSaid(each)
		if over > 0 {
			said += "; the crossed one is what is over"
		}
		return append(out, text(said, 0, r.H-14, px, leaves.Start, leaves.Plain, r.W))
	}
}

// protein is a line of proteins with the two flours and the one that is wanted marked on it.
func protein(first, second, aim float64) leaves.Drawing {
	return func(r leaves.Room) (out []leaves.Mark) {
		const side, up, tick, down, px, name, size, row, apart = 40, 90, 14, 54, 34, 36, 20, 42, 150
		lo, hi := math.Floor(min(first, second, aim))-1, math.Ceil(max(first, second, aim))+1
		lo = max(0, lo)
		at := func(v float64) float64 { return side + (v-lo)/(hi-lo)*(r.W-2*side) }
		y := r.H - up
		out = append(out, leaves.Line(at(lo), y, at(hi), y, 5, ""))
		every := math.Ceil((hi - lo) / 7)
		for v := lo; v <= hi; v += every {
			out = append(out, leaves.Line(at(v), y, at(v), y+tick, 4, ""), text(percentSaid(v), at(v), y+down, px, leaves.Middle, leaves.Plain, 0))
		}
		var stood []float64
		for _, m := range []struct {
			of    float64
			shape leaves.Shape
			hue   string
			name  string
			looks leaves.Looks
		}{{second, leaves.Square, leaves.Orange, "second", leaves.Plain}, {aim, leaves.Diamond, leaves.Green, "wanted", leaves.Bold}, {first, leaves.Round, leaves.Yellow, "first", leaves.Plain}} {
			anchor, x := leaves.Middle, at(m.of)
			if x < 2*side {
				anchor, x = leaves.Start, x-size
			} else if x > r.W-2*side {
				anchor, x = leaves.End, x+size
			}
			out = append(append(out, leaves.Dot(at(m.of), y, m.shape, m.hue, size)...), text(m.name, x, y-32-row*float64(near(stood, x, apart)), name, anchor, m.looks, 0))
			stood = append(stood, x)
		}
		return out
	}
}

// near is how many names stand so near to a place that another one there has to go over them.
func near(stood []float64, x, apart float64) (over int) {
	for _, s := range stood {
		if math.Abs(s-x) < apart {
			over++
		}
	}
	return over
}

// blended is a bag of two flours over the line of their proteins.
func blended(share float64, line leaves.Drawing) leaves.Drawing {
	return func(r leaves.Room) (out []leaves.Mark) {
		const head, over, high, down, px, edge = 40, 60, .26, 44, 38, 5
		bar, cut := r.H*high, r.W*share
		out = append(out, text("One bag of two flours", 0, head, px, leaves.Start, leaves.Bold, r.W), leaves.Box(0, over, cut, bar, flourFill, edge), leaves.Box(cut, over, r.W-cut, bar, crustFill, edge),
			text(percentSaid(100*share)+" of the first", 0, over+bar+down, px, leaves.Start, leaves.Bold, r.W/2-10), text(percentSaid(100-100*share)+" of the second", r.W, over+bar+down, px, leaves.End, leaves.Bold, r.W/2-10))
		return append(out, line(r)...)
	}
}

// scales are grams over ounces and degrees Celsius over Fahrenheit, with what is set marked on both.
func scales(g, c float64) leaves.Drawing {
	return func(r leaves.Room) (out []leaves.Mark) {
		const gap, side, right, deep, tick, up, down, title, px, edge, red = 50, 40, 90, 26, 44, 56, 78, 38, 34, 4, 9
		tops := []float64{500, 2000, 5000, 20000}
		top := tops[len(tops)-1]
		for i := len(tops) - 1; i >= 0 && g <= tops[i]; i-- {
			top = tops[i]
		}
		ounces, parts := leaves.Nice(dough.Ounces(top) * .8)
		half := (r.H - gap) / 2
		for j, s := range []struct {
			title      string
			top, value float64
			above      []float64
			below      []float64
			back       func(float64) float64
		}{
			{"grams over ounces", top, g, leaves.Ticks(top, 5), leaves.Ticks(ounces, parts), dough.Grams},
			{"degrees Celsius over Fahrenheit", 300, c, leaves.Ticks(300, 6), []float64{100, 200, 300, 400, 500}, dough.Celsius},
		} {
			y := (half + gap) * float64(j)
			mid := y + half*.6
			at := func(v float64) float64 { return side + v/s.top*(r.W-right) }
			out = append(out, text(s.title, 0, y+title, title, leaves.Start, leaves.Bold, r.W), leaves.Box(at(0), mid-deep, at(s.top)-at(0), deep, leaves.Fill{Hue: leaves.Yellow}, edge), leaves.Box(at(0), mid, at(s.top)-at(0), deep, leaves.Fill{Hue: leaves.Cyan}, edge))
			for _, v := range s.above {
				out = append(out, leaves.Line(at(v), mid-tick, at(v), mid, edge, ""), text(leaves.Exact(v), at(v), mid-up, px, leaves.Middle, leaves.Plain, 0))
			}
			for _, v := range s.below {
				if x := at(s.back(v)); x <= at(s.top) {
					out = append(out, leaves.Line(x, mid, x, mid+tick, edge, ""), text(leaves.Exact(v), x, mid+down, px, leaves.Middle, leaves.Plain, 0))
				}
			}
			out = append(out, leaves.Line(at(s.value), mid-tick, at(s.value), mid+tick, red, leaves.Red))
		}
		return out
	}
}
