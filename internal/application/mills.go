package application

import (
	"fmt"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/told"

	"inkbread/internal/domain/breads"
)

// The views of Mill and oven.
const (
	millView     = "mill"
	millsView    = "mills"
	grindView    = "grind"
	ovensView    = "ovens"
	allOvensView = "all ovens"
	ovenView     = "oven"
	tandoorView  = "tandoor"
	byOvenView   = "by oven"
)

const notScaled = " The drawing is ours and not to scale."

func (b *Book) mill(at leaves.Link) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.mills(), true
	case millsView:
		return b.listing(mill, "All the mills", at.From, way("Mills", Mill, "", "")), true
	case millView:
		return b.aMill(at.ID)
	case grindView:
		return b.grind(), true
	case ovensView:
		return b.ovens(), true
	case allOvensView:
		return b.listing(oven, "All the ovens", at.From, way("Ovens", Mill, ovensView, "")), true
	case ovenView:
		return b.anOven(at.ID)
	case tandoorView:
		return b.tandoor(), true
	case byOvenView:
		return b.byOven(), true
	}
	return leaves.Leaf{}, false
}

// listing is every thing of a sort in the groups it stands in.
func (b *Book) listing(sort, title string, from int, middle leaves.Button) leaves.Leaf {
	list := compendium.List{Title: title, Credit: "Words: " + wiki + ". " + eachOwn, Rows: b.pages.Rows(sort, b.all(sort)), Wide: 14, Tall: 14, Middle: middle}
	for i, t := range b.all(sort) {
		list.Rows[i].Under = strings.ToLower(t.Group)
	}
	return list.Leaf(from)
}

// mills is the road from stone to roller (FR-043).
func (b *Book) mills() leaves.Leaf {
	page := func(across, down, low int) []leaves.Block {
		return []leaves.Block{
			bar("From stone to roller", "tap a mill"), leaves.Draw{What: b.road(across, down), Low: low, Weight: 1},
			leaves.Note{Words: "Each age is that of the kind of mill, never of the mill in the picture."}, says(b.said("mills")...),
		}
	}
	return leaves.Leaf{
		Title: subjects[Mill-1], Kind: compendium.Sourced, Credit: "Words: " + wiki + ". " + eachOwn,
		Wide: []leaves.Column{{Share: 1, Blocks: page(4, 2, 840)}}, Tall: page(2, 4, 1400),
		Foot: []leaves.Button{way("All "+b.many(mill, "mill"), Mill, millsView, ""), way("Stones and rollers", Mill, grindView, ""), way(b.many(oven, "oven"), Mill, ovensView, "")},
	}
}

// handStones is the one stop of the road that is no page of its own: its picture is of stones of the earliest kind.
const handStones = "hand-stones"

// road is the mills in the order of their ages on a line that turns at the end of each row.
func (b *Book) road(across, down int) leaves.Drawing {
	return func(r leaves.Room) (out []leaves.Mark) {
		const side, over, under, lineUp, round = 14, 6, 150, 106, 13
		each, deep := r.W/float64(across), r.H/float64(down)
		for i, stop := range b.Sets.Mills {
			x, y := each*float64(i%across), deep*float64(i/across)
			picture, act := b.pages.Picture(handStones), b.pages.Act("page/early")
			if t := b.one(mill, stop.ID); t != nil {
				picture, act = b.pages.Face(t), b.pages.Act(told.Ref(mill+"/"+stop.ID))
			}
			along, mid := y+deep-lineUp, x+each/2
			from, to := x, x+each
			if i%across == 0 {
				from = mid
			}
			if i%across == across-1 {
				to = mid
			}
			out = append(append(out, leaves.Photo{Picture: picture, X: x + side, Y: y + over, W: each - 2*side, H: deep - under}, leaves.Line(from, along, to, along, 7, "")), leaves.Dot(mid, along, leaves.Round, leaves.Red, round)...)
			out = append(out, text(stop.Age, mid, y+deep-56, 38, leaves.Middle, leaves.Bold, each-20), text(stop.Name, mid, y+deep-14, 36, leaves.Middle, leaves.Plain, each-20), leaves.Tap{X: x, Y: y, W: each, H: deep, Act: act})
		}
		return out
	}
}

func (b *Book) aMill(id string) (leaves.Leaf, bool) {
	return b.thing(mill, id, b.all(mill), func(t *almanac.Thing, p *compendium.Page) {
		p.Facts = [][2]string{{"Sort", strings.ToLower(t.Group)}}
		if id == "millstone" || id == "roller-mill" || id == "quern-stone" {
			p.Foot = append(p.Foot, way("Stones and rollers", Mill, grindView, ""))
		}
		if ref := told.Ref(mill + "/" + id); b.spotted(ref) != nil {
			p.Foot = append(p.Foot, way("On the map", World, whereView, string(ref)))
		}
	})
}

// grind is how stones grind and how rollers do (FR-044).
func (b *Book) grind() leaves.Leaf {
	left := []leaves.Block{bar("Millstones, cut through the middle", ""), leaves.Draw{What: stones, Low: 540, Weight: 1}, says(b.said(grindView, 0, 1)...)}
	right := []leaves.Block{bar("Roller mill, the way of the grain", ""), leaves.Draw{What: rollers, Low: 460, Weight: 1}, says(b.said(grindView, 2, 3)...)}
	return beside(leaves.Leaf{
		Title: "Stones and rollers", Kind: compendium.Schematic, Credit: "Words: " + wiki + ". The drawings are ours and not to scale.", Middle: back(Mill),
		Foot: []leaves.Button{way("Inside a grain", Grain, kernelView, ""), way("Flours", Grain, floursView, ""), way("History", History, "", "")},
	}, 1, left, right)
}

