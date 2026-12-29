package application

import (
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/told"

	"inkbread/internal/domain/breads"
	"inkbread/internal/domain/measured"
)

// The views of Grain and flour.
const (
	grainView     = "grain"
	grainsView    = "grains"
	kernelView    = "kernel"
	wheatsView    = "wheats"
	floursView    = "flours"
	flourView     = "flour"
	harvestView   = "harvest"
	harvestedView = "harvested"
	cropsView     = "crops"
)

// cropDial is the crop whose harvest shows.
const cropDial = "grain.crop"

func (b *Book) grainRack(r dials.Rack) { r[cropDial] = upTo(len(b.Crops) - 1) }

func (b *Book) grain(at leaves.Link, d leaves.Reckoner) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.grains(), true
	case grainsView:
		return b.allGrains(at.From), true
	case grainView:
		return b.aGrain(at.ID)
	case kernelView:
		return b.kernel(), true
	case wheatsView:
		return b.wheats(), true
	case floursView:
		return b.flours(at.From), true
	case flourView:
		return b.thing(flour, at.ID, b.all(flour), nil)
	case harvestView:
		return b.harvest(d), true
	case harvestedView:
		return b.harvested(at.From, d), true
	case cropsView:
		return b.crops(d), true
	}
	return leaves.Leaf{}, false
}

// The grain that is all the wheats together and the one that a bread counts for whose source says wheat alone.
const everyWheat, plainWheat = "wheat", "common-wheat"

// holding are the breads that name a grain; those of all the wheats name any of them.
func (b *Book) holding(id string) breads.List {
	return b.Breads.Where(func(x *breads.Bread) bool {
		return slices.ContainsFunc(x.Grains, func(g string) bool { return g == id || id == everyWheat && glutenGrains[g] == everyWheat })
	})
}

// inBreads is how many of the breads name a grain, in words.
func (b *Book) inBreads(id string) string {
	if n := len(b.holding(id)); n > 0 {
		return "in " + count(n, "bread")
	}
	return "in none of our breads"
}

// shownGrains stand on the first page.
var shownGrains = strings.Fields("common-wheat durum-wheat spelt emmer einkorn rye barley maize sorghum teff rice buckwheat")

const notAllWheat = "Not every bread is of wheat: maize, sorghum, teff, rice and cassava each carry breads of their own."

// grains is the page Grain and flour opens on (FR-037).
func (b *Book) grains() leaves.Leaf {
	cards := make([]leaves.Card, len(shownGrains))
	for i, id := range shownGrains {
		cards[i] = b.card(grain, b.one(grain, id), b.inBreads(id))
	}
	page := func(across int) []leaves.Block {
		return []leaves.Block{bar(fmt.Sprintf("%d grains and what stands in for grain", len(b.all(grain))), "a choice for this page"), leaves.Grid{Cards: cards, Across: across, Low: 290, Px: 36}, says(notAllWheat)}
	}
	return leaves.Leaf{
		Title: subjects[Grain-1], Kind: compendium.Sourced, Credit: "Counted from " + wiki + ". " + eachOwn,
		Wide: []leaves.Column{{Share: 1, Blocks: page(6)}}, Tall: page(3),
		Foot: []leaves.Button{way("All of them", Grain, grainsView, ""), way("Inside a grain", Grain, kernelView, ""), way("Four wheats", Grain, wheatsView, ""), way("Flours", Grain, floursView, ""), way("The harvest", Grain, harvestView, "")},
	}
}

// allGrains is the list of them, each with how many breads name it.
func (b *Book) allGrains(from int) leaves.Leaf {
	list := compendium.List{Title: "All the grains", Credit: "Words: " + wiki + ". " + eachOwn, Rows: b.pages.Rows(grain, b.all(grain)), Wide: 14, Tall: 14, Middle: back(Grain)}
	for i, t := range b.all(grain) {
		list.Rows[i].Under = t.Group + "; " + b.inBreads(t.ID)
	}
	return list.Leaf(from)
}

