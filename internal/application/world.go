package application

import (
	"cmp"
	"fmt"
	"slices"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/geography"
	"remarkablepro-common/domain/told"

	"inkbread/internal/domain/breads"
	"inkbread/internal/domain/world"
)

// The views of The world.
const (
	listView      = "list"
	nearerView    = "nearer"
	countryView   = "country"
	whereView     = "where"
	maizeView     = "maize"
	steamedView   = "steamed"
	africaView    = "africa"
	protectedView = "protected"
	namesView     = "names"
	yearsView     = "years"
)

// nearDial is the part of the world that is drawn nearer; countrySortDial what the breads of a country are sorted by.
const (
	nearDial        = "world.near"
	countrySortDial = "world.sort"
)

// worldOf is the part of the world the map shows, nearerOf the parts that can be drawn nearer.
var (
	worldOf  = geography.Extent{West: -128, South: -47, East: 180, North: 71, Squeeze: 1, MostZoom: 1}
	nearerOf = []struct {
		name string
		of   geography.Extent
	}{
		{"Europe", geography.Extent{West: -12, South: 34, East: 42, North: 66, Squeeze: 1, MostZoom: 1}},
		{"Middle East", geography.Extent{West: 24, South: 12, East: 78, North: 46, Squeeze: 1, MostZoom: 1}},
		{"Asia", geography.Extent{West: 64, South: -11, East: 148, North: 50, Squeeze: 1, MostZoom: 1}},
		{"Africa", geography.Extent{West: -20, South: -36, East: 54, North: 38, Squeeze: 1, MostZoom: 1}},
		{"North America", geography.Extent{West: -128, South: 6, East: -58, North: 56, Squeeze: 1, MostZoom: 1}},
		{"South America", geography.Extent{West: -84, South: -40, East: -32, North: 14, Squeeze: 1, MostZoom: 1}},
	}
)

// counted are the fills of a country by how many breads are told of there, the most first; From is the least of each.
var counted = []struct {
	from int
	fill leaves.Fill
	said string
}{
	{10, leaves.Fill{Hue: leaves.Orange, Pattern: "grid"}, "10 breads or more"}, {3, leaves.Fill{Hue: leaves.Yellow, Pattern: "up"}, "3 to 9"}, {1, leaves.Fill{Hue: leaves.Cyan, Pattern: "dots"}, "1 or 2"},
}

const (
	toldOf  = "A country is one where our source tells of the bread. It is never a proof of where the bread began."
	dotSize = 7
)

func (b *Book) worldRack(r dials.Rack) {
	r[nearDial] = upTo(len(nearerOf) - 1)
	r[countrySortDial] = upTo(1)
}

func (b *Book) world(at leaves.Link, d leaves.Reckoner) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.breadMap(), true
	case listView:
		return b.byCountry(at.From), true
	case nearerView:
		return b.nearer(d), true
	case countryView:
		return b.country(at.ID, at.From, d)
	case whereView:
		return b.where(told.Ref(at.ID))
	case maizeView, steamedView, africaView:
		return b.tradition(at.View), true
	case protectedView:
		return b.protected(), true
	case namesView:
		return b.names(at.From), true
	case yearsView:
		return b.namesByYear(at.From), true
	}
	return leaves.Leaf{}, false
}

// toldIn are the countries with how many breads are told of in each, the most first and then by name.
func (b *Book) toldIn() (out []across) {
	for _, l := range b.all(land) {
		n := len(b.Breads.Told(l.ID))
		out = append(out, across{name: l.Name, said: figure(n), value: float64(n), act: b.pages.Act(told.Ref(land + "/" + l.ID))})
	}
	slices.SortStableFunc(out, func(a, c across) int { return cmp.Compare(c.value, a.value) })
	return out
}

// outlined says whether the map has the outline of one of some countries.
func (b *Book) outlined(codes []string) bool {
	return slices.ContainsFunc(codes, func(c string) bool { return b.Outlines.Land(c) != nil })
}

// atlas is a map with the fill of each country and a red dot for each place named for a bread; a tap opens a country.
func (b *Book) atlas(of geography.Extent, edge float64) leaves.Drawing {
	fills, acts := map[string]leaves.Fill{}, map[string]leaves.Act{}
	for _, l := range b.all(land) {
		n := len(b.Breads.Told(l.ID))
		for _, s := range counted {
			if n >= s.from {
				fills[l.ID], acts[l.ID] = s.fill, b.pages.Act(told.Ref(land+"/"+l.ID))
				break
			}
		}
	}
	return func(r leaves.Room) []leaves.Mark {
		out := []leaves.Mark{leaves.Lands{W: r.W, H: r.H, Extent: of, Of: b.Outlines, Fills: fills, Acts: acts, Edge: edge}}
		on := of.On(of.Whole(), int(r.W), int(r.H))
		for _, s := range b.breadSpots() {
			if x, y := on.Pixel(geography.Place{Lon: s.Lon, Lat: s.Lat}); within(r, x, y, dotSize) {
				out = append(out, leaves.Disc{X: x, Y: y, R: dotSize, Fill: leaves.Fill{Hue: leaves.Red}, Edge: 2})
			}
		}
		return out
	}
}

