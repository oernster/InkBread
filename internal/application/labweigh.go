package application

import (
	"math"
	"slices"

	"remarkablepro-common/application/leaves"

	"inkbread/internal/domain/dough"
)

// loss is what a loaf lost and the dough for loaves of a wanted weight (FR-080).
func (b *Book) loss(d leaves.Reckoner) leaves.Leaf {
	raw, baked := d.In(rawDial), d.In(bakedDial)
	lost, err := dough.Lost(raw, baked)
	need := dough.Needed(d.In(manyDial), d.In(eachDial), d.In(lossDial))
	w := worked{
		title: "Weight and loss", low: 560, draw: shrunk(raw, baked), set: [][]leaves.Setting{{d.Setting(rawDial, "Dough", leaves.With("g")), d.Setting(bakedDial, "Loaf, cooled", leaves.With("g"))}},
		says: []leaves.Block{bar("The other way round", ""), leaves.Settings{Rows: [][]leaves.Setting{{d.Setting(manyDial, "Loaves", leaves.With("")), d.Setting(eachDial, "Each, baked", leaves.With("g"))}, {d.Setting(lossDial, "Loss", percentSaid)}}}, big("Dough to make", gramsSaid(need))},
		no:   []string{"A loaf heavier than its dough.", "A loss we were not told: bake one loaf and weigh it first."},
	}
	const label = "Lost in the oven and after"
	if err != nil {
		w.bigs = failed(label, "The loaf cannot weigh more than the dough it was.")
		w.foot = mend(d, "A loaf of "+gramsSaid(raw), bakedDial, d.At(rawDial))
	} else {
		w.bigs = []leaves.Block{big(label, percentSaid(lost))}
		if to := int(math.Round(lost)); d.Rack[lossDial].Has(to) && to != d.At(lossDial) {
			w.foot = append(w.foot, chosen("Reckon with "+figure(to)+"%", lossDial, to))
		}
	}
	w.foot = append(w.foot, way("Cut into pieces", Laboratory, cutView, ""), again(rawDial, bakedDial, manyDial, eachDial, lossDial))
	return w.leaf()
}

// cut is a dough in pieces of one weight, with what is over (FR-080).
func (b *Book) cut(d leaves.Reckoner) leaves.Leaf {
	pieces := d.At(piecesDial)
	each, over, _ := dough.Cut(d.In(cutDial), pieces)
	return worked{
		title: "Cut into pieces", low: 440, draw: pieced(pieces, each, over), bigs: []leaves.Block{big("Each piece", gramsSaid(each)), big("Left over", gramsSaid(over))},
		set:  [][]leaves.Setting{{d.Setting(cutDial, "Dough", leaves.With("g")), d.Setting(piecesDial, "Pieces", leaves.With(""))}},
		says: []leaves.Block{says("Each piece is cut to whole grams. What is over goes into the pieces by a pinch each or into the next dough.")}, no: []string{"What a piece weighs once it is baked: that takes the loss, which is a tool of its own."},
		foot: []leaves.Button{way("Weight and loss", Laboratory, lossView, ""), again(cutDial, piecesDial)},
	}.leaf()
}

// bases are what a protein can be a share of.
var bases = []string{"as sold", "dry flour"}