// glutenGrains are the grains of the cereals that the Food Standards Agency names as containing gluten (FR-038).
var glutenGrains = map[string]string{
	"wheat": "wheat", "common-wheat": "wheat", "durum-wheat": "wheat", "spelt": "wheat", "emmer": "wheat", "einkorn": "wheat", "khorasan-wheat": "wheat", "red-fife-wheat": "wheat", "marquis-wheat": "wheat",
	"norin-10-wheat": "wheat", "winter-wheat": "wheat", "rye": "rye", "barley": "barley", "oat": "oats",
}

// aGrain is the page of one, with the harvest of its crop where FAO has a row for it.
func (b *Book) aGrain(id string) (leaves.Leaf, bool) {
	return b.thing(grain, id, b.all(grain), func(_ *almanac.Thing, p *compendium.Page) {
		n := len(b.holding(id))
		p.Facts = [][2]string{{"Breads here that name it", figure(n)}}
		if n > 0 {
			p.Foot = append(p.Foot, leaves.Button{Label: "Its breads", Act: leaves.To(grouped(byGrain + id))})
		}
		if c := measured.Of(b.Crops, id); c != nil {
			year, v := c.Last()
			p.Facts = append(p.Facts, [2]string{fmt.Sprintf("World harvest, %d", year), millions(v) + " million t"})
			if wheat := measured.Of(b.Crops, "wheat"); c != wheat {
				_, w := wheat.Last()
				p.Facts = append(p.Facts, [2]string{"Wheat, for comparison", millions(w) + " million t"})
			}
			p.Credit = "Harvest: " + fao + "."
			p.Foot = append(p.Foot, leaves.Button{Label: "Its harvest", Act: leaves.To(leaves.At(Grain, harvestView, ""), leaves.Preset{Dial: cropDial, To: slices.Index(b.Crops, c)})})
		}
		if id == plainWheat {
			p.More = append(p.More, leaves.Note{Words: "A bread whose source says wheat and no more is counted here."})
		}
		if of, named := glutenGrains[id]; named {
			p.Facts = append(p.Facts, [2]string{"Holds gluten", "yes"})
			p.More = append(p.More, leaves.Note{Words: capital(of) + " is one of the cereals containing gluten that the Food Standards Agency names. " + openLaw})
		}
	})
}

// openLaw is what the licence of the public authorities of the United Kingdom asks for.
const openLaw = "Contains public sector information licensed under the Open Government Licence v3.0."

// millions is a harvest in millions of tonnes: a small one to the tenth.
func millions(tonnes float64) string {
	const million, tenths, whole = 1e6, 100, 3
	if v := tonnes / million; v < tenths {
		return fmt.Sprintf("%.1f", v)
	}
	return leaves.Digits(tonnes/million, whole+1)
}

// kernel is a grain of wheat cut open (FR-039).
func (b *Book) kernel() leaves.Leaf {
	shots := []string{b.shot(kernelView, 0), b.one(flour, "flour").Photographs[0]}
	pictures := leaves.Draw{What: leaves.Beside(b.pages.Picture(shots[0]), b.pages.Picture(shots[1])), Low: 230, Most: 420}
	note := leaves.Note{Words: "Bran at the left, white flour at the right."}
	out := leaves.Leaf{
		Title: "Inside a grain of wheat", Kind: compendium.Schematic, Credit: b.pages.Credit(b.one(words, kernelView).Words, shots...) + " The drawing is ours and not to scale.", Middle: back(Grain),
		Foot: []leaves.Button{way("Stones and rollers", Mill, grindView, ""), way("Flours", Grain, floursView, ""), way("Bran", Grain, grainView, "bran")},
	}
	return beside(out, 1.7, []leaves.Block{leaves.Draw{What: kernelDrawn, Low: 800, Weight: 1}}, []leaves.Block{says(b.said(kernelView)...), pictures, note})
}

// The parts of a wheat that a trial measured, each a bar.
var wheatParts = []struct {
	name string
	of   func(measured.Wheat) float64
	fill leaves.Fill
}{
	{"protein", func(w measured.Wheat) float64 { return w.Protein }, leaves.Fill{Hue: leaves.Blue, Pattern: "level"}},
	{"starch", func(w measured.Wheat) float64 { return w.Starch }, flourFill},
	{"fibre", func(w measured.Wheat) float64 { return w.Fibre }, leaves.Fill{Hue: leaves.Green, Pattern: "up"}},
}

