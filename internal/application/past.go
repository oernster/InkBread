package application

import (
	"cmp"
	"fmt"
	"slices"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/told"
)

// The views of History that are this app's own.
const (
	earlyView  = "early"
	tradesView = "trades"
)

// europe is where most of our sources' moments are.
const europe = "Europe"

// told is the line of time with the pages behind it (FR-068, FR-070, FR-071).
func (b *Book) told() compendium.History {
	return compendium.History{
		Pages: b.pages, Subject: History, Credit: "Words: " + wiki + ". Each moment is credited on its own page.",
		Pace: dates.Pace{{From: -28000, To: -10000, Step: 9000, Share: 24}, {From: -10000, To: 0, Step: 2500, Share: 20}, {From: 0, To: 1700, Step: 500, Share: 20}, {From: 1700, To: 2030, Step: 50, Share: 36}},
		Regions: []compendium.Region{
			{Name: europe, Of: europe}, {Name: "North America", Of: "North America"}, {Name: "Middle East", Of: "Middle East"}, {Name: "Asia", Of: "Asia"}, {Name: "Africa", Of: "Africa"}, {Name: "Latin America", Of: "Latin America and the Caribbean"},
		},
		Ways: []told.Ref{"page/early", "page/maize", "page/steamed", "page/africa"},
	}
}

func (b *Book) past(at leaves.Link) (leaves.Leaf, bool) {
	switch at.View {
	case earlyView:
		return b.early(), true
	case tradesView:
		return b.trades(at.From), true
	}
	out, has := b.history.Leaf(at)
	if !has {
		return out, false
	}
	if out.Called != "" { // a moment or a patent goes by its own name
		out.Title = out.Called
	}
	switch at.View {
	case "":
		lean := leaves.Note{Words: b.leaning()}
		if line, is := out.Tall[0].(leaves.Draw); is {
			line.Low -= lineLess
			out.Tall[0] = line
		}
		out.Wide[0].Blocks, out.Tall = slices.Insert(slices.Clone(out.Wide[0].Blocks), 1, leaves.Block(lean)), slices.Insert(slices.Clone(out.Tall), 1, leaves.Block(lean))
		out.Foot = append(out.Foot, way("Patents", History, compendium.PatentsView, ""))
	case compendium.PeopleView:
		out.Foot = append(out.Foot, way("By trade", History, tradesView, ""))
	case compendium.PatentView:
		if drawing := b.Almanac.Patents.One(at.ID).Drawing; drawing != "" {
			out.Credit += " " + b.pages.Credit(nil, drawing)
		}
	case compendium.MomentView:
		m := b.Almanac.Moments.One(at.ID)
		if len(m.Photographs) == 0 {
			break
		}
		out = arranged(out)
	}
	return out, true
}

// lineLess is how much less high the line of time may be here, for the words on where the moments are stand with it.
const lineLess = 90

// leaning says where most of the moments are, for the sources are not even (FR-068).
func (b *Book) leaning() string {
	all := b.Almanac.Moments.All()
	n := 0
	for _, m := range all {
		if m.Region == europe {
			n++
		}
	}
	return fmt.Sprintf("Our sources lean to %s: %d of these %d moments. Other traditions have pages of their own, named here.", europe, n, len(all))
}

// trades are the people by what they did (FR-071).
func (b *Book) trades(from int) leaves.Leaf {
	of := b.Almanac.People.Where(func(*almanac.Person) bool { return true })
	slices.SortStableFunc(of, func(x, y *almanac.Person) int { return cmp.Compare(x.Group, y.Group) })
	list := compendium.List{Title: "People by trade", Credit: "Words: " + wiki + ".", Wide: 14, Tall: 14, First: tradeWide, Middle: way("People", History, compendium.PeopleView, "")}
	for _, p := range of {
		list.Rows = append(list.Rows, leaves.Item{Before: p.Group, Name: p.Name, Under: p.Life, Act: b.pages.Act(told.Ref(almanac.PersonSort + "/" + p.ID))})
	}
	return list.Leaf(from)
}

const tradeWide = 330

