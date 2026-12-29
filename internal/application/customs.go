package application

import (
	"cmp"
	"slices"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/geography"
	"remarkablepro-common/domain/told"

	"inkbread/internal/domain/world"
)

// The views of Customs.
const (
	customView = "custom"
	classView  = "class"
	daysView   = "days"
	landsView  = "lands"
	landView   = "land"
	lavashView = "lavash"
)

func (b *Book) customs(at leaves.Link) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.customsHome(), true
	case customView:
		return b.custom(at.ID)
	case classView:
		return b.customList("Customs: "+at.ID, b.Customs.Of(at.ID), at.From)
	case landView:
		return b.customList("Customs of "+at.ID, b.Customs.In(at.ID), at.From)
	case daysView:
		return b.throughYear(at.From), true
	case landsView:
		return b.customLands(at.From), true
	case lavashView:
		return b.lavash(), true
	}
	return leaves.Leaf{}, false
}

// shownCustoms are those with a photograph that the first page shows.
var shownCustoms = strings.Fields("challah korovai pan-de-muerto lussekatt kolach cesnica stollen injera-meal ruisreikaleipa altamura rewena king-cake")

// classes are the sorts of custom, the one with the most first.
func (b *Book) classes() (out []string) {
	for _, c := range b.Customs {
		if !slices.Contains(out, c.Class) {
			out = append(out, c.Class)
		}
	}
	slices.SortStableFunc(out, func(x, y string) int { return cmp.Compare(len(b.Customs.Of(y)), len(b.Customs.Of(x))) })
	return out
}

// customsHome is the page Customs opens on (FR-035).
func (b *Book) customsHome() leaves.Leaf {
	sorts := leaves.See{Title: "Sorts of custom"}
	for _, c := range b.classes() {
		sorts.Ways = append(sorts.Ways, way(capital(c)+"  "+figure(len(b.Customs.Of(c))), Customs, classView, c))
	}
	page := func(n, across, low int) []leaves.Block {
		cards := make([]leaves.Card, n)
		for i, id := range shownCustoms[:n] {
			cards[i] = b.card(custom, b.one(custom, id), b.Customs.One(id).Occasion)
		}
		return []leaves.Block{bar(count(len(b.Customs), "custom")+" with bread, grain or flour", "a choice for this page"), leaves.Grid{Cards: cards, Across: across, Low: low}, sorts}
	}
	return leaves.Leaf{
		Title: "Bread and custom", Kind: compendium.Sourced, Credit: "Told from " + wiki + ". " + eachOwn,
		Wide: []leaves.Column{{Share: 1, Blocks: page(8, 4, 290)}}, Tall: page(12, 3, 300),
		Foot: []leaves.Button{way("Through the year", Customs, daysView, ""), way("By country", Customs, landsView, ""), way("Lavash, listed twice", Customs, lavashView, "")},
	}
}

// occasion is what a custom is for; not known where our source gives nothing.
func occasion(c *world.Custom) string { return cmp.Or(c.Occasion, notKnown) }

// landsListed is how many countries of a custom have room in a list; its own page names all.
const landsListed = 3

func (b *Book) customRows(of world.Customs) (out []leaves.Item) {
	for _, c := range of {
		t := b.one(custom, c.ID)
		out = append(out, leaves.Item{Name: t.Name, Under: cmp.Or(some(c.Lands, landsListed), "no country named"), End: occasion(c), Act: b.pages.Act(told.Ref(custom + "/" + c.ID))})
	}
	return out
}

func (b *Book) customList(title string, of world.Customs, from int) (leaves.Leaf, bool) {
	if len(of) == 0 {
		return leaves.Leaf{}, false
	}
	return compendium.List{Title: title, Credit: "Told from " + wiki + ".", Rows: b.customRows(of), Wide: 16, Tall: 16, Middle: back(Customs)}.Leaf(from), true
}

// throughYear are the customs of a day, from January on.
func (b *Book) throughYear(from int) leaves.Leaf {
	of := b.Customs.Through()
	return compendium.List{
		Title: "Customs through the year", Credit: "Told from " + wiki + ".", Rows: b.customRows(of), Wide: 14, Tall: 15, Middle: back(Customs),
		Over: []leaves.Block{bar("From January to December", count(len(of), "custom")),
			leaves.Note{Words: "Easter, Passover and what hangs on them move from year to year and stand here about where they fall. The other " + figure(len(b.Customs)-len(of)) + " customs are of no day."}},
	}.Leaf(from)
}

// customLands are the countries that a custom is told of in.
func (b *Book) customLands(from int) leaves.Leaf {
	lands := b.Customs.Lands()
	list := compendium.List{Title: "Customs by country", Credit: "Told from " + wiki + ".", Wide: 24, Tall: 17, Middle: back(Customs), Over: []leaves.Block{bar("Countries that a custom is told of in", figure(len(lands)))}}
	for _, l := range lands {
		list.Rows = append(list.Rows, leaves.Item{Name: l, End: count(len(b.Customs.In(l)), "custom"), Act: leaves.To(leaves.At(Customs, landView, l))})
	}
	return list.Leaf(from)
}

