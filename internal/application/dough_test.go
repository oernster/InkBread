package application_test

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/leaves"

	"inkbread/internal/application"
	"inkbread/internal/domain/measured"
	"inkbread/testkit"
)

// FR-047: time goes with temperature; the words stand where a rise is shown and nowhere is a rising time the app's own.
func TestNoRisingTime(t *testing.T) {
	t.Parallel()
	shows(t, application.Dough, "", "No page here gives one rising time for everyone: time goes with temperature. A dough is judged by eye.")
	shows(t, application.Dough, "rise", "This is no timetable: a warmer kitchen is quicker, a cooler one slower.")
	for _, r := range testkit.Held().Almanac.Recipes.All() {
		said := strings.Builder{}
		for _, p := range every(t, leads("recipe/"+r.ID), nil) {
			said.WriteString(p.Says())
		}
		if !strings.Contains(said.String(), "Your dough goes by its own warmth: judge it by eye.") {
			t.Errorf("%s does not say that a dough is judged by eye", r.Name)
		}
	}
}

// FR-048: the figures are those of the tables and the page says whose they are.
func TestSalt(t *testing.T) {
	t.Parallel()
	shows(t, application.Dough, "salt", "Measured", "Tables 2 and 3", "kept in the dough", "lost to the air", "One trial, one flour, 1.2% yeast.")
	gas := testkit.Held().Sets.Gas
	const kept, lost, loaf = 1435, 806, 3.85 // the first rows of Tables 2 and 3 of PMC5575641
	if gas[0].Kept != kept || gas[0].Lost != lost || testkit.Held().Sets.Loaves[0].Volume != loaf {
		t.Errorf("without salt %+v, %+v", gas[0], testkit.Held().Sets.Loaves[0])
	}
	if !slices.IsSortedFunc(gas, func(a, b measured.Gas) int { return cmp.Compare(b.Lost, a.Lost) }) {
		t.Error("the gas lost does not fall with the salt")
	}
}

// FR-049, FR-050: every sign of the schematic has its name; the yeast's degrees stand in both units.
func TestGlutenAndYeast(t *testing.T) {
	t.Parallel()
	shows(t, application.Dough, "gluten", "Schematic", "not to scale", "mixed", "kneaded", "glutenin, springy", "gliadin, yielding", "a bond between two")
	shows(t, application.Dough, "yeast", "26 to 28 °C, 78 to 82 °F", "49 °C, 120 °F", "TM 10-410", "under the electron microscope")
}

// FR-051: two doughs of one trial, read off a figure, with the manual's finger test.
func TestTheRise(t *testing.T) {
	t.Parallel()
	shows(t, application.Dough, "rise", "read off the figure", "yeast alone", "yeast with 2.5% sugar", "If the indentation of the dough caused by the fingers")
}

// FR-052, FR-053: each bakery has its mark; the samples without a pH are counted; each scale of the flours is told.
func TestSourdoughAndStrength(t *testing.T) {
	t.Parallel()
	sets := testkit.Held().Sets
	const samples = 18
	if len(sets.Sour) != samples || sets.NoPH == 0 {
		t.Errorf("%d samples, %d without a pH", len(sets.Sour), sets.NoPH)
	}
	shows(t, application.Dough, "sourdough", "18 samples", fmt.Sprintf("Left out as not measured: %d samples", sets.NoPH), "bakery A", "bakery B", "bakery C", "bakery D")
	shows(t, application.Dough, "strength", "Each kind of bar has its own scale")
	for _, c := range sets.Classes {
		shows(t, application.Dough, "strength", c.Name, "W "+leaves.Num(c.Strength), leaves.Num(c.Protein)+"% protein")
	}
}

// FR-047, FR-061: the law's words with their days and the authorities' with their names.
func TestLawAndSafety(t *testing.T) {
	t.Parallel()
	shows(t, application.Dough, "law", "Common wheat flour in England", "from 13 December 2026", "0.250", "Open Government Licence v3.0", "read on 29 December 2026")
	shows(t, application.Dough, "safety", "US Centers for Disease Control and Prevention", "US Food and Drug Administration", "Never taste raw dough")
	if all := listed(every(t, at(application.Dough, "topics"), nil), "topic"); len(all) != len(ids("topic")) {
		t.Errorf("the list has %d of %d topics", len(all), len(ids("topic")))
	}
	if all := listed(every(t, at(application.Dough, "studies"), nil), "study"); len(all) != len(ids("study")) {
		t.Errorf("the list has %d of %d studies", len(all), len(ids("study")))
	}
}

// FR-054: eight lines, each with who says it; they are not one baking.
func TestDegreeByDegree(t *testing.T) {
	t.Parallel()
	const lines = 8
	heats := testkit.Held().Sets.Heats
	if len(heats) != lines {
		t.Errorf("%d lines", len(heats))
	}
	for _, h := range heats {
		if h.Who == "" {
			t.Errorf("%s has no source", h.What)
		}
		shows(t, application.Oven, "", h.What, h.Who)
	}
	shows(t, application.Oven, "", "they are not one baking")
	if said := drawnWith(func(h *application.Held) { h.Sets.Heats[0].Where = "elsewhere" }, at(application.Oven, "")); !strings.Contains(said, heats[0].What) {
		t.Error("a line of no known place is lost")
	}
}

// FR-055, FR-056: six moments to the heights that were read, with what is ours named; three ways of heat told by line and hue.
func TestInTheOven(t *testing.T) {
	t.Parallel()
	shows(t, application.Oven, "spring", "into the oven | 20 mm", "4 minutes | 28 mm, 44 °C", "28 minutes | 52 mm, 106 °C", "read off the figure", "is not given in what we hold", "The colours and the bubbles are ours")
	shows(t, application.Oven, "heat", "conduction, from the floor", "radiation, from the vault", "convection, by moving air", "Schematic")
	for _, wide := range []float64{2000, 1000} { // six in one row, else three over three
		const high = 700
		if marks := drawnIn(t, at(application.Oven, "spring"), wide, high); len(marks) == 0 {
			t.Errorf("nothing is drawn %v wide", wide)
		}
	}
}

// FR-057, FR-058, FR-059: as printed, the odd value named; the agency's words; the spread and no days of keeping.
func TestDoneCrustAndStaling(t *testing.T) {
	t.Parallel()
	shows(t, application.Oven, "core", "24", "26.8", "28.8", "21.2", "22.5", "18.8", "21.3", "28.3", "It stands here as printed", "no timetable")
	shows(t, application.Oven, "crust", "2-acetyl-1-pyrroline", "PubChem", "Food Standards Agency", "Acrylamide is a chemical substance", "Hydrogen on the carbon is left out")
	shows(t, application.Oven, "staling", "The black line is the spread", "0.51", "0.27", "0.29", "0.41", "Food that is obviously rotten or containing mould should not be eaten.")
	lacks(t, page(t, at(application.Oven, "staling")), "keeps for", "days in")
}
