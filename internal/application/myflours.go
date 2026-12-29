package application

import (
	"cmp"
	"math"
	"slices"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/record"
)

// tenthsOf is how many steps the Laboratory's dials of protein have to one percent.
const tenthsOf = 10

// offersFlours has the page that a bake's flour is chosen on name the reader's own flours as they are now. It changes
// nothing while they are the same.
func (b *Book) offersFlours() {
	const wide, tall, each, low, most = 2, 1, 8, 100, 150
	var names []string
	for _, e := range b.mine.All(MyFlour) {
		if name := capital(b.mine.Called(e)); !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	if now, has := b.mine.Choosing[flourOf]; has && slices.Equal(now.Names, names) {
		return
	}
	b.mine.Choosing[flourOf] = diary.Choosing{Title: "Which flour?", Bar: "My flours", Names: names, Wide: wide, Tall: tall, EachWide: each, EachTall: each, Low: low, Most: most, Other: true, Cut: true}
}

// bakedWith are the bakes that name a flour, the latest first.
func (b *Book) bakedWith(e record.Entry) []record.Entry {
	name := capital(b.mine.Called(e))
	return slices.DeleteFunc(b.mine.All(MyBake), func(o record.Entry) bool { return o.Facts[flourOf] != name })
}

// flourOfMine is the page of a flour: the figures on its bag as the reader copied them (FR-086).
func (b *Book) flourOfMine(e record.Entry) leaves.Leaf {
	const low, most, lineLow, lineHigh, named = 80, 110, 190, 240, 2
	sort := b.mine.SortOf(MyFlour)
	var foot []leaves.Button
	protein, known := record.Known(e.Facts[proteinOf])
	if steps := int(math.Round(protein * tenthsOf)); known {
		mix := way("Mix it with another", Laboratory, blendView, "")
		mix.Act.Sets = []leaves.Preset{{Dial: firstDial, To: steps}}
		foot = append(foot, mix)
	}
	foot = append(foot, way("Flour's strength", Dough, strengthView, ""))
	left := []leaves.Block{b.boxOf(e, diary.Name, oneLine), leaves.Lines{Title: "Tap a line to change it", Rows: b.asks(e, grainOf, typeOf, proteinOf, ashOf, groundOf), Low: low, Most: most}}
	right := []leaves.Block{b.boxOf(e, behaves, twoLines), bar("My flours by their protein", "as their bags say")}
	if known {
		right = append(right, leaves.Draw{What: b.byProtein(e), Low: lineLow, Most: lineHigh, Weight: 1})
	} else {
		right = append(right, says("Its protein is not written down, so it has no place on the line."))
	}
	right = append(right, says("Compare figures printed on the same basis: as sold or as dry flour."))
	if with := b.bakedWith(e); len(with) > 0 {
		see := leaves.See{Title: "Baked with it"}
		for _, o := range with[:min(len(with), named)] {
			label := b.inList(o)
			if len(see.Ways) > 0 && see.Ways[0].Label == label { // else nobody could tell the two apart
				label = "That of " + record.Said(o)
			}
			see.Ways = append(see.Ways, leaves.Button{Label: label, Act: b.mine.Opens(o)})
		}
		right = append(right, see)
	}
	return diary.TwoAcross(b.mine.Of(e, sort.Title, append(foot, b.mine.Deleting(e)...)...), 1, left, right)
}

// byProtein is a line of proteins with every flour of the reader's that has one, this one the largest. A name for which
// there is no room is left out; its mark stands.
func (b *Book) byProtein(e record.Entry) leaves.Drawing {
	type stood struct {
		name string
		at   float64
		this bool
	}
	var of []stood
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, o := range b.mine.All(MyFlour) {
		if v, known := record.Known(o.Facts[proteinOf]); known {
			of = append(of, stood{capital(b.mine.Called(o)), v, o.No == e.No})
			lo, hi = min(lo, v), max(hi, v)
		}
	}
	slices.SortStableFunc(of, func(a, c stood) int { // this one first: its name is always there
		if a.this != c.this {
			return map[bool]int{true: -1, false: 1}[a.this]
		}
		return cmp.Compare(a.at, c.at)
	})
	lo, hi = max(0, math.Floor(lo)-1), min(mostPercent, math.Ceil(hi)+1)
	return func(r leaves.Room) (out []leaves.Mark) {
		const side, foot, tick, down, px, name, big, small, row, stem, parts = 40, 62, 14, 50, 34, 34, 20, 13, 44, 42, 7
		const most = .6 // of the width: a longer name is cut short
		at := func(v float64) float64 { return side + (v-lo)/(hi-lo)*(r.W-2*side) }
		y := r.H - foot
		out = append(out, leaves.Line(at(lo), y, at(hi), y, 5, ""))
		every := max(1, math.Ceil((hi-lo)/parts))
		for v := lo; v <= hi; v += every {
			out = append(out, leaves.Line(at(v), y, at(v), y+tick, 4, ""), text(percentSaid(v), at(v), y+down, px, leaves.Middle, leaves.Plain, 0))
		}
		rows := make([][][2]float64, max(1, int((y-stem)/row))) // from where to where the names of each go, the lowest first
		var names, mine []leaves.Mark
		for _, s := range of {
			x, looks := at(s.at), leaves.Plain
			dot := leaves.Dot(x, y, leaves.Square, leaves.Orange, small)
			if s.this {
				looks, mine = leaves.Bold, leaves.Dot(x, y, leaves.Diamond, leaves.Green, big)
				dot = nil
			}
			out = append(out, dot...)
			wide := min(r.W*most, r.Width(s.name, name, looks))
			left := max(0, min(x-wide/2, r.W-wide))
			over := slices.IndexFunc(rows, func(taken [][2]float64) bool {
				return !slices.ContainsFunc(taken, func(t [2]float64) bool { return left < t[1]+side && t[0] < left+wide+side })
			})
			if over < 0 {
				continue
			}
			rows[over] = append(rows[over], [2]float64{left, left + wide})
			base := y - stem - row*float64(over)
			out = append(out, leaves.Line(x, y, x, base+6, 3, leaves.Grey))
			names = append(names, leaves.Text{Words: s.name, X: left, Y: base, Px: name, Looks: looks, Room: wide, Least: 30, Halo: true, Cut: true})
		}
		return append(append(out, names...), mine...) // over the stems
	}
}
