package application

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/told"

	"inkbread/internal/domain/breads"
	"inkbread/internal/domain/world"
)

// tradition is a page of breads that are not of the wheat loaf, on its own (FR-033).
type tradition struct {
	title string
	right func(b *Book) string
	ids   string
	see   []told.Ref
}

// traditionViews are the three in the order the arrows go.
var traditionViews = []string{maizeView, steamedView, africaView}

var traditionOf = map[string]tradition{
	maizeView: {"Maize and cassava", func(b *Book) string {
		return fmt.Sprintf("%d breads of maize, %d of cassava", len(b.Breads.Chosen(breads.Pick{Field: breads.Grain, Of: "maize"})), len(b.Breads.Chosen(breads.Pick{Field: breads.Grain, Of: "cassava"})))
	}, "corn-tortilla arepa casabe pupusa tlacoyo pao-de-queijo cornbread bammy chipa", []told.Ref{"grain/maize", "grain/cassava", "mill/metate", "moment/maize-cooked-with-lime"}},
	steamedView: {"Steamed breads", func(b *Book) string {
		return fmt.Sprintf("%d breads cooked in steam", len(b.Breads.Chosen(breads.Pick{Field: breads.Cooked, Of: "steam"})))
	}, "baozi mantou huajuan tingmo jjinppang wotou dampfnudel gua-bao upplandskubb", []told.Ref{"grain/common-wheat", "land/CN", "land/KR"}},
	africaView: {"Breads of Africa", func(*Book) string { return "a choice of our own" },
		"injera kisra taguella eish-shamsi eish-baladi msemmen lahoh harcha matloue", []told.Ref{"grain/teff", "grain/sorghum", "mill/quern-stone", "oven/earth-oven"}},
}

func (b *Book) tradition(view string) leaves.Leaf {
	const most = 26
	of, at := traditionOf[view], slices.Index(traditionViews, view)
	ids := strings.Fields(of.ids)
	cards := func(n int) (out []leaves.Card) {
		for _, id := range ids[:n] {
			x := b.Breads.One(id)
			under := orUnknown(b.lands(x.Lands))
			if len(under) >= most {
				under = b.landName(x.Lands[0]) + " and others"
			}
			out = append(out, b.card(bread, b.one(bread, id), under))
		}
		return out
	}
	page := func(n, across, low int) []leaves.Block {
		return flat([]leaves.Block{leaves.Say{Words: b.said(view), Plus: 2, Whole: true}, bar(of.title, of.right(b)), leaves.Grid{Cards: cards(n), Across: across, Low: low}}, b.pages.See("", of.see...))
	}
	out := leaves.Leaf{Title: of.title, Kind: compendium.Sourced, Credit: "Words: " + wiki + ". " + eachOwn, Middle: back(World), Arrows: true,
		Wide: []leaves.Column{{Share: 1, Blocks: page(8, 4, 290)}}, Tall: page(9, 3, 320)}
	if at > 0 {
		out.Before = leaves.To(leaves.At(World, traditionViews[at-1], ""))
	}
	if at < len(traditionViews)-1 {
		out.After = leaves.To(leaves.At(World, traditionViews[at+1], ""))
	}
	if view == steamedView {
		out.Foot = append(out.Foot, leaves.Button{Label: "All cooked in steam", Act: leaves.To(grouped(byCooking + "steam"))})
	}
	return out
}

// ownedBy are how many protected names each country has, the most first.
func (b *Book) ownedBy() (out []across) {
	many := map[string]int{}
	for _, n := range b.Names {
		for _, l := range n.Lands {
			many[l]++
		}
	}
	for code, n := range many {
		out = append(out, across{name: b.landName(code), said: figure(n), value: float64(n), act: b.landAct(code)})
	}
	slices.SortFunc(out, func(a, c across) int { return cmp.Or(cmp.Compare(c.value, a.value), cmp.Compare(a.name, c.name)) })
	return out
}

func (b *Book) landAct(code string) leaves.Act { return b.pages.Act(told.Ref(land + "/" + code)) }

// owned are the breads that show the protected names.
var owned = strings.Fields("pane-di-altamura coppia-ferrarese obwarzanek-krakowski pumpernickel")

