package application

import (
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/told"

	"inkbread/internal/domain/breads"
)

// The views of Breads.
const (
	breadView   = "bread"
	shapeView   = "shape"
	allView     = "all"
	groupView   = "group"
	chooseView  = "choose"
	chosenView  = "chosen"
	compareView = "compare"
	changeView  = "change"
)

// sortDial is what the breads are sorted by.
const sortDial = "breads.sort"

// sortedBy are the ways to sort, by their numbers.
var sortedBy = []string{"name", "kind", "country", "grain"}

func (b *Book) breadsRack(r dials.Rack) {
	r[sortDial] = upTo(len(sortedBy) - 1)
	for _, f := range boxes {
		r[f.dial] = upTo(len(f.of))
	}
	for i, id := range trio {
		d := upTo(len(b.Breads) - 1)
		d.First = max(0, slices.IndexFunc(b.Breads, func(x *breads.Bread) bool { return x.ID == id }))
		r[sideDials[i]] = d
	}
}

func (b *Book) breads(at leaves.Link, d leaves.Reckoner) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.wall(), true
	case shapeView:
		return b.shape(at.ID, at.From)
	case allView:
		return b.allBreads(at.From, d), true
	case groupView:
		return b.group(at.ID, at.From)
	case chooseView:
		return b.choose(d), true
	case chosenView:
		return b.chosenOnes(at.From, d)
	case breadView:
		return b.bread(at.ID, d)
	case compareView:
		return b.compare(d), true
	case changeView:
		return b.change(at.ID, at.From, d)
	}
	return leaves.Leaf{}, false
}

// shapes are the four of the wall, each with what it is in words and the breads that stand for it there.
var shapes = []struct {
	name, what, title, of string
	wide, tall            []string
}{
	{"Loaf", "high and whole", "Loaves", "Whole loaves, high and round or long", strings.Fields("basler-brot palianytsia rugbrod bread-of-alfacar mischbrot sourdough broa pain-de-campagne"), strings.Fields("basler-brot palianytsia rugbrod bread-of-alfacar")},
	{"Ring", "with a hole", "Rings", "Breads with a hole", strings.Fields("simit bagel obwarzanek-krakowski bublik ka-ak taralli sel-roti"), strings.Fields("simit bagel obwarzanek-krakowski bublik")},
	{"Plait", "strands or a twist", "Plaits", "Breads of strands or with a twist", strings.Fields("challah hefekranz coppia-ferrarese babka twist-bread korovai"), strings.Fields("challah hefekranz coppia-ferrarese")},
	{"Sheet", "thin and flat", "Sheets", "Thin, flat breads", strings.Fields("sangak lavash pane-carasau tunnbrod corn-tortilla msemmen injera yufka"), strings.Fields("sangak lavash pane-carasau tunnbrod")},
}

const seenByEye = "Shape is what our own eye saw in the photograph; no source sorts them so."

// howMany says what the number of the breads is made of (FR-022).
func (b *Book) howMany() string {
	full, beside := len(b.Breads.Where(func(x *breads.Bread) bool { return x.Full })), len(b.Breads.Where(func(x *breads.Bread) bool { return x.Beside }))
	return fmt.Sprintf("%d breads: %d in full, %d with a shorter page. %d of them are next to bread and are marked so.", len(b.Breads), full, len(b.Breads)-full, beside)
}

// wall is the page Breads opens on: photographs in four bands by shape.
func (b *Book) wall() leaves.Leaf {
	const low = 190
	page := func(wide bool) []leaves.Block {
		out := []leaves.Block{bar("A wall of breads, by shape", "tap a shape or a bread")}
		for _, s := range shapes {
			some := s.tall
			if wide {
				some = s.wide
			}
			out = append(out, leaves.Draw{What: b.band(s.name, s.what, some), Low: low, Weight: 1})
		}
		return append(out, says(b.howMany()), leaves.Note{Words: seenByEye})
	}
	return leaves.Leaf{
		Title: subjects[Breads-1], Kind: compendium.Sourced, Credit: "Words: " + wiki + ". " + eachOwn,
		Wide: []leaves.Column{{Share: 1, Blocks: page(true)}}, Tall: page(false),
		Foot: []leaves.Button{way("All, A to Z", Breads, allView, ""), way("Choose", Breads, chooseView, ""), way("Compare", Breads, compareView, ""), way("By country", World, listView, "")},
	}
}

