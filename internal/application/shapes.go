package application

import (
	"math"
	"slices"
	"strings"

	"remarkablepro-common/application/leaves"
)

// The fills that mean one thing on every page.
var (
	white     = leaves.Fill{Hue: leaves.White}
	black     = leaves.Fill{Hue: leaves.Black}
	flourFill = leaves.Fill{Hue: leaves.Yellow, Pattern: "dots"}
	waterFill = leaves.Fill{Hue: leaves.Cyan, Pattern: "level"}
	saltFill  = leaves.Fill{Hue: leaves.White, Pattern: "upright"}
	yeastFill = leaves.Fill{Hue: leaves.Orange, Pattern: "waves"} // yeast and whatever it has already raised
	crustFill = leaves.Fill{Hue: leaves.Orange, Pattern: "up"}
	restFill  = leaves.Fill{Hue: leaves.White, Pattern: "cross"}
	gasFill   = leaves.Fill{Hue: leaves.Yellow, Pattern: "waves"}
)

// filled is a shape through some points with its fill and its edge.
func filled(at [][2]float64, fill leaves.Fill, edge float64) leaves.Poly {
	return leaves.Poly{At: at, Fill: &fill, Edge: edge}
}

// line is one through some points, black where it has no hue.
func line(at [][2]float64, hue string, wide float64) leaves.Poly {
	return leaves.Poly{At: at, Edge: wide, Ink: hue}
}

func text(words string, x, y float64, px int, anchor leaves.Anchor, looks leaves.Looks, room float64) leaves.Text {
	const least = 30
	return leaves.Text{Words: words, X: x, Y: y, Px: px, Least: min(px, least), Anchor: anchor, Looks: looks, Room: room}
}

// arc is part of an oval from one angle to another, in degrees from the right by way of the foot.
func arc(x, y, wide, tall, from, to float64) (out [][2]float64) {
	const points = 48
	for i := range points + 1 {
		a := (from + (to-from)*float64(i)/points) * math.Pi / 180
		out = append(out, [2]float64{x + wide*math.Cos(a), y + tall*math.Sin(a)})
	}
	return out
}

func oval(x, y, wide, tall float64) [][2]float64 { return arc(x, y, wide, tall, 0, 360) }

// arrow is a line that ends in a point.
func arrow(at [][2]float64, hue string, wide float64) []leaves.Mark {
	const head, open = 20, .45
	n := len(at)
	a, b := at[n-2], at[n-1]
	turn := math.Atan2(b[1]-a[1], b[0]-a[0])
	end := func(by float64) [2]float64 {
		return [2]float64{b[0] - head*math.Cos(turn+by), b[1] - head*math.Sin(turn+by)}
	}
	return []leaves.Mark{line(at, hue, wide), line([][2]float64{end(open), b, end(-open)}, hue, wide)}
}

// across is a value as a bar that lies, with its name before it and its figure behind it; a tap on it does Act.
type across struct {
	name, said string
	value      float64
	act        leaves.Act
}

// barred are bars that lie: how much room their names and their figures take, what a whole bar stands for and how
// deep each is at the least and at the most.
type barred struct {
	left, right, top float64
	fill             leaves.Fill
	low, most        int
	weight           float64
}

func (o barred) of(of []across) leaves.Draw {
	const gap, px, drop, edge, deepest, share = 12, 36, 13, 4, 60, .72
	top := o.top
	for _, v := range of {
		top = max(top, v.value)
	}
	return leaves.Draw{Low: o.low * len(of), Most: o.most * len(of), Weight: o.weight, What: func(r leaves.Room) (out []leaves.Mark) {
		each, wide := r.H/float64(len(of)), r.W-o.left-o.right
		for i, v := range of {
			y := each * float64(i)
			deep, mid := min(each*share, deepest), y+each/2
			x := o.left + wide*v.value/top
			out = append(out, text(v.name, 0, mid+drop, px, leaves.Start, leaves.Plain, o.left-gap), leaves.Box(o.left, mid-deep/2, x-o.left, deep, o.fill, edge),
				text(v.said, x+gap, mid+drop, px, leaves.Start, leaves.Bold, r.W-x-gap))
			if v.act.Does() {
				out = append(out, leaves.Tap{Y: y, W: r.W, H: each, Act: v.act})
			}
		}
		return out
	}}
}

// pictured is a photograph with its name under it and what a tap on it does.
type pictured struct {
	of   leaves.Picture
	name string
	act  leaves.Act
}