// wheats is four wheats of one trial (FR-040).
func (b *Book) wheats() leaves.Leaf {
	const top, room, head, thin = 70, 130, 56, 5
	four := func(r leaves.Room) (out []leaves.Mark) {
		each := r.H / float64(len(b.Sets.Wheats))
		for i, w := range b.Sets.Wheats {
			y := each * float64(i)
			out = append(out, text(w.Name, 0, y+36, 38, leaves.Start, leaves.Bold, r.W))
			deep := (each - head) / float64(len(wheatParts))
			for k, p := range wheatParts {
				at, wide := y+head-8+deep*float64(k), (r.W-room)*p.of(w)/top
				out = append(out, leaves.Box(0, at, wide, deep-thin, p.fill, 3), text(leaves.Exact(p.of(w)), wide+14, at+deep/2+10, 34, leaves.Start, leaves.Plain, room-14))
			}
		}
		return out
	}
	key := leaves.Key{Across: len(wheatParts)}
	for _, p := range wheatParts {
		key.Rows = append(key.Rows, leaves.Keyed{Fill: p.fill, Words: p.name})
	}
	shots := []string{b.one(grain, "einkorn").Photographs[0], b.one(grain, "spelt").Photographs[0]}
	pictures := leaves.Draw{What: leaves.Beside(b.pages.Picture(shots[0]), b.pages.Picture(shots[1])), Low: 300, Most: 460}
	note := leaves.Note{Words: "Einkorn in the ear; spelt without its husk and in it."}
	said := says("Wholemeal of four wheats grown in one trial. Figures are in 100 parts of dry matter, each the average of the varieties tried.")
	see := b.pages.See("", "grain/einkorn", "grain/emmer", "grain/spelt", "page/strength")
	chart := []leaves.Block{leaves.Draw{What: four, Low: 700, Weight: 1}, key}
	return leaves.Leaf{
		Title: "Four wheats, one trial", Kind: compendium.Measured, Credit: b.studied("PMC8066832", "Table 2") + " " + b.pages.Credit(nil, shots...), Middle: back(Grain),
		Wide: []leaves.Column{{Share: 1.5, Blocks: chart}, {Share: 1, Blocks: flat([]leaves.Block{pictures, note, said}, see)}},
		Tall: flat([]leaves.Block{said}, chart, []leaves.Block{pictures, note}, see),
		Foot: []leaves.Button{b.theStudy("PMC8066832")},
	}
}

// studied is the credit of what one of the studies measured: who, where and when. Its title stands on its own page, which
// a button of each such page leads to.
func (b *Book) studied(id, where string) string {
	return fmt.Sprintf("%s, %s, CC BY 4.0.", b.byWhom(id), where)
}

// byWhom is who made a study, where it stands and its year.
func (b *Book) byWhom(id string) string {
	of := strings.Split(b.one(study, id).Facts[0].From.Name, ", ")
	return of[0] + ", " + strings.Join(of[len(of)-2:], ", ")
}

func (b *Book) theStudy(id string) leaves.Button {
	return leaves.Button{Label: "The study", Act: b.pages.Act(told.Ref(study + "/" + id))}
}

// flours is all the flours and meals as cards, with bran at their end (FR-041).
func (b *Book) flours(from int) leaves.Leaf {
	out := carded{
		Leaf: leaves.Leaf{Title: "Flours", Kind: compendium.Sourced, Credit: "Words: " + wiki + ". " + eachOwn, Middle: back(Grain),
			Foot: []leaves.Button{way("Strong and weak", Dough, strengthView, ""), way("What the law adds", Dough, lawView, "")}},
		cards: b.cards(flour, b.all(flour), func(t *almanac.Thing) string { return t.Under }), wide: 8, tall: 8, across: 4, down: 2, lowWide: 300, lowTall: 300,
		over: []leaves.Block{bar(fmt.Sprintf("%d flours and meals", len(b.all(flour))), "")},
		under: []leaves.Block{says(b.said(floursView)...),
			leaves.Note{Words: "Flour types of different countries are not turned into one another: their scales measure different things."}},
	}
	return out.from(from)
}