func within(r leaves.Room, x, y, air float64) bool {
	return x > air && y > air && x < r.W-air && y < r.H-air
}

// breadSpots are the places that are named for a bread.
func (b *Book) breadSpots() (out []world.Spot) {
	for _, s := range b.Spots {
		if sort, _ := told.Ref(s.Of).Of(); sort == bread {
			out = append(out, s)
		}
	}
	return out
}

// stepsKey is the key of the map.
func (b *Book) stepsKey(across int) []leaves.Block {
	key := leaves.Key{Across: across}
	for _, s := range counted {
		key.Rows = append(key.Rows, leaves.Keyed{Fill: s.fill, Words: s.said})
	}
	key.Rows = append(key.Rows, leaves.Keyed{Fill: white, Words: "none told of"})
	return []leaves.Block{key}
}

func (b *Book) dotSaid() string {
	return fmt.Sprintf("A red dot: one of %d places named for a bread, a town or the middle of a region.", len(b.breadSpots()))
}

var traditions = []told.Ref{"page/maize", "page/steamed", "page/africa", "page/protected"}

// breadMap is the page The world opens on (FR-031).
func (b *Book) breadMap() leaves.Leaf {
	const first = 10
	most, map1 := b.toldIn(), b.atlas(worldOf, 2)
	see := b.pages.See("", traditions...)
	words := says(b.dotSaid(), toldOf, "A tap on a country opens it.")
	return leaves.Leaf{
		Title: "Where breads are told of", Kind: compendium.Sourced, Credit: "Counted from " + wiki + ". " + outlines,
		Wide: []leaves.Column{{Share: 1, Blocks: flat([]leaves.Block{leaves.Draw{What: map1, Low: 640, Weight: 1}}, b.stepsKey(4), []leaves.Block{words}, see)}},
		Tall: flat([]leaves.Block{leaves.Draw{What: map1, Low: 560, Most: 720}}, b.stepsKey(2), []leaves.Block{words, bar("Told of in the most breads", fmt.Sprintf("%d countries and peoples", len(most))),
			barred{left: 280, right: 110, fill: crustFill, low: 48, most: 60}.of(most[:first])}, see),
		Foot: []leaves.Button{way("Countries, A to Z", World, listView, ""), way("Nearer", World, nearerView, ""), {Label: capital(noCountrySaid), Act: leaves.To(grouped(noLand))}},
	}
}

const noCountrySaid = "breads with no country"

// nearer is a part of the world, drawn nearer.
func (b *Book) nearer(d leaves.Reckoner) leaves.Leaf {
	at := d.At(nearDial)
	parts := leaves.Choices{Across: 3, Low: 90, Most: 100}
	for i, p := range nearerOf {
		of := chosen(p.name, nearDial, i)
		if of.On = i == at; of.On {
			of.Act = leaves.Act{} // it is what shows
		}
		parts.Of = append(parts.Of, of)
	}
	page := func(across int) []leaves.Block {
		return flat([]leaves.Block{parts, leaves.Draw{What: b.atlas(nearerOf[at].of, 3), Low: 600, Weight: 1}}, b.stepsKey(across), []leaves.Block{says(b.dotSaid(), "A tap on a country opens it.")})
	}
	return leaves.Leaf{
		Title: "Nearer: " + nearerOf[at].name, Kind: compendium.Sourced, Credit: "Counted from " + wiki + ". " + outlines, Middle: back(World),
		Wide: []leaves.Column{{Share: 1, Blocks: page(4)}}, Tall: page(2),
	}
}

// byCountry is every country and people that a bread is told of in.
func (b *Book) byCountry(from int) leaves.Leaf {
	list := compendium.List{
		Title: "Countries, A to Z", Credit: "Counted from " + wiki + ".", Wide: 24, Tall: 17, Middle: back(World),
		Over: []leaves.Block{bar(fmt.Sprintf("%d countries and peoples", len(b.all(land))), "breads told of there")},
	}
	for _, l := range b.all(land) {
		list.Rows = append(list.Rows, leaves.Item{Name: l.Name, End: figure(len(b.Breads.Told(l.ID))), Act: b.pages.Act(told.Ref(land + "/" + l.ID))})
	}
	return list.Leaf(from)
}

