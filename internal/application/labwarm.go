package application

import (
	"math"
	"slices"

	"remarkablepro-common/application/leaves"

	"inkbread/internal/domain/dough"
)

const (
	hotter = "Water above 35 °C for the part that wets the yeast: too warm for it."
	colder = "Water at or below freezing: use ice, which has a rule of its own."
)

// warmest is how warm water may be, in whole degrees; coldest how cool, for ice has a tool of its own.
const (
	warmest = 35
	coldest = 1
)

const waterRule = "Rule: " + army + "."

// water is how warm the water has to be for the dough that is wanted (FR-078).
func (b *Book) water(d leaves.Reckoner) leaves.Leaf {
	return b.watered(d, worked{
		title: "Water's temperature", credit: waterRule, set: [][]leaves.Setting{{warmth(d, doughDial, "Dough wanted"), warmth(d, flourWarmDial, "Flour")}, {warmth(d, roomDial, "Room"), warmth(d, mixingDial, "Warmed by mixing")}},
		says: []leaves.Block{says("Three times the dough you want, less flour, room and mixing. The rule is the army manual's; what mixing adds has to be measured in your own kitchen.")},
		foot: []leaves.Button{way("With a preferment", Laboratory, waterPreView, "")},
	}, []warm{{"flour", flourWarmDial}, {"room", roomDial}, {"mixing", mixingDial}})
}

// waterAhead is the same with a preferment in the dough, by a rule of our own (FR-079).
func (b *Book) waterAhead(d leaves.Reckoner) leaves.Leaf {
	return b.watered(d, worked{
		title: "Water with a preferment", credit: "Our own rule, after " + army + ".",
		set:  [][]leaves.Setting{{warmth(d, doughDial, "Dough wanted"), warmth(d, aheadWarmDial, "Preferment")}, {warmth(d, flourWarmDial, "Flour"), warmth(d, roomDial, "Room")}, {warmth(d, mixingDial, "Warmed by mixing")}},
		says: []leaves.Block{strongly("This rule is our own."), says("We stretched the army manual's rule by one more part: four times the dough you want, less flour, room, preferment and mixing. It gives a cold or a small preferment too much weight, so feel the dough as well.")},
		foot: []leaves.Button{way("Without a preferment", Laboratory, waterView, "")},
	}, []warm{{"flour", flourWarmDial}, {"room", roomDial}, {"preferment", aheadWarmDial}, {"mixing", mixingDial}})
}

type warm struct{ name, dial string }

func warmth(d leaves.Reckoner, dial, label string) leaves.Setting {
	return d.Setting(dial, label, leaves.With("°C"))
}

func (b *Book) watered(d leaves.Reckoner, w worked, of []warm) leaves.Leaf {
	var rows []degree
	var others []float64
	sum := 0.0
	reset := []string{doughDial}
	for _, o := range of {
		v := d.In(o.dial)
		rows, others, reset, sum = append(rows, degree{o.name, v}), append(others, v), append(reset, o.dial), sum+v
	}
	t, err := dough.Water(d.In(doughDial), others...)
	w.low, w.no = 540, []string{hotter, colder}
	const label = "Water, for the dough you want"
	each := float64(len(of))
	measure := way("Measure the mixing", Laboratory, mixingView, "")
	ice := way("Ice", Laboratory, iceView, "")
	switch err {
	case nil:
		rows, w.bigs = append(rows, degree{"water", t}), []leaves.Block{big(label, warmSaid(t))}
		w.foot = append(w.foot, measure, ice)
		if to := int(math.Round(t)); d.Rack[neededDial].Has(to) && to < d.At(tapDial) {
			w.foot[len(w.foot)-1].Act = leaves.To(leaves.At(Laboratory, iceView, ""), leaves.Preset{Dial: neededDial, To: to})
		}
	case dough.ErrTooWarm:
		w.bigs = failed(label, "The water would have to be warmer than 35 °C, too warm for the part that wets the yeast.")
		w.foot = slices.Concat(mend(d, "A cooler dough", doughDial, int((warmest+sum)/each)), []leaves.Button{measure})
	case dough.ErrFrozen:
		w.bigs = failed(label, "The water would have to be at freezing or below it. Ice cools a dough further than water can.")
		w.foot = slices.Concat(mend(d, "A warmer dough", doughDial, int(math.Ceil((coldest+sum)/each))), []leaves.Button{ice, measure})
	}
	w.draw, w.foot = glasses(rows), append(w.foot, again(reset...))
	return w.leaf()
}

