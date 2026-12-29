package application

import (
	"math"
	"slices"
	"strings"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/geography"
	"remarkablepro-common/domain/told"

	"inkbread/internal/domain/breads"
)

// town is a place on the map of a country with the breads of the page that are of it.
type town struct {
	name   string
	at     geography.Place
	breads []string
	act    leaves.Act // of the first of them
}

// towns are the places of some breads that lie in a country, each once.
func (b *Book) towns(code string, of breads.List) (out []town) {
	const reach = .6 // in degrees, for the outlines are coarse
	outline := b.Outlines.Land(code)
	for _, x := range of {
		ref := told.Ref(bread + "/" + x.ID)
		s := b.spotted(ref)
		if s == nil || !b.Outlines.Near(outline, geography.Place{Lon: s.Lon, Lat: s.Lat}, reach) {
			continue
		}
		if i := slices.IndexFunc(out, func(t town) bool { return t.name == s.Name }); i >= 0 {
			out[i].breads = append(out[i].breads, x.Name)
			continue
		}
		out = append(out, town{name: s.Name, at: geography.Place{Lon: s.Lon, Lat: s.Lat}, breads: []string{x.Name}, act: b.pages.Act(ref)})
	}
	return out
}

// frame is the part of the world the map of a country shows: its main part with some room round it and with every
// place it marks.
func (b *Book) frame(code string, of []town) geography.Extent {
	const u, around, leastDegrees, world, pole = geography.UnitsPerDegree, .08, .3, 180, 85
	on := b.Outlines.Main(b.Outlines.Land(code))
	e := geography.Extent{West: on.West / u, East: on.East / u, South: on.South / u, North: on.North / u, Squeeze: 1, MostZoom: 1}
	for _, t := range of {
		e.West, e.East, e.South, e.North = min(e.West, t.at.Lon), max(e.East, t.at.Lon), min(e.South, t.at.Lat), max(e.North, t.at.Lat)
	}
	wide, tall := max((e.East-e.West)*around, leastDegrees), max((e.North-e.South)*around, leastDegrees)
	e.West, e.East = max(e.West-wide, -world), min(e.East+wide, world)
	e.South, e.North = max(e.South-tall, -pole), min(e.North+tall, pole)
	return e
}

// The mark of a place: a number in a disc.
const (
	markSize, markEdge = 25, 4
	markPx, markDrop   = 32, 12
)

// numbered is the map of a country with a number for each place that some of its breads are named for, with what each
// number stands for.
func (b *Book) numbered(code string, here breads.List) (leaves.Drawing, leaves.Items) {
	of := b.towns(code, here)
	keys := leaves.Items{First: 56, Low: 74, Most: 86}
	for i, t := range of {
		place, _, _ := strings.Cut(t.name, " (") // what a source adds to tell two of a name apart needs no room here
		keys.Rows = append(keys.Rows, leaves.Item{Before: figure(i + 1), Name: strings.Join(t.breads, ", "), Under: place, Act: t.act})
	}
	extent := b.frame(code, of)
	return func(r leaves.Room) []leaves.Mark {
		out := []leaves.Mark{leaves.Lands{W: r.W, H: r.H, Extent: extent, Of: b.Outlines, Fills: map[string]leaves.Fill{code: {Hue: leaves.Yellow}}, Edge: 3}}
		on := extent.On(extent.Whole(), int(r.W), int(r.H))
		at := make([][2]float64, len(of))
		for i, t := range of {
			at[i][0], at[i][1] = on.Pixel(t.at)
		}
		return append(out, marks(r, at)...)
	}, keys
}

// marks are numbers at some places. One that would lie over an earlier one stands beside its place, with a line to it.
func marks(r leaves.Room, at [][2]float64) (out []leaves.Mark) {
	const apart, turns, rings = 2*markSize + 18, 24, 6
	var stand [][2]float64
	free := func(p [2]float64) bool {
		return within(r, p[0], p[1], markSize) && !slices.ContainsFunc(stand, func(q [2]float64) bool { return math.Hypot(p[0]-q[0], p[1]-q[1]) < apart })
	}
	for i, p := range at {
		alone := func(q [2]float64) float64 { // how far the nearest of the other places is
			nearest := math.Inf(1)
			for j, o := range at {
				if j != i {
					nearest = min(nearest, math.Hypot(q[0]-o[0], q[1]-o[1]))
				}
			}
			return nearest
		}
		stand = append(stand, seat(p, turns, rings, apart, free, alone))
	}
	for i, p := range at {
		if q := stand[i]; q != p {
			out = append(out, leaves.Line(p[0], p[1], q[0], q[1], markEdge, ""), leaves.Disc{X: p[0], Y: p[1], R: markSize / 3, Fill: black})
		}
	}
	for i, q := range stand {
		out = append(out, leaves.Disc{X: q[0], Y: q[1], R: markSize, Fill: leaves.Fill{Hue: leaves.Red}, Edge: markEdge},
			leaves.Text{Words: figure(i + 1), X: q[0], Y: q[1] + markDrop, Px: markPx, Looks: leaves.Bold, Anchor: leaves.Middle})
	}
	return out
}

// seat is where the number of a place stands: at the place itself, else on the nearest ring
// about it that has a free seat, at the one that is the most alone.
func seat(p [2]float64, turns, rings int, apart float64, free func([2]float64) bool, alone func([2]float64) float64) [2]float64 {
	if free(p) {
		return p
	}
	for ring := range rings {
		best, far := p, -1.0
		for t := range turns {
			sin, cos := math.Sincos(2 * math.Pi * float64(t) / float64(turns))
			reach := apart * float64(ring+2) / 2
			if q := [2]float64{p[0] + reach*cos, p[1] + reach*sin}; free(q) && alone(q) > far {
				best, far = q, alone(q)
			}
		}
		if best != p {
			return best
		}
	}
	return p
}
