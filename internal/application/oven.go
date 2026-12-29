package application

import (
	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
)

// The views of In the oven.
const (
	springView  = "spring"
	heatView    = "heat"
	coreView    = "core"
	crustView   = "crust"
	stalingView = "staling"
)

const agency = "Food Standards Agency, OGL v3.0"

func (b *Book) oven(at leaves.Link) (leaves.Leaf, bool) {
	pages := map[string]func() leaves.Leaf{"": b.degrees, springView: b.spring, heatView: b.heat, coreView: b.core, crustView: b.crust, stalingView: b.staling}
	if page, has := pages[at.View]; has {
		return page(), true
	}
	return leaves.Leaf{}, false
}

// degrees is what happens at which heat, on a thermometer (FR-054).
func (b *Book) degrees() leaves.Leaf {
	key := leaves.Key{Across: len(places)}
	for _, p := range places {
		key.Rows = append(key.Rows, leaves.Keyed{Fill: p.fill, Words: p.name})
	}
	ladder := []leaves.Block{leaves.Draw{What: b.ladder, Low: 900, Weight: 1}, key}
	shot := []leaves.Block{leaves.Shot{Picture: b.pages.Picture("masonry-oven"), Says: "A wood fire in a brick oven", Low: 300}}
	told := []leaves.Block{says(b.said("oven")...)}
	note := leaves.Note{Words: "Each figure stands with the source that gives it: they are not one baking."}
	return leaves.Leaf{
		Title: "Degree by degree", Kind: compendium.Sourced, Credit: army + ". PMC8479013, CC BY 4.0. " + agency + ". " + b.pages.Credit(b.one(words, "oven").Words, "masonry-oven"),
		Wide: []leaves.Column{{Share: 1.9, Blocks: ladder}, {Share: 1, Blocks: append(append(shot[:1:1], told...), note)}}, Tall: append(ladder[:2:2], pair(.75, shot, told), note),
		Foot: []leaves.Button{way("Minute by minute", Oven, springView, ""), way("Three ways of heat", Oven, heatView, ""), way("Is it done?", Oven, coreView, ""), way("Crust", Oven, crustView, ""), way("Staling", Oven, stalingView, "")},
	}
}

// spring is one loaf at six moments with the heat at one point of it (FR-055).
func (b *Book) spring() leaves.Leaf {
	loaves := func(low, most int) leaves.Draw {
		return leaves.Draw{What: b.sixLoaves, Low: low, Most: most, Weight: 1.2}
	}
	chart := leaves.Draw{What: b.heatOfDough(), Low: 420, Weight: 1}
	told := []leaves.Block{says("The loaf springs in the first minutes, then it stands. Six moments of one small loaf in a glass mould, drawn to the heights measured."),
		leaves.Note{Words: "The red marks are the loaves from 4 minutes on. Where in the loaf the point lies is not given in what we hold. The colours and the bubbles are ours; the heights and the heat are read off the figure."}}
	return leaves.Leaf{
		Title: "Minute by minute", Kind: compendium.Measured, Credit: b.studied("PMC12071401", "Figure 4, read off the figure") + " One loaf, one oven, no forecast for another.", Middle: back(Oven),
		Wide: []leaves.Column{{Share: 1, Blocks: []leaves.Block{loaves(420, 560), pair(1.5, []leaves.Block{chart}, told)}}}, Tall: append([]leaves.Block{loaves(760, 960), chart}, told...),
		Foot: []leaves.Button{way("Is it done?", Oven, coreView, ""), way("Crust", Oven, crustView, ""), b.theStudy("PMC12071401")},
	}
}

// The three ways of heat, each with its hue.
var heatHues = []leaves.Keyed{
	{Fill: leaves.Fill{Hue: leaves.Red}, Words: "conduction, from the floor"}, {Fill: leaves.Fill{Hue: leaves.Orange, Pattern: "dashes"}, Words: "radiation, from the vault"}, {Fill: leaves.Fill{Hue: leaves.Blue, Pattern: "waves"}, Words: "convection, by moving air"},
}

// heat is the three ways that it reaches a loaf (FR-056).
func (b *Book) heat() leaves.Leaf {
	page := func(across int) []leaves.Block {
		return []leaves.Block{leaves.Draw{What: heatWays, Low: 700, Most: 1100, Weight: 1}, leaves.Key{Across: across, Rows: heatHues}, says(b.said(heatView)...)}
	}
	return leaves.Leaf{
		Title: "Three ways of heat", Kind: compendium.Schematic, Credit: "Words: " + wiki + "." + notScaled, Middle: back(Oven),
		Wide: []leaves.Column{{Share: 1, Blocks: page(3)}}, Tall: append(page(2), b.pages.See("", "bread/sangak", "oven/tandoor", "oven/masonry-oven", "oven/griddle")...),
		Foot: []leaves.Button{way("Ovens", Mill, ovensView, ""), way("In the words of physics", Dough, topicView, "three-heats"), way("Crust", Oven, crustView, "")},
	}
}