// mixing is what mixing added to a dough that was measured (FR-084).
func (b *Book) mixing(d leaves.Reckoner) leaves.Leaf {
	came, flour, room, went := d.In(cameDial), d.In(flourWarmDial), d.In(roomDial), d.In(wentDial)
	added, err := dough.Mixing(came, flour, room, went)
	rows := []degree{{"flour", flour}, {"room", room}, {"water", went}, {"the dough", came}}
	w := worked{
		title: "What mixing adds", credit: waterRule, low: 560, set: [][]leaves.Setting{{warmth(d, cameDial, "Dough came to"), warmth(d, wentDial, "Water that went in")}, {warmth(d, flourWarmDial, "Flour"), warmth(d, roomDial, "Room")}},
		says: []leaves.Block{says("Mix a dough as you always do, then measure it at once. Three times what it came to, less flour, room and water, is what your mixing added.")},
		no:   []string{"What a mixer adds from its make or its speed: measure your own dough."},
	}
	const label = "Warmed by mixing"
	if err != nil {
		w.bigs = failed(label, "By these readings mixing would have cooled the dough. Measure the four again.")
	} else {
		w.bigs = []leaves.Block{big(label, warmSaid(added))}
		if to := int(added); d.Rack[mixingDial].Has(to) {
			w.foot = append(w.foot, leaves.Button{Label: "Use it for the water", Act: leaves.To(leaves.At(Laboratory, waterView, ""), leaves.Preset{Dial: mixingDial, To: to})})
		}
	}
	w.draw = glasses(rows)
	w.foot = append(w.foot, way("Water's temperature", Laboratory, waterView, ""), again(cameDial, wentDial, flourWarmDial, roomDial))
	return w.leaf()
}

// ice is how much of the water has to be ice (FR-084).
func (b *Book) ice(d leaves.Reckoner) leaves.Leaf {
	all, tap, needed := d.In(wetDial), d.In(tapDial), d.In(neededDial)
	of, err := dough.Ice(all, tap, needed)
	w := worked{
		title: "Ice", credit: waterRule, low: 440, set: [][]leaves.Setting{{d.Setting(wetDial, "Water in all", leaves.With("g")), warmth(d, tapDial, "From the tap")}, {warmth(d, neededDial, "Water wanted at")}},
		says: []leaves.Block{says("Ice takes heat to melt: as much as would warm the same water by 80 °C. The rest is the tap's water, which gives that heat. Weigh the ice as part of the water.")},
		no:   []string{"Water wanted at freezing or below it: the ice would no longer melt.", "Ice colder than freezing: we count it at 0 °C, so a deep freezer's ice cools a little more."},
	}
	const label = "Ice to weigh"
	switch err {
	case nil:
		w.draw = weights([]weighing{{"water in all", all, 0, waterFill}, {"from the tap", all - of, 0, waterFill}, {"ice", of, 0, restFill}})
		w.bigs = []leaves.Block{big(label, gramsSaid(of)), big("From the tap", gramsSaid(all-of))}
	case dough.ErrFrozen:
		w.bigs = failed(label, "Water at freezing or below it cannot be mixed in.")
		w.foot = mend(d, "Water at 1 °C", neededDial, coldest)
	case dough.ErrNoCooling:
		w.bigs = failed(label, "The tap's water is no warmer than the water you want, so ice would only make it too cold.")
		w.foot = mend(d, "Cooler water", neededDial, d.At(tapDial)-1)
	}
	if err != nil {
		w.draw = glasses([]degree{{"from the tap", tap}, {"wanted", needed}})
	}
	w.foot = append(w.foot, way("Water's temperature", Laboratory, waterView, ""), again(tapDial, neededDial))
	return w.leaf()
}
