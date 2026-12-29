package application

import (
	"math"
	"slices"

	"remarkablepro-common/application/leaves"

	"inkbread/internal/domain/dough"
)

// weighing is a part of a dough with its share of the flour.
type weighing struct {
	name           string
	grams, percent float64
	fill           leaves.Fill
}

func mixed(d leaves.Reckoner) dough.Mix {
	return dough.Mix{Flour: d.In(flourDial), Water: d.In(wetDial), Salt: d.In(saltDial), Yeast: d.In(yeastDial)}
}

// percent is every part as a share of the flour (FR-074).
func (b *Book) percent(d leaves.Reckoner) leaves.Leaf {
	of := mixed(d)
	parts := []weighing{{"flour", of.Flour, 0, flourFill}, {"water", of.Water, 0, waterFill}, {"salt", of.Salt, 0, saltFill}, {"yeast", of.Yeast, 0, yeastFill}}
	set := func(dial, label string) leaves.Setting { return d.Setting(dial, label, leaves.With("g")) }
	w := worked{
		title: "Baker's percentages", credit: b.pages.Credit(b.one(words, percentView).Words), low: 440,
		set:  [][]leaves.Setting{{set(flourDial, "Flour"), set(wetDial, "Water")}, {set(saltDial, "Salt"), set(yeastDial, "Yeast")}},
		says: []leaves.Block{says(b.said(percentView, 0)...)}, no: []string{"Flour of 0 g: every figure is a share of the flour.", "Cups and spoons: a cup of flour has no one weight."},
		foot: []leaves.Button{way("More or fewer loaves", Laboratory, scalerView, ""), way("Preferment", Laboratory, prefermentView, ""), way("Of our recipes", Workshop, recipesView, "")},
	}
	all, err := dough.Share(of.All(), of.Flour)
	if err != nil {
		w.draw = weights(parts)
		w.bigs = append(failed("Percentages", "There is no flour for the parts to be a share of."), big("All that is weighed", gramsSaid(of.All())))
		w.foot = append([]leaves.Button{{Label: "500 g of flour", Act: leaves.Reset(flourDial)}}, w.foot...)
		return w.leaf()
	}
	for i := range parts {
		parts[i].percent, _ = dough.Share(parts[i].grams, of.Flour)
	}
	w.draw, w.bigs = percents(parts, 230, largest(parts)), []leaves.Block{big("Whole dough", gramsSaid(of.All())), big("All parts together", percentSaid(all))}
	return w.leaf()
}

// scaler has every weight of the dough go by one number (FR-075).
func (b *Book) scaler(d leaves.Reckoner) leaves.Leaf {
	times, _ := dough.Times(d.In(nowDial), d.In(wantedDial))
	return b.scaled(d, times, worked{
		title: "More or fewer loaves", set: [][]leaves.Setting{{d.Setting(nowDial, "Loaves now", leaves.With("")), d.Setting(wantedDial, "Loaves wanted", leaves.With(""))}},
		foot: []leaves.Button{way("From the tin", Laboratory, tinView, ""), way("Set the dough", Laboratory, percentView, ""), again(nowDial, wantedDial)},
	})
}

// tinSides are the sides of the tin a dough is for now and of the one it is wanted for.
var tinSides = []struct{ dial, label string }{
	{"lab.tin now long", "Tin now, length"}, {"lab.tin now wide", "Tin now, width"}, {"lab.tin now high", "Tin now, height"},
	{"lab.tin new long", "New tin, length"}, {"lab.tin new wide", "New tin, width"}, {"lab.tin new high", "New tin, height"},
}

// fromTin is the same from the sizes of two tins (FR-075).
func (b *Book) fromTin(d leaves.Reckoner) leaves.Leaf {
	var sides []float64
	var reset []string
	w := worked{title: "From the tin"}
	for i, s := range tinSides {
		sides, reset = append(sides, d.In(s.dial)), append(reset, s.dial)
		if i%2 == 0 {
			w.set = append(w.set, nil)
		}
	}
	for i := range tinSides[:3] { // one tin beside the other
		w.set[i] = []leaves.Setting{d.Setting(tinSides[i].dial, tinSides[i].label, leaves.With("cm")), d.Setting(tinSides[i+3].dial, tinSides[i+3].label, leaves.With("cm"))}
	}
	now, wanted := dough.Tin{Long: sides[0], Wide: sides[1], High: sides[2]}, dough.Tin{Long: sides[3], Wide: sides[4], High: sides[5]}
	times, _ := dough.Times(now.Holds(), wanted.Holds())
	w.bigs = []leaves.Block{big("The tins hold", leaves.Num(now.Holds())+" and "+leaves.Num(wanted.Holds())+" cm³")}
	w.foot = []leaves.Button{way("By loaves", Laboratory, scalerView, ""), way("Set the dough", Laboratory, percentView, ""), again(reset...)}
	return b.scaled(d, times, w)
}