// custom is the page of one.
func (b *Book) custom(id string) (leaves.Leaf, bool) {
	c := b.Customs.One(id)
	if c == nil {
		return leaves.Leaf{}, false
	}
	return b.thing(custom, id, b.all(custom), func(_ *almanac.Thing, p *compendium.Page) {
		p.Facts = [][2]string{{"Sort", c.Class}, {"Occasion", occasion(c)}}
		if len(c.Lands) > 0 {
			p.Facts = append(p.Facts, [2]string{"Told of in", strings.Join(c.Lands, ", ")})
		}
		if c.Own != "" {
			p.Facts = append(p.Facts, [2]string{"Its own name", c.Own + " (" + c.Tongue + ")"})
		}
	})
}

// The two entries of lavash in UNESCO's list, by the codes of their countries.
var (
	lavashAlone    = leaves.Fill{Hue: leaves.Orange, Pattern: "up"}
	lavashTogether = leaves.Fill{Hue: leaves.Yellow, Pattern: "dots"}
	lavashFive     = []string{"TR", "AZ", "IR", "KZ", "KG"}
	lavashOf       = geography.Extent{West: 24, South: 23, East: 83, North: 57, Squeeze: 1, MostZoom: 1}
)

// lavash is one bread with its two entries, always together (FR-036).
func (b *Book) lavash() leaves.Leaf {
	fills := map[string]leaves.Fill{"AM": lavashAlone}
	for _, c := range lavashFive {
		fills[c] = lavashTogether
	}
	where := func(low, most int) leaves.Draw {
		return leaves.Draw{What: b.twoLists(fills), Low: low, Most: most, Weight: 1}
	}
	key := leaves.Key{Across: 2, Rows: []leaves.Keyed{{Fill: lavashAlone, Words: "the entry of 2014"}, {Fill: lavashTogether, Words: "the entry of 2016"}}}
	entries := leaves.Told{Parts: [][2]string{{"2014", b.said(lavashView, 0)[0]}, {"2016", b.said(lavashView, 1)[0]}}}
	name, note := leaves.Name{Name: "Lavash", Under: "One bread, two entries"}, says(b.said(lavashView, 2)...)
	shot := func(low int) []leaves.Block { return b.pages.Shot(lavashView, low, 0, 0) }
	return about(leaves.Leaf{
		Title: "Lavash, listed twice", Kind: compendium.Sourced, Credit: b.pages.Credit(b.one(words, lavashView).Words, lavashView) + " " + outlines, Middle: back(Customs),
		Wide: []leaves.Column{{Share: 1.25, Blocks: []leaves.Block{where(620, 0), key}}, {Share: 1, Blocks: []leaves.Block{pair(.62, shot(330), []leaves.Block{name}), entries, note}}},
		Tall: []leaves.Block{where(640, 820), key, pair(.62, shot(420), []leaves.Block{name, note}), entries},
		Foot: []leaves.Button{{Label: "The bread", Act: b.pages.Act("bread/lavash")}, back(History)},
	}, "page/"+lavashView, "Lavash, listed twice", b.one(words, lavashView))
}

// twoLists is the map of the six countries, each with its name.
func (b *Book) twoLists(fills map[string]leaves.Fill) leaves.Drawing {
	type named struct {
		name     string
		at, land geography.Place // where the name stands; for a small land also what its line goes to
	}
	const px, up, dot = 38, 12, 8
	labels := []named{
		{name: "Turkey", at: geography.Place{Lon: 33, Lat: 38.6}}, {name: "Iran", at: geography.Place{Lon: 54, Lat: 32.2}}, {name: "Kazakhstan", at: geography.Place{Lon: 67, Lat: 48.4}},
		{"Armenia", geography.Place{Lon: 39.5, Lat: 46.5}, geography.Place{Lon: 44.9, Lat: 40.3}}, {"Azerbaijan", geography.Place{Lon: 53.8, Lat: 43.4}, geography.Place{Lon: 48.6, Lat: 40.4}},
		{"Kyrgyzstan", geography.Place{Lon: 74, Lat: 37.4}, geography.Place{Lon: 74.6, Lat: 41.4}},
	}
	return func(r leaves.Room) []leaves.Mark {
		out := []leaves.Mark{leaves.Lands{W: r.W, H: r.H, Extent: lavashOf, Of: b.Outlines, Fills: fills, Edge: 3}}
		on := lavashOf.On(lavashOf.Whole(), int(r.W), int(r.H))
		for _, l := range labels {
			x, y := on.Pixel(l.at)
			if l.land != (geography.Place{}) {
				q, s := on.Pixel(l.land)
				out = append(out, leaves.Line(x, y-up, q, s, 4, ""), leaves.Disc{X: q, Y: s, R: dot, Fill: black})
			}
			out = append(out, leaves.Text{Words: l.name, X: x, Y: y, Px: px, Looks: leaves.Bold, Anchor: leaves.Middle, Halo: true})
		}
		return out
	}
}