const (
	nameLaw = "A protected name says where and how a thing is made. It says nothing of its taste and is never the title of a recipe here."
	nameKey = "PDO: protected designation of origin. PGI: protected geographical indication."
)

// protected is the page of the protected names (FR-034).
func (b *Book) protected() leaves.Leaf {
	const drawnMost = 9
	registered, lands := len(b.Names.Of(world.Registered)), b.ownedBy()
	var cards []leaves.Card
	for _, id := range owned {
		cards = append(cards, b.card(bread, b.one(bread, id), protectedSaid(b.Breads.One(id).Protected)))
	}
	chart := func(low, most int) leaves.Draw {
		return barred{left: 280, right: 110, fill: leaves.Fill{Hue: leaves.Green, Pattern: "dots"}, low: low, most: most, weight: 1}.of(lands[:drawnMost])
	}
	left := func(low int) []leaves.Block {
		return []leaves.Block{bar("Breads and their kin in the EU's register", count(len(b.Names), "name")), leaves.Grid{Cards: cards, Across: 2, Low: low}, says(nameLaw)}
	}
	right := func(low, most int) []leaves.Block {
		return []leaves.Block{bar("Names by country", fmt.Sprintf("%d registered, %d applied for", registered, len(b.Names)-registered)), chart(low, most),
			leaves.Note{Words: fmt.Sprintf("%d countries in all; the first %d are drawn. %s", len(lands), drawnMost, nameKey)}}
	}
	return leaves.Leaf{
		Title: "Protected names", Kind: compendium.Sourced, Credit: register + " " + eachOwn, Middle: back(World),
		Wide: []leaves.Column{{Share: 1.3, Blocks: left(300)}, {Share: 1, Blocks: right(60, 100)}}, Tall: flat(left(330), right(48, 70)),
		Foot: []leaves.Button{way("All the names", World, namesView, ""), way("By year", World, yearsView, "")},
	}
}

// nameRow is a protected name as a row of a list.
func (b *Book) nameRow(n world.Name) leaves.Item {
	out := leaves.Item{Name: n.Name, Under: strings.Join(b.lands(n.Lands), ", "), End: fmt.Sprintf("%s, %d", n.Kind, n.Year)}
	if n.Own != "" {
		out.Under += "; " + n.Own
	}
	if n.Status != world.Registered {
		out.End = fmt.Sprintf("%s, asked for in %d", n.Kind, n.Year)
	}
	if n.Bread != "" {
		out.Act = b.pages.Act(told.Ref(bread + "/" + n.Bread))
	}
	return out
}

func (b *Book) nameList(title, right string, of world.Names, from int, foot leaves.Button) leaves.Leaf {
	list := compendium.List{Title: title, Credit: register, Wide: 16, Tall: 15, Middle: way("Protected", World, protectedView, ""), Foot: []leaves.Button{foot},
		Over: []leaves.Block{bar(right, count(len(of), "name")), leaves.Note{Words: nameKey + " A row with an arrow opens the bread."}}}
	for _, n := range of {
		list.Rows = append(list.Rows, b.nameRow(n))
	}
	return list.Leaf(from)
}

// names are all the protected names by name, namesByYear by the year they were registered or asked for.
func (b *Book) names(from int) leaves.Leaf {
	return b.nameList("All the names", "In the EU's register, by name", b.byName(), from, way("By year", World, yearsView, ""))
}

func (b *Book) byName() world.Names {
	return slices.SortedStableFunc(slices.Values(b.Names), func(a, c world.Name) int { return cmp.Compare(a.Name, c.Name) })
}

func (b *Book) namesByYear(from int) leaves.Leaf {
	of := slices.SortedStableFunc(slices.Values(b.byName()), func(a, c world.Name) int { return cmp.Compare(a.Year, c.Year) })
	return b.nameList("Names by year", "In the EU's register, by year", of, from, way("By name", World, namesView, ""))
}

// nameEntries are the protected names as Find finds them: each opens the list where it stands.
func (b *Book) nameEntries() (out []leaves.Entry) {
	for i, n := range b.byName() {
		to := leaves.At(World, namesView, "")
		to.From = i
		e := leaves.Entry{Name: n.Name, Under: "a protected name", Link: to}
		if n.Own != "" {
			e.Also = []string{n.Own}
		}
		out = append(out, e)
	}
	return out
}