// band is a shape with some of its breads; a tap on its name opens it.
func (b *Book) band(name, what string, ids []string) leaves.Drawing {
	const left, inside, gap, air, namePx, whatPx, by = 250, 14, 24, 8, 50, 32, 40
	some := make([]pictured, len(ids))
	for i, t := range b.some(bread, ids...) {
		some[i] = pictured{b.pages.Face(t), t.Name, b.pages.Act(told.Ref(bread + "/" + t.ID))}
	}
	return func(r leaves.Room) []leaves.Mark {
		mid := r.H / 2
		out := []leaves.Mark{leaves.Box(0, air, left, r.H-air-air, white, 4), text(name, left/2, mid-inside, namePx, leaves.Middle, leaves.Bold, left-gap)}
		for i, l := range r.Broken(what, whatPx, leaves.Plain, left-gap) {
			out = append(out, text(l, left/2, mid+by*float64(i)+by-inside/2, whatPx, leaves.Middle, leaves.Plain, left-gap))
		}
		out = append(out, leaves.Tap{Y: air, W: left, H: r.H - air - air, Act: leaves.To(leaves.At(Breads, shapeView, name))})
		return append(out, strip(r, left+gap, 0, r.W-left-gap, r.H, some)...)
	}
}

// shape is the breads of one, with the ways to the others.
func (b *Book) shape(name string, from int) (leaves.Leaf, bool) {
	i := slices.IndexFunc(shapes, func(s struct {
		name, what, title, of string
		wide, tall            []string
	}) bool {
		return s.name == name
	})
	if i < 0 {
		return leaves.Leaf{}, false
	}
	of := b.Breads.Where(func(x *breads.Bread) bool { return x.Shape == name })
	out := carded{
		Leaf:  leaves.Leaf{Title: shapes[i].title, Kind: compendium.Sourced, Credit: "Words: " + wiki + ". " + eachOwn, Middle: back(Breads)},
		cards: b.breadCards(of, breads.ByLand), wide: 8, tall: 9, across: 4, down: 3, lowWide: 300, lowTall: 380,
		over: []leaves.Block{bar(shapes[i].of, count(len(of), "bread"))}, under: []leaves.Block{leaves.Note{Words: "Under each name: the countries our source tells of it in. " + seenByEye}},
	}
	if name == shapes[1].name {
		out.over = append(out.over, says(b.opening("bread/ruisreikaleipa", "Ruisreik", "The hole had")...))
		out.tallOnly = []leaves.Block{says(b.opening("bread/simit", "The kollikion")...)}
	}
	for k, s := range shapes {
		if k != i {
			out.Foot = append(out.Foot, way(s.name, Breads, shapeView, s.name))
		}
	}
	return out.from(from), true
}

// landName is what a country is called.
func (b *Book) landName(code string) string {
	if l := b.one(land, code); l != nil {
		return l.Name
	}
	if l := b.Outlines.Land(code); l != nil {
		return l.Names[0]
	}
	return code
}

// lands are the names of some countries.
func (b *Book) lands(codes []string) (out []string) {
	for _, c := range codes {
		out = append(out, b.landName(c))
	}
	return out
}

// starred marks a neighbour of bread in a list.
const starred = " *"

const starSays = "* Next to bread: a neighbour of bread, told here because people eat it as bread or beside it."