// core is how long it took until the middle of a loaf was so hot (FR-057).
func (b *Book) core() leaves.Leaf {
	key := make([]keyed, len(middles))
	for i, m := range middles {
		key[i] = m.keyed
	}
	left := []leaves.Block{leaves.Draw{What: b.untilDone(), Low: 640, Weight: 1}, marked(3, key...)}
	right := []leaves.Block{
		says("Toast loaves of 150 by 45 by 45 mm in one oven. A larger loaf takes longer, so these minutes are no timetable."), says(b.said(coreView)...),
		leaves.Facts{Rows: [][2]string{{"Hottest a middle gets, by the army's manual", "212 °F, 100 °C"}}},
		leaves.Note{Words: "At 98 °C the 240 °C oven is printed slower than the 220 °C one. It stands here as printed; the paper gives no reason that we found."},
	}
	return beside(leaves.Leaf{
		Title: "Is it done?", Kind: compendium.Measured, Credit: b.studied("PMC8479013", "as printed") + " " + army + ".", Middle: back(Oven),
		Foot: []leaves.Button{way("Minute by minute", Oven, springView, ""), way("Weight lost", Laboratory, lossView, ""), causeWay("Faults of baking", byBaking), b.theStudy("PMC8479013")},
	}, 1.5, left, append(right, b.pages.See("", "step/bake", "step/cool")...))
}

// crust is what cutting and browning do, with one smell of it (FR-058).
func (b *Book) crust() leaves.Leaf {
	cut, blade := leaves.Shot{Picture: b.pages.Picture(b.shot(crustView, 0)), Says: "Cut with a blade before baking", Low: 460, Weight: 1}, leaves.Shot{Picture: b.pages.Picture(b.shot(crustView, 1)), Says: "The blade, called a lame", Low: 230}
	slash := says(b.said(crustView, 0)...)
	brown := []leaves.Block{bar("Browning", ""), says(b.said(crustView, 1)...)}
	m := b.Molecules[0]
	smell := []leaves.Block{bar("One smell of fresh crust", ""), leaves.Draw{What: b.molecule(), Low: 250, Weight: .5}, marked(3, keyed{leaves.Round, leaves.Blue, "nitrogen", false}, keyed{leaves.Round, leaves.Red, "oxygen", false}, keyed{leaves.Round, leaves.Black, "carbon", false}),
		leaves.Note{Words: m.Name + ". Hydrogen on the carbon is left out."}}
	w := b.Almanac.Warnings.One("acrylamide")
	acrylamide := []leaves.Block{leaves.Warn{Title: w.Title, Words: w.Words[0], Whose: agency + "."}}
	return leaves.Leaf{
		Title: "Crust", Kind: compendium.Sourced, Credit: b.pages.Credit(b.one(words, crustView).Words, b.one(words, crustView).Photographs...) + " Molecule: PubChem, public domain.", Middle: back(Oven),
		Wide: []leaves.Column{{Share: 1.15, Blocks: append([]leaves.Block{cut, slash}, blade)}, {Share: 1, Blocks: flat(brown, smell, acrylamide)}},
		Tall: flat([]leaves.Block{cut, slash}, brown, []leaves.Block{pair(1, smell, acrylamide)}),
		Foot: []leaves.Button{way("Degree by degree", Oven, "", ""), causeWay("Faults of steam", bySteam), way("Cutting", Workshop, stepView, "score"), way("More on browning", Dough, topicView, "browning")},
	}
}

// staling is why bread goes stale and how fast one bread grew firm (FR-059).
func (b *Book) staling() leaves.Leaf {
	left := []leaves.Block{bar("How fast one bread grew firm", "four ways of keeping it"), leaves.Draw{What: b.firming, Low: 600, Weight: 1},
		leaves.Note{Words: "Newtons a day by which a pan wheat bread grew firmer. The black line is the spread; where two lines cover one another the difference is not sure."}}
	told, mould := says(b.said(stalingView)...), b.pages.Warned("mould")
	shot := []leaves.Block{leaves.Shot{Picture: b.pages.Picture(b.shot(stalingView, 0)), Says: "Mould on bread", Low: 210}}
	return leaves.Leaf{
		Title: "Why bread goes stale", Kind: compendium.Measured, Credit: b.studied("PMC7824337", "Table 3") + " " + b.pages.Credit(b.one(words, stalingView).Words, b.shot(stalingView, 0)), Middle: back(Oven),
		Wide: []leaves.Column{{Share: 1.35, Blocks: left}, {Share: 1, Blocks: append([]leaves.Block{told}, append(mould, shot...)...)}},
		Tall: append(append(left[:3:3], told), pair(.7, shot, mould)),
		Foot: []leaves.Button{way("Sourdough", Dough, sourdoughView, ""), way("Starch", Dough, topicView, "starch"), causeWay("Faults of keeping", byStore), b.theStudy("PMC7824337")},
	}
}