func (b *Book) scaled(d leaves.Reckoner, times float64, w worked) leaves.Leaf {
	of := mixed(d)
	w.draw, w.low = twice([]weighing{{"flour", of.Flour, 0, flourFill}, {"water", of.Water, 0, waterFill}, {"salt", of.Salt, 0, saltFill}, {"yeast", of.Yeast, 0, yeastFill}}, times), 500
	w.bigs = append(w.bigs, big("Every weight times", leaves.Num(times)))
	w.says = []leaves.Block{says("The percentages stay as they are; only the weights change. A larger loaf also bakes longer: this tool does not say how long.")}
	w.no = []string{"A tin's size from its name: give its length, width and height.", "A part in cups or in pinches: weigh it first."}
	return w.leaf()
}

// preferment is what is left to add once some of the dough is made ahead (FR-076).
func (b *Book) preferment(d leaves.Reckoner) leaves.Leaf {
	flour, water, ahead, wet := d.In(flourDial), d.In(wetDial), d.In(aheadDial), d.In(aheadWetDial)
	of, err := dough.Part(flour, water, ahead, wet)
	set := func(dial, label string) leaves.Setting { return d.Setting(dial, label, leaves.With("g")) }
	w := worked{
		title: "Preferment", low: 440, set: [][]leaves.Setting{{set(flourDial, "Flour in all"), set(wetDial, "Water in all")}, {set(aheadDial, "Preferment"), d.Setting(aheadWetDial, "Its water", percentSaid)}},
		says: []leaves.Block{leaves.Note{Words: "Orange with waves: already in the preferment."}}, no: []string{"More flour or water in the preferment than in the whole dough: less than nothing would be left to add."},
		foot: []leaves.Button{way("Feed a starter", Laboratory, starterView, ""), way("Water with a preferment", Laboratory, waterPreView, ""), way("What it is", Dough, topicView, "preferments")},
	}
	over := func(what string, held, whole float64, dial string) {
		w.draw = heldOver(what, held, whole)
		w.bigs = failed(capital(what)+" still to add", "The preferment holds "+gramsSaid(held)+" of "+what+". The whole dough is to hold "+gramsSaid(whole)+", so "+gramsSaid(held-whole)+" too much is already in it.")
		w.foot = slices.Concat(mend(d, "Less preferment", aheadDial, most(flour, water, wet)), mend(d, "More "+what+" in all", dial, int(math.Ceil(held))))
	}
	switch err {
	case nil:
		w.draw, w.bigs = parted(of), []leaves.Block{big("Flour that is preferment", percentSaid(of.Share))}
	case dough.ErrNoFlour:
		w.draw = weights([]weighing{{"preferment", ahead, 0, yeastFill}, {"water in all", water, 0, waterFill}})
		w.bigs = failed("Flour still to add", "There is no flour in the whole dough.")
		w.foot = []leaves.Button{{Label: "500 g of flour", Act: leaves.Reset(flourDial)}}
	case dough.ErrFlourOver:
		over("flour", of.Flour, flour, flourDial)
	case dough.ErrWaterOver:
		over("water", of.Water, water, wetDial)
	}
	return w.leaf()
}

// most is the heaviest preferment, in whole grams, that a dough has the flour and the water for.
func most(flour, water, wet float64) int {
	const all = 100
	return int(min(flour*(1+wet/all), water*(1+all/wet)))
}

// starter is what a feeding takes and what stands in the jar after it (FR-077).
func (b *Book) starter(d leaves.Reckoner) leaves.Leaf {
	kept, wet := d.In(keptDial), d.In(keptWetDial)
	of := dough.Feed(kept, wet, d.In(feedFlourDial), d.In(feedWaterDial))
	parts := func(v float64) string { return leaves.Exact(v) }
	w := worked{
		title: "Feed a starter", draw: jars(kept, of), low: 560, bigs: []leaves.Block{big("Starter after feeding", gramsSaid(of.All)), big("Its water after feeding", percentSaid(of.Hydration))},
		set:  [][]leaves.Setting{{d.Setting(keptDial, "Starter kept", leaves.With("g")), d.Setting(keptWetDial, "Its water", percentSaid)}, {d.Setting(feedFlourDial, "Parts of flour", parts), d.Setting(feedWaterDial, "Parts of water", parts)}},
		says: []leaves.Block{says("A water of 100% is as much water as flour by weight. A part is as much as the starter you kept.", "“Keep this feeding” writes it down under My bread, for the starter fed last.")}, no: []string{"How many hours until it is ripe: that goes with its warmth and with the starter itself."},
	}
	if all, wetter := int(math.Round(of.All)), int(math.Round(of.Hydration)); d.Rack[aheadDial].Has(all) && d.Rack[aheadWetDial].Has(wetter) {
		w.foot = append(w.foot, leaves.Button{Label: "As a preferment", Act: leaves.To(leaves.At(Laboratory, prefermentView, ""), leaves.Preset{Dial: aheadDial, To: all}, leaves.Preset{Dial: aheadWetDial, To: wetter})})
	}
	w.foot = append([]leaves.Button{b.keepsFeeding(kept, wet, of)}, w.foot...)
	w.foot = append(w.foot, way("Sourdough", Dough, sourdoughView, ""), again(keptDial, keptWetDial, feedFlourDial, feedWaterDial))
	return w.leaf()
}