// breadCards are breads as cards; under each stands what they are sorted by, the kind for those by name.
func (b *Book) breadCards(of breads.List, by breads.By) (out []leaves.Card) {
	for _, x := range of {
		under := x.Kind
		switch by {
		case breads.ByLand:
			under = some(b.lands(x.Lands), 2)
		case breads.ByGrain:
			under = orUnknown(x.Grain)
		case breads.ByName, breads.ByKind:
		}
		if x.Beside {
			under += starred
		}
		out = append(out, b.card(bread, b.one(bread, x.ID), under))
	}
	return out
}

// listed is a list of breads as cards of photographs.
func (b *Book) listed(title string, of breads.List, by breads.By, from int, middle leaves.Button, foot ...leaves.Button) leaves.Leaf {
	const each = 12
	out := carded{
		Leaf:  leaves.Leaf{Title: title, Kind: compendium.Sourced, Credit: "Words: " + wiki + ". " + eachOwn, Middle: middle, Foot: foot},
		cards: b.breadCards(of, by), wide: each, tall: each, across: 4, down: 3, lowWide: 280, lowTall: 340,
	}
	at := leaves.PartOf(len(of), each, from)
	right := ""
	if at.Pages > 1 {
		right = of[at.From].Name + " to " + of[at.To-1].Name
	}
	out.over = []leaves.Block{bar(fmt.Sprintf("%s, by %s", count(len(of), "bread"), sortedBy[by]), right)}
	if slices.ContainsFunc(of[at.From:at.To], func(x *breads.Bread) bool { return x.Beside }) {
		out.under = []leaves.Block{leaves.Note{Words: starSays}}
	}
	return out.from(from)
}

// allBreads is the list of all, sorted as the reader has it (FR-023).
func (b *Book) allBreads(from int, d leaves.Reckoner) leaves.Leaf {
	by := d.At(sortDial)
	next := (by + 1) % len(sortedBy)
	return b.listed("All breads", b.Breads.Sorted(breads.By(by), b.landName), breads.By(by), from, back(Breads),
		way("Choose", Breads, chooseView, ""), chosen("Sort by "+sortedBy[next], sortDial, next))
}

// The groups of breads that other pages lead to, before the name of one: grouped is one's link.
const (
	byCooking = "cooked:"
	byRaising = "raised:"
	byGrain   = "holds:" // the page of a grain
	noLand    = "no country"
)

func grouped(id string) leaves.Link { return leaves.At(Breads, groupView, id) }

// ofGroup are the breads of a group with what the group is called.
func (b *Book) ofGroup(id string) (string, breads.List) {
	if id == noLand {
		return "Breads with no country", b.Breads.Where(func(x *breads.Bread) bool { return len(x.Lands) == 0 })
	}
	if way, is := strings.CutPrefix(id, byCooking); is {
		return capital(way), b.Breads.Chosen(breads.Pick{Field: breads.Cooked, Of: way})
	}
	if by, is := strings.CutPrefix(id, byRaising); is {
		return "Raised by " + by, b.Breads.Chosen(breads.Pick{Field: breads.Raised, Of: by})
	}
	page, is := strings.CutPrefix(id, byGrain)
	if t := b.one(grain, page); is && t != nil {
		return "Breads: " + t.Name, b.holding(page)
	}
	return "", nil
}

func (b *Book) group(id string, from int) (leaves.Leaf, bool) {
	title, of := b.ofGroup(id)
	if len(of) == 0 {
		return leaves.Leaf{}, false
	}
	var middle leaves.Button
	switch {
	case id == noLand:
		middle = back(World)
	case strings.HasPrefix(id, byCooking):
		middle = way("By oven", Mill, byOvenView, "")
	case strings.HasPrefix(id, byRaising):
		middle = way("Sourdough", Dough, sourdoughView, "")
	default:
		middle = way("The grain", Grain, grainView, strings.TrimPrefix(id, byGrain))
	}
	return b.listed(title, of, breads.ByName, from, middle), true
}
