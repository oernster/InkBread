package application_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/leaves"

	"inkbread/internal/application"
	"inkbread/internal/domain/breads"
	"inkbread/testkit"
)

func shows(t *testing.T, s leaves.Subject, view string, want ...string) {
	t.Helper()
	holds(t, page(t, at(s, view)), want...)
}

// FR-037: every grain has its own page; the number of breads beside each is that of the data.
func TestTheGrains(t *testing.T) {
	t.Parallel()
	all := listed(every(t, at(application.Grain, "grains"), nil), "grain")
	if len(all) != len(ids("grain")) {
		t.Errorf("the list has %d of %d grains", len(all), len(ids("grain")))
	}
	naming := func(id string) int {
		return len(testkit.Held().Breads.Where(func(b *breads.Bread) bool { return slices.Contains(b.Grains, id) }))
	}
	wheats := testkit.Held().Breads.Where(func(b *breads.Bread) bool {
		return slices.ContainsFunc(b.Grains, func(g string) bool {
			return slices.Contains([]string{"common-wheat", "durum-wheat", "spelt", "emmer", "einkorn"}, g)
		})
	})
	shows(t, application.Grain, "grains", fmt.Sprintf("wheats; in %d breads", len(wheats)), "in none of our breads")
	shows(t, application.Grain, "", fmt.Sprintf("Rye | in %d breads", naming("rye")), fmt.Sprintf("Maize | in %d breads", naming("maize")), "Spelt | in 1 bread |", "Not every bread is of wheat")
}

// FR-038: a grain is said to hold gluten only where the authority names it; nothing is said of the others.
func TestAGrain(t *testing.T) {
	t.Parallel()
	holds(t, see(t, "grain/rye"), "Holds gluten | yes", "the Food Standards Agency names", "World harvest, 2024 | 11.6 million t", "Wheat, for comparison")
	for _, id := range []string{"teff", "maize", "rice", "sorghum"} {
		lacks(t, see(t, "grain/"+id), "Holds gluten", "luten-free")
	}
	holds(t, see(t, "grain/common-wheat"), "A bread whose source says wheat and no more is counted here.")
	lacks(t, see(t, "grain/teff"), "World harvest")
	lacks(t, see(t, "grain/wheat"), "for comparison")
}

// FR-039, FR-040, FR-044: the schematics name each part and say that they are not to scale.
func TestCutOpen(t *testing.T) {
	t.Parallel()
	shows(t, application.Grain, "kernel", "Schematic", "not to scale", "1 | bran", "2 | germ", "3 | brush", "4 | aleurone", "5 | endosperm")
	shows(t, application.Mill, "grind", "Schematic", "not to scale", "1 | hopper", "2 | runner", "3 | bedstone", "4 | spindle", "5 | grain cut", "6 | meal runs", "first pair", "second pair", "last pair")
	shows(t, application.Grain, "wheats", "Measured", "Table 2", "one trial")
	for _, w := range testkit.Held().Sets.Wheats {
		shows(t, application.Grain, "wheats", w.Name, leaves.Num(w.Protein), leaves.Num(w.Starch), leaves.Num(w.Fibre))
	}
}

// FR-041: the flours of the data and no table that turns the types of one country into those of another.
func TestTheFlours(t *testing.T) {
	t.Parallel()
	pages := every(t, at(application.Grain, "flours"), nil)
	if all := listed(pages, "flour"); len(all) != len(ids("flour")) {
		t.Errorf("the list has %d of %d flours", len(all), len(ids("flour")))
	}
	holds(t, pages[0], "29 flours and meals", "are not turned into one another")
}

// FR-042: FAO's own figures, with what it has no line for and which of them are not a country's own.
func TestTheHarvest(t *testing.T) {
	t.Parallel()
	shows(t, application.Grain, "harvest", "FAOSTAT, CC BY 4.0", "teff, spelt, emmer or einkorn", "Wheat | 798.5", "Largest 9 of 12", "2024")
	crops := testkit.Held().Crops
	for i, c := range crops {
		by := page(t, at(application.Grain, "harvested"), to("grain.crop", i))
		_, largest := c.Last()
		if len(c.Lands) == 0 || c.Lands[0].Value > largest {
			t.Errorf("%s: %d countries, the largest above the world's %f", c.Name, len(c.Lands), largest)
		}
		holds(t, by, c.Lands[0].Name, leaves.Digits(c.Lands[0].Value, 9))
		official := 0
		for _, r := range c.Lands {
			if r.Official() {
				official++
			}
		}
		holds(t, by, fmt.Sprintf("%d of the %d are official figures", official, len(c.Lands)))
	}
	if all := page(t, at(application.Grain, "crops")); len(all.Acts) < len(crops) {
		t.Errorf("%d ways to %d crops", len(all.Acts), len(crops))
	}
}

// FR-043, FR-045: the road has eight stops in the order of the data; a mill names what turns it and its place.
func TestTheMills(t *testing.T) {
	t.Parallel()
	road := page(t, at(application.Mill, ""))
	const stops = 8
	held, said := testkit.Held().Sets.Mills, road.Says()
	if len(held) != stops {
		t.Errorf("%d stops", len(held))
	}
	for i, m := range held {
		if !strings.Contains(said, m.Age+" | "+m.Name) || i > 0 && strings.Index(said, held[i-1].Name) > strings.Index(said, m.Name) {
			t.Errorf("%s stands nowhere or before %s", m.Name, held[max(i-1, 0)].Name)
		}
	}
	holds(t, road, "never of the mill in the picture")
	pane := see(t, "mill/panemone-windmill")
	holds(t, pane, "turned by wind")
	if !reaches(pane, leaves.At(application.World, "where", "mill/panemone-windmill")) {
		t.Error("the windmill does not lead to its place")
	}
	if all := listed(every(t, at(application.Mill, "mills"), nil), "mill"); len(all) != len(ids("mill")) {
		t.Errorf("the list has %d of %d mills", len(all), len(ids("mill")))
	}
}

// FR-046: every oven with the breads it bakes; the tandoor's photograph says what it shows.
func TestTheOvens(t *testing.T) {
	t.Parallel()
	if all := listed(every(t, at(application.Mill, "all ovens"), nil), "oven"); len(all) != len(ids("oven")) {
		t.Errorf("the list has %d of %d ovens", len(all), len(ids("oven")))
	}
	shows(t, application.Mill, "tandoor", "Schematic", "not to scale", "Tandoors made for gardens")
	h := testkit.Held()
	shows(t, application.Mill, "by oven", fmt.Sprintf("Of %d breads no source", len(h.Breads.Where(func(b *breads.Bread) bool { return len(b.Cooked) == 0 }))), "counts under each")
	if !reaches(see(t, "oven/tandoor"), leaves.At(application.Breads, "group", "cooked:clay oven of the tandoor kind")) {
		t.Error("the tandoor does not lead to its breads")
	}
}