// blend is how much of each of two flours gives a wanted protein (FR-081).
func (b *Book) blend(d leaves.Reckoner) leaves.Leaf {
	first, second, aim, bag := d.In(firstDial), d.In(secondDial), d.In(aimDial), d.In(bagDial)
	basis := func(v float64) string { return bases[int(v)] }
	w := worked{
		title: "Mix two flours", low: 520, no: []string{"A protein that is not between the two: no mixture of them gives it.", "One figure as sold beside one of dry flour."},
		set: [][]leaves.Setting{
			{d.Setting(firstDial, "First flour's protein", percentSaid), d.Setting(firstBasisDial, "Its figure is of flour", basis)}, {d.Setting(secondDial, "Second flour's", percentSaid), d.Setting(secondBasisDial, "Its figure is of flour", basis)},
			{d.Setting(aimDial, "Protein wanted", percentSaid), d.Setting(bagDial, "Mixture", leaves.With("g"))},
		},
		says: []leaves.Block{says("Both figures must be printed on the same basis: as sold or as dry flour. A mixture may behave otherwise than its protein says.")},
	}
	const label = "Of each flour"
	share, err := dough.Blend(first, second, aim)
	proteins := protein(first, second, aim)
	switch {
	case d.At(firstBasisDial) != d.At(secondBasisDial):
		w.draw, w.bigs = proteins, failed(label, "One figure is of flour as sold and one of dry flour, which has no water in it. They cannot be mixed.")
		for i, name := range bases {
			w.foot = append(w.foot, leaves.Button{Label: "Both " + name, Act: leaves.Put(leaves.Preset{Dial: firstBasisDial, To: i}, leaves.Preset{Dial: secondBasisDial, To: i})})
		}
	case err != nil && first == second:
		w.draw, w.bigs = proteins, failed(label, "Both flours hold the same protein, so every mixture of them does too.")
	case err != nil:
		w.draw, w.bigs = proteins, failed(label, "The protein you want is not between "+percentSaid(min(first, second))+" and "+percentSaid(max(first, second))+".")
		w.foot = slices.Concat(mend(d, "Want "+percentSaid(first), aimDial, d.At(firstDial)), mend(d, "Want "+percentSaid(second), aimDial, d.At(secondDial)))
	default:
		w.draw = blended(share, proteins)
		w.bigs = []leaves.Block{big("In "+gramsSaid(bag)+" of the mixture", gramsSaid(math.Round(bag*share))+" and "+gramsSaid(bag-math.Round(bag*share)))}
	}
	w.foot = append(w.foot, way("Strong and weak flour", Dough, strengthView, ""), again(firstDial, secondDial, aimDial, firstBasisDial, secondBasisDial, bagDial))
	return w.leaf()
}

// units are grams in ounces and degrees Celsius in Fahrenheit, both ways (FR-082).
func (b *Book) units(d leaves.Reckoner) leaves.Leaf {
	g, oz, c, f := d.In(gramsDial), d.In(ouncesDial), d.In(celsiusDial), d.In(fahrenheitDial)
	ounces := leaves.With("oz")
	fahrenheit := leaves.With("°F")
	return worked{
		title: "Units of the kitchen", credit: "One ounce is 28.349523125 g by definition.", low: 490, draw: scales(g, c),
		bigs: []leaves.Block{leaves.Note{Words: "The red line is the value you set. Yellow above, cyan below."}, big(gramsSaid(g), leaves.Num(dough.Ounces(g))+" oz"), big(ounces(oz), gramsSaid(dough.Grams(oz))), big(warmSaid(c), leaves.Num(dough.Fahrenheit(c))+" °F"), big(fahrenheit(f), warmSaid(dough.Celsius(f)))},
		set:  [][]leaves.Setting{{d.Setting(gramsDial, "Grams", leaves.With("g")), d.Setting(ouncesDial, "Ounces", ounces)}, {d.Setting(celsiusDial, "Celsius", leaves.With("°C")), d.Setting(fahrenheitDial, "Fahrenheit", fahrenheit)}},
		no:   []string{"Cups and spoons into grams: a cup of flour weighs more or less by how it is filled.", "A cake of yeast from an old book: its weight is not stated there."},
		says: []leaves.Block{says("Old books of the United States write qt. for quart, c. for cup and Tb. for tablespoon.")},
		foot: []leaves.Button{way("Old recipes", Workshop, aboutBookView, oldBook), again(gramsDial, ouncesDial, celsiusDial, fahrenheitDial)},
	}.leaf()
}

// oldBook is the one of the two old books that has the most recipes here.
const oldBook = "pg9935"