// marksOf are the marks of what is known from before farming, in the order of the data.
var marksOf = []struct {
	shape leaves.Shape
	hue   string
}{{leaves.Square, leaves.Red}, {leaves.Square, leaves.Yellow}, {leaves.Up, leaves.Green}, {leaves.Round, leaves.Orange}, {leaves.Diamond, leaves.White}}

const sowing = "wild-emmer-sown"

// early is bread before farming (FR-069).
func (b *Book) early() leaves.Leaf {
	line := leaves.Draw{What: b.beforeFarming, Low: 560, Weight: 1}
	crumbs, stones := says(b.said(earlyView, 0, 1)...), says(b.said(earlyView, 2)...)
	twice := leaves.Note{Words: "Two pages of our source date the crumbs differently, so both dates stand here. Nobody can say that bread began at this place."}
	shot := []leaves.Block{leaves.Shot{Picture: b.pages.Picture(handStones), Says: "Stones for grinding by hand", Low: 330}}
	return about(leaves.Leaf{
		Title: "Bread before farming", Kind: compendium.Sourced, Credit: b.pages.Credit(b.one(words, earlyView).Words, handStones), Middle: back(History),
		Wide: []leaves.Column{{Share: 1, Blocks: []leaves.Block{line, pair(1.7, []leaves.Block{crumbs, twice}, shot)}}}, Tall: []leaves.Block{line, crumbs, twice, pair(.85, shot, []leaves.Block{stones})},
		Foot: []leaves.Button{way("Wild and sown grain", Grain, wheatsView, ""), {Label: "The find", Act: b.pages.Act("moment/bread-before-farming")}, way("Mills", Mill, "", "")},
	}, "page/"+earlyView, "Bread before farming", b.one(words, earlyView))
}

// beforeFarming are five things known on one line of years, with the first known sowing marked through all of them. A tap
// on one opens its moment.
func (b *Book) beforeFarming(r leaves.Room) (out []leaves.Mark) {
	const lo, hi, every, left, right, under, px, small, round, half = -30000, -3000, 9000, 550, 30, 60, 42, 36, 24, 30
	foot := r.H - under
	at := func(year int) float64 { return left + float64(year-lo)/(hi-lo)*(r.W-left-right) }
	each := (foot - 10) / float64(len(b.Sets.Early))
	for y := lo; y <= hi; y += every {
		anchor := leaves.Middle
		if y == hi {
			anchor = leaves.End
		}
		out = append(out, leaves.Line(at(y), 0, at(y), foot, 3, leaves.Grey), text(leaves.Exact(float64(-y))+" BC", at(y), foot+44, 32, anchor, leaves.Plain, 0))
	}
	for i, e := range b.Sets.Early {
		y := each * (float64(i) + .5)
		if i > 0 {
			out = append(out, leaves.Line(0, each*float64(i), r.W, each*float64(i), 2, leaves.Grey))
		}
		if e.Moment == sowing {
			out = append(out, leaves.Poly{At: [][2]float64{{at(e.From), 0}, {at(e.From), foot}}, Edge: 6, Ink: leaves.Green, Dash: [2]float64{16, 10}}, leaves.Text{Words: "first sowing known", X: at(e.From) - 14, Y: foot - 12, Px: 32, Anchor: leaves.End, Halo: true})
		}
		out = append(out, text(e.Name, 0, y-6, px, leaves.Start, leaves.Bold, left-20), text(e.When, 0, y+small, small, leaves.Start, leaves.Plain, left-20))
		if m := marksOf[i]; e.From != e.To {
			out = append(out, leaves.Box(at(e.From), y-half, at(e.To)-at(e.From), 2*half, leaves.Fill{Hue: m.hue, Pattern: "dots"}, 5))
		} else {
			out = append(out, leaves.Dot(at(e.From), y, m.shape, m.hue, round)...)
		}
		out = append(out, leaves.Tap{Y: each * float64(i), W: r.W, H: each, Act: b.pages.Act(told.Ref(almanac.MomentSort + "/" + e.Moment))})
	}
	return out
}