// where is a bread or a mill on the map: the countries it is told of in and its place.
func (b *Book) where(ref told.Ref) (leaves.Leaf, bool) {
	const degrees, high = 14, 9
	sort, id := ref.Of()
	spot := b.spotted(ref)
	var lands []string
	if x := b.Breads.One(id); sort == bread && x != nil {
		lands = x.Lands
	}
	if spot == nil && !b.outlined(lands) {
		return leaves.Leaf{}, false
	}
	t := b.Almanac.One(ref)
	fills, acts := map[string]leaves.Fill{}, map[string]leaves.Act{}
	for _, c := range lands {
		fills[c], acts[c] = counted[1].fill, b.pages.Act(told.Ref(land+"/"+c))
	}
	drawing := func(of geography.Extent, edge, size float64) leaves.Drawing {
		return func(r leaves.Room) []leaves.Mark {
			out := []leaves.Mark{leaves.Lands{W: r.W, H: r.H, Extent: of, Of: b.Outlines, Fills: fills, Acts: acts, Edge: edge}}
			if spot != nil {
				x, y := of.On(of.Whole(), int(r.W), int(r.H)).Pixel(geography.Place{Lon: spot.Lon, Lat: spot.Lat})
				out = append(out, leaves.Disc{X: x, Y: y, R: size, Fill: leaves.Fill{Hue: leaves.Red}, Edge: 4})
			}
			return out
		}
	}
	var key []leaves.Block
	var said []string
	if len(lands) > 0 {
		key = append(key, leaves.Key{Rows: []leaves.Keyed{{Fill: counted[1].fill, Words: "told of in " + some(b.lands(lands), 6)}}})
		said = append(said, toldOf)
	}
	if spot != nil {
		key = append(key, leaves.Key{Rows: []leaves.Keyed{{Fill: leaves.Fill{Hue: leaves.Red}, Words: "the dot: " + spot.Name}}})
		said = append(said, "A dot marks a town or about the middle of a region.")
	}
	whole := leaves.Draw{What: drawing(worldOf, 2, 12), Low: 400, Weight: 1}
	out := leaves.Leaf{Title: t.Name + " on the map", Kind: compendium.Sourced, Credit: "Places: " + wiki + ". " + outlines, Middle: b.wayTo(sort, ref)}
	under := append(key, says(said...))
	if spot == nil {
		return both(out, append([]leaves.Block{whole}, under...)...), true
	}
	near := geography.Extent{West: spot.Lon - degrees, East: spot.Lon + degrees, South: spot.Lat - high, North: spot.Lat + high, Squeeze: 1, MostZoom: 1}
	return beside(out, 1, []leaves.Block{bar("The world", ""), whole}, append([]leaves.Block{bar("Nearer: "+spot.Name, ""), leaves.Draw{What: drawing(near, 3, 18), Low: 400, Weight: 1}}, under...)), true
}

// wayTo is the way back to the page of a thing.
func (b *Book) wayTo(sort string, ref told.Ref) leaves.Button {
	return leaves.Button{Label: capital(b.pages.Homes[sort].One), Act: b.pages.Act(ref)}
}

// country is the page of one: its breads, with a number on the map for each of those on the page that has a place
// (FR-032).
func (b *Book) country(code string, from int, d leaves.Reckoner) (leaves.Leaf, bool) {
	const each, low, keysBelow = 9, 226, 3
	l := b.one(land, code)
	if l == nil {
		return leaves.Leaf{}, false
	}
	by := d.At(countrySortDial)
	of := b.Breads.Told(code).Sorted(breads.By(by), b.landName)
	at := leaves.PartOf(len(of), each, from)
	here := of[at.From:at.To]
	head := []leaves.Block{bar("Breads told of in "+l.Name, count(len(of), "bread"))}
	cards := leaves.Grid{Cards: b.breadCards(here, breads.ByName), Across: 3, Low: low}
	out := leaves.Leaf{Title: l.Name, Kind: compendium.Sourced, Credit: eachOwn + " " + outlines, Middle: way("World", World, "", ""), Called: l.Name, Matter: b.matter(land, l), Listing: leaves.Listing{Rows: len(of), Wide: each, Tall: each}}
	if len(of) > 1 {
		out.Foot = append(out.Foot, chosen("Sort by "+sortedBy[1-by], countrySortDial, 1-by))
	}
	if len(b.Customs.In(l.Name)) > 0 {
		out.Foot = append(out.Foot, way("Its customs", Customs, landView, l.Name))
	}
	if b.Outlines.Land(code) == nil {
		return both(out, append(head, cards)...), true
	}
	what, keys := b.numbered(code, here)
	words := []leaves.Block{leaves.Note{Words: "No bread on this page has a place of its own on the map."}}
	if len(keys.Rows) > 0 {
		words = []leaves.Block{keys, leaves.Note{Words: "A number: a town or the middle of a region."}}
	}
	beside, share := words, .62
	if len(keys.Rows) > keysBelow { // two lines side by side leave the map its room
		keys.Across, share = 2, 1
		beside = append([]leaves.Block{keys}, words[1:]...)
	}
	out.Wide = []leaves.Column{{Share: share, Blocks: append([]leaves.Block{leaves.Draw{What: what, Low: 220, Weight: 1}}, beside...)}, {Share: 1, Blocks: append(head, cards)}}
	out.Tall = append(head[:1:1], cards, leaves.Split{Parts: []leaves.Column{{Share: 1, Blocks: []leaves.Block{leaves.Draw{What: what, Low: 320, Weight: 1}}}, {Share: 1, Blocks: words}}})
	return out, true
}

// matter is what a page is of, for its notes and its bookmark.
func (b *Book) matter(sort string, t *almanac.Thing) worded.Thing {
	return b.pages.Leaf(compendium.Page{Ref: told.Ref(sort + "/" + t.ID), Thing: t}).Matter
}
