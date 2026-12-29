package application

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"

	"inkbread/internal/domain/breads"
)

// fermented is what the data calls a bread raised so.
const fermented = "sourdough or another ferment"

// box is one that is tapped: what it is called and what the sources call it.
type box struct{ name, of string }

// boxes are what the breads are chosen by: each a dial that stands at 0 for none and else at the number of a box
// (FR-024).
var boxes = []struct {
	field      breads.Field
	dial, name string
	across     [2]int // in the landscape layout, then in the portrait one
	of         []box
}{
	{breads.Raised, "choose.raised", "Raised by", [2]int{2, 4}, []box{{"yeast", "yeast"}, {"sourdough", fermented}, {"unleavened", "unleavened"}, {"soda or powder", "baking soda or baking powder"}}},
	{breads.Grain, "choose.grain", "Grain", [2]int{4, 5}, []box{{"wheat", "wheat"}, {"maize", "maize"}, {"rye", "rye"}, {"barley", "barley"}, {"rice", "rice"}, {"durum", "durum wheat"}, {"cassava", "cassava"}, {"pulse", "pulse flour"}, {"oat", "oat"}, {"sorghum", "sorghum"}}},
	{breads.Cooked, "choose.cooked", "Cooked", [2]int{3, 4}, []box{{"oven", "baked"}, {"griddle", "griddle or pan"}, {"fried", "fried in fat"}, {"steam", "steam"}, {"embers", "embers, ashes or open fire"}, {"clay oven", "clay oven of the tandoor kind"}, {"boiled", "boiled"}}},
	{breads.Kind, "choose.kind", "Kind", [2]int{3, 4}, []box{{"flatbread", "flatbread"}, {"loaf", "loaf"}, {"roll or bun", "roll or bun"}, {"festive", "enriched or festive bread"}, {"filled", "filled or topped"}, {"fried", "fried"}, {"pancake", "batter bread or pancake"}, {"ring", "ring or knot"}, {"quick", "quick bread"}, {"crisp", "crisp or twice baked"}, {"steamed", "steamed"}, {"next to bread", "next to bread"}}},
}

// picked is what is chosen, with the names of its boxes and the dials they stand on.
func picked(d leaves.Reckoner) (picks []breads.Pick, names, dials []string) {
	for _, f := range boxes {
		if n := d.At(f.dial); n > 0 {
			picks = append(picks, breads.Pick{Field: f.field, Of: f.of[n-1].of})
			names, dials = append(names, f.of[n-1].name), append(dials, f.dial)
		}
	}
	return picks, names, dials
}

// boxed are the boxes of a field, each with how many of all the breads have it; a chosen one is taken away by a tap.
func (b *Book) boxed(n, layout int, d leaves.Reckoner) leaves.Choices {
	f := boxes[n]
	known := "known of all"
	if u := b.Breads.Unknown(f.field); u > 0 {
		known = fmt.Sprintf("not known of %d", u)
	}
	out := leaves.Choices{Title: f.name + " (" + known + ")", Across: f.across[layout], Low: 86, Most: 100}
	for i, x := range f.of {
		on, to, label := d.At(f.dial) == i+1, i+1, fmt.Sprintf("%s %d", x.name, len(b.Breads.Chosen(breads.Pick{Field: f.field, Of: x.of})))
		if on { // its mark takes the room of the number
			to, label = 0, x.name
		}
		of := chosen(label, f.dial, to)
		of.On = on
		out.Of = append(out.Of, of)
	}
	return out
}

// choose is the page of boxes with the first of the breads that have all that is chosen (FR-024, FR-025).
func (b *Book) choose(d leaves.Reckoner) leaves.Leaf {
	const most, long = 3, 16 // cards; letters of a name for which two cards take the room of three
	picks, names, dials := picked(d)
	left := b.Breads.Chosen(picks...)
	of := func(layout int) []leaves.Block {
		out := make([]leaves.Block, 0, len(boxes))
		for i := range boxes {
			out = append(out, b.boxed(i, layout, d))
		}
		return out
	}
	numbers := says(fmt.Sprintf("Each number is of all %d breads; one box to a group.", len(b.Breads)))
	miss := leaves.Note{Words: "Not offered, since seldom told: crumb, crust and keeping."}
	out := leaves.Leaf{Title: "Choose breads", Kind: compendium.Sourced, Credit: "Counted from " + wiki + ": a bread may have two of a group. " + eachOwn, Middle: back(Breads)}
	var found []leaves.Block
	switch {
	case len(picks) == 0:
		found = []leaves.Block{bar("Nothing is chosen yet", count(len(left), "bread")), says("Tap a box to keep the breads that have it. A second tap takes it away.")}
	case len(left) == 0:
		pick, more := b.Breads.Without(picks)
		found = []leaves.Block{bar(joinedBoxes(names), "no bread"), strongly("No bread has all of these.")}
		for i, p := range picks {
			if p == pick && more > 0 {
				found = append(found, says(fmt.Sprintf("Without %q there is %s. No other box leaves more.", names[i], count(more, "bread"))),
					leaves.See{Ways: []leaves.Button{chosen("Take away "+names[i], dials[i], 0)}})
			}
		}
	default:
		shown := most
		if slices.ContainsFunc(left[:min(shown, len(left))], func(x *breads.Bread) bool { return utf8.RuneCountInString(b.one(bread, x.ID).Name) > long }) {
			shown--
		}
		found = []leaves.Block{bar(joinedBoxes(names), count(len(left), "bread")), leaves.Grid{Cards: b.breadCards(left[:min(shown, len(left))], breads.ByName), Across: shown, Low: 280, Most: 520}}
	}
	if len(picks) > 0 {
		out.Foot = append(out.Foot, leaves.Button{Label: "Clear", Act: leaves.Reset(dials...)})
	}
	if len(left) > 0 && len(picks) > 0 {
		label := fmt.Sprintf("Show all %d", len(left))
		if len(left) == 1 {
			label = "Show it"
		}
		out.Foot = append(out.Foot, way(label, Breads, chosenView, ""))
	}
	wide, tall := of(0), of(1)
	out.Wide = []leaves.Column{{Share: 1, Blocks: append(wide[:3:3], numbers, miss)}, {Share: 1, Blocks: append(wide[3:4:4], found...)}}
	out.Tall = flat(tall, found, []leaves.Block{numbers, miss})
	return out
}

func joinedBoxes(names []string) string { return capital(strings.Join(names, ", ")) }

// chosenOnes are all the breads that have what is chosen.
func (b *Book) chosenOnes(from int, d leaves.Reckoner) (leaves.Leaf, bool) {
	picks, names, _ := picked(d)
	left := b.Breads.Chosen(picks...)
	if len(left) == 0 {
		return leaves.Leaf{}, false
	}
	title := "All breads"
	if len(names) > 0 {
		title = joinedBoxes(names)
	}
	return b.listed(title, left, breads.ByName, from, way("Choose", Breads, chooseView, "")), true
}