// shownOvens are the ways to heat a bread that stand on the page of them: a thing, a name for it and what it is.
var shownOvens = []struct{ sort, id, name, what string }{
	{oven, "tandoor", "Tandoor", "clay, dough on the wall"}, {bread, "sangak", "Oven of hot stones", "sangak on pebbles"}, {oven, "horno", "Horno", "adobe, heated then emptied"},
	{oven, "communal-oven", "Communal oven", "one for the village"}, {oven, "masonry-oven", "Masonry oven", "brick, fired with wood"}, {oven, "tabun-oven", "Tabun", "clay bowl over stones"},
	{oven, "comal-cookware", "Comal", "a flat griddle"}, {oven, "bakestone", "Bakestone", "a griddle of Wales"}, {bread, "taguella", "Embers and ashes", "taguella"},
}

// ovens is the page of the ovens, griddles and fires (FR-046).
func (b *Book) ovens() leaves.Leaf {
	cards := make([]leaves.Card, len(shownOvens))
	for i, o := range shownOvens {
		cards[i] = b.card(o.sort, b.one(o.sort, o.id), o.what)
		cards[i].Name = o.name
	}
	page := func(across int) []leaves.Block {
		some := cards[:len(cards)/across*across]
		return []leaves.Block{bar(count(len(b.all(oven)), "oven")+", griddles and machines", "a choice for this page"), leaves.Grid{Cards: some, Across: across, Low: 310}, says(b.said(ovensView)...)}
	}
	return leaves.Leaf{
		Title: "Ovens, griddles and fires", Kind: compendium.Sourced, Credit: "Words: " + wiki + ". " + eachOwn, Middle: back(Mill),
		Wide: []leaves.Column{{Share: 1, Blocks: page(4)}}, Tall: page(3),
		Foot: []leaves.Button{way("All the ovens", Mill, allOvensView, ""), way("Breads by oven", Mill, byOvenView, ""), way("Three ways of heat", Oven, heatView, "")},
	}
}

// cookedIn is how the breads of an oven are said to be cooked, for those ovens that one such way stands for.
var cookedIn = map[string]string{
	"tandoor": "clay oven of the tandoor kind", "griddle": "griddle or pan", "tava": "griddle or pan", "comal-cookware": "griddle or pan", "bakestone": "griddle or pan",
}

func (b *Book) anOven(id string) (leaves.Leaf, bool) {
	return b.thing(oven, id, b.all(oven), func(_ *almanac.Thing, p *compendium.Page) {
		if how, has := cookedIn[id]; has {
			p.Facts = [][2]string{{"Breads cooked so", fmt.Sprintf("%d: %s", len(b.cookedSo(how)), how)}}
			p.Foot = append(p.Foot, leaves.Button{Label: "Its breads", Act: leaves.To(grouped(byCooking + how))})
		}
		if id == "tandoor" {
			p.Foot = append(p.Foot, way("Cut through", Mill, tandoorView, ""))
		}
	})
}

// tandoor is the oven cut through (FR-046).
func (b *Book) tandoor() leaves.Leaf {
	t := b.one(oven, "tandoor")
	rest := []leaves.Block{leaves.Name{Name: "Tandoor", Under: "A large clay oven, open at the top"}, says(t.Says()...), leaves.Shot{Picture: b.pages.Face(t), Says: "Tandoors made for gardens", Low: 230}}
	return beside(about(leaves.Leaf{
		Title: "Tandoor", Kind: compendium.Schematic, Credit: b.pages.Credit(t.Words, t.Photographs[0]) + notScaled, Middle: way("Ovens", Mill, ovensView, ""),
		Foot: []leaves.Button{{Label: "Its breads", Act: leaves.To(grouped(byCooking + cookedIn[t.ID]))}, way("Three ways of heat", Oven, heatView, "")},
	}, told.Ref(oven+"/"+t.ID), t.Name, t), 1.35, []leaves.Block{leaves.Draw{What: tandoorDrawn, Low: 700, Weight: 1}}, append(rest, b.pages.See("", "bread/naan", "bread/lavash", "bread/shoti")...))
}

func (b *Book) cookedSo(how string) breads.List {
	return b.Breads.Chosen(breads.Pick{Field: breads.Cooked, Of: how})
}

// byOven is every way of cooking with how many breads are cooked so (FR-046).
func (b *Book) byOven() leaves.Leaf {
	var ways []across
	for _, x := range boxes[breads.Cooked].of {
		how := x.of
		n := len(b.cookedSo(how))
		ways = append(ways, across{name: how, said: figure(n), value: float64(n), act: leaves.To(grouped(byCooking + how))})
	}
	return both(leaves.Leaf{
		Title: "Breads by oven", Kind: compendium.Sourced, Credit: "Counted from " + wiki + ".", Middle: way("Ovens", Mill, ovensView, ""),
		Foot: []leaves.Button{way("Choose", Breads, chooseView, "")},
	}, bar("How our breads are cooked", "tap for the breads"), barred{left: 620, right: 110, fill: crustFill, low: 96, most: 130}.of(ways),
		says(fmt.Sprintf("Of %d breads no source we hold says how they are cooked. A bread cooked in two ways counts under each.", b.Breads.Unknown(breads.Cooked))))
}