// strip is a row of photographs of one height, whole, each with its name; it fills the width or the height, whichever
// it meets first.
func strip(r leaves.Room, x, y, w, h float64, some []pictured) (out []leaves.Mark) {
	const gap, least, under, px, row, first, spread, off = 16, 120, 74, 34, 32, 34, 60, 6
	ratio := 0.0
	for _, p := range some {
		ratio += float64(p.of.W) / float64(p.of.H)
	}
	high := min(h-under, (w-gap*float64(len(some)-1))/ratio)
	all, each := 0.0, make([]float64, len(some))
	for i, p := range some {
		each[i] = max(high*float64(p.of.W)/float64(p.of.H), least)
		all += each[i]
	}
	spare := max(0, w-all) / float64(max(1, len(some)-1))
	for i, p := range some {
		room := each[i] + min(spare, spread) - off
		size := px
		lines := r.Broken(p.name, size, leaves.Plain, room)
		if len(lines) > 1 {
			size = 30
			lines = r.Broken(p.name, size, leaves.Plain, room)
		}
		top := y + max(0, (h-high-under)/2)
		out = append(out, leaves.Photo{Picture: p.of, X: x, Y: top, W: each[i], H: high})
		for n, l := range lines {
			out = append(out, text(l, x+each[i]/2, top+high+first+row*float64(n), size, leaves.Middle, leaves.Plain, room))
		}
		if p.act.Does() {
			out = append(out, leaves.Tap{X: x, Y: y, W: each[i], H: h, Act: p.act})
		}
		x += each[i] + spare
	}
	return out
}

// loaf is one in its mould, drawn to the heights at its middle and at its side; gas is how open its crumb is, from 0
// to 1.
func loaf(x, foot, wide, middle, side float64, fill leaves.Fill, gas float64) (out []leaves.Mark) {
	const steps, edge, rows, columns, inside, least, more = 40, 5, 6, 14, 9, 3, 9
	top := func(a float64) float64 { return side + (middle-side)*(1-(2*a-1)*(2*a-1)) }
	at := [][2]float64{{x, foot}}
	for i := range steps + 1 {
		a := float64(i) / steps
		at = append(at, [2]float64{x + wide*a, foot - top(a)})
	}
	out = append(out, filled(append(at, [2]float64{x + wide, foot}, [2]float64{x, foot}), fill, edge))
	var holes [][3]float64 // where each stands and how large, so that none lies on another
	for i := range int(gas * rows * columns) {
		// Strewn with no chance in it: steps that grow by the square never fall in line.
		n := float64(i * i)
		a, up := math.Mod(n*.618034+.13, 1), math.Mod(n*.754878+.21, 1)
		size := least + more*gas*math.Mod(float64(i)*.569840, 1)
		high := top(a)
		px, py := x+wide*a, foot-up*high
		apart := !slices.ContainsFunc(holes, func(h [3]float64) bool { return math.Hypot(h[0]-px, h[1]-py) < h[2]+size+least })
		if apart && up*high > size+inside && (1-up)*high > size+inside && a*wide > size+inside && (1-a)*wide > size+inside {
			holes = append(holes, [3]float64{px, py, size})
			out = append(out, leaves.Disc{X: px, Y: py, R: size, Fill: white, Edge: 2})
		}
	}
	return out
}

// marked is the key of a chart whose lines or groups have marks of their own, so many across.
func marked(across int, of ...keyed) leaves.Draw {
	const row, px, drop, half = 56, 36, 13, 30
	rows := (len(of) + across - 1) / across
	return leaves.Draw{Low: row * rows, Most: row * rows, What: func(r leaves.Room) (out []leaves.Mark) {
		each := r.W / float64(across)
		for i, k := range of {
			x, y := each*float64(i%across), row*(float64(i/across)+.5)
			if k.lined {
				out = append(out, leaves.Line(x, y, x+2*half, y, 6, k.hue))
			}
			out = append(append(out, leaves.Dot(x+half, y, k.shape, k.hue, 14)...), text(k.words, x+2*half+14, y+drop, px, leaves.Start, leaves.Plain, each-2*half-24))
		}
		return out
	}}
}

type keyed struct {
	shape leaves.Shape
	hue   string
	words string
	lined bool
}

// some are the first of some words and how many more there are, where all of them would take too much room.
func some(of []string, most int) string {
	if len(of) <= most {
		return orUnknown(of)
	}
	return strings.Join(of[:most-1], ", ") + " and " + figure(len(of)-most+1) + " more"
}
