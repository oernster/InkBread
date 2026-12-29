package application_test

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/testkit/leafkit"

	"inkbread/internal/application"
	"inkbread/internal/domain/workshop"
	"inkbread/testkit"
)

const rawFlour = "Tasting or eating raw (unbaked) dough or batter can put you at risk for food poisoning."

// whole is all that the pages of one thing say, one after another.
func whole(t *testing.T, ref string) string {
	t.Helper()
	said := strings.Builder{}
	for _, p := range every(t, leads(ref), nil) {
		said.WriteString(p.Says())
	}
	return said.String()
}

// FR-060: the arrows walk the 17 steps in their order, each of which says which it is.
func TestTheSteps(t *testing.T) {
	t.Parallel()
	const steps = 17
	all := ids("step")
	if len(all) != steps {
		t.Fatalf("%d steps", len(all))
	}
	for i, id := range all {
		holds(t, see(t, "step/"+id), fmt.Sprintf("Step %d of %d", i+1, steps))
		one, _ := testkit.Book().Leaf(leads("step/"+id), nil)
		if last := i == steps-1; !one.Arrows || last != (one.After.Kind == leaves.Act{}.Kind && one.After.Link == leaves.Link{}) || !last && one.After.Link != leads("step/"+all[i+1]) {
			t.Errorf("after %s the arrow leads to %v", id, one.After.Link)
		}
	}
}

// FR-061: the authority's words stand on every step before the oven, on every recipe and on the page of kneading; nobody is
// told to taste a dough.
func TestRawFlour(t *testing.T) {
	t.Parallel()
	all := ids("step")
	for _, id := range all[:slices.Index(all, "bake")] {
		holds(t, see(t, "step/"+id), rawFlour, "US Centers for Disease Control and Prevention")
	}
	for _, r := range testkit.Held().Almanac.Recipes.All() {
		if !strings.Contains(whole(t, "recipe/"+r.ID), rawFlour) {
			t.Errorf("%s has no words on raw flour", r.Name)
		}
	}
	holds(t, see(t, "step/mix"), rawFlour, "Never taste raw dough")
}

// FR-062: every tool with what it is for; none is of one maker.
func TestTheTools(t *testing.T) {
	t.Parallel()
	pages := every(t, at(application.Workshop, "tools"), nil)
	for _, id := range ids("tool") {
		one := testkit.Held().Almanac.Of("tool").One(id)
		if one.Under == "" || !slices.ContainsFunc(pages, func(p leafkit.Page) bool { return strings.Contains(p.Says(), one.Name+" | "+one.Under) }) {
			t.Errorf("%s is not told of with what it is for", one.Name)
		}
	}
}

// FR-063: the list of recipes, what is chosen from them and the breads that have none.
func TestTheRecipes(t *testing.T) {
	t.Parallel()
	all := testkit.Held().Almanac.Recipes.All()
	pages := every(t, at(application.Workshop, "recipes"), nil)
	if got := listed(pages, "recipe"); len(got) != len(all) {
		t.Errorf("the list has %d of %d recipes", len(got), len(all))
	}
	holds(t, pages[0], fmt.Sprintf("%d recipes", len(all)), "141 from Wikibooks, 70 from old books", "pizza dough, brioche, panettone, crumpets, lavash, mantou, pumpernickel and bread without gluten")
	const sourdough, steamed, old = 4, 3, 2 // the places of the choices, 0 for none
	for _, c := range []struct {
		puts []leaves.Preset
		want int
	}{{nil, 211}, {[]leaves.Preset{to("recipes.raised", sourdough)}, 5}, {[]leaves.Preset{to("recipes.cooked", steamed)}, 8}, {[]leaves.Preset{to("recipes.from", old)}, 70}, {[]leaves.Preset{to("recipes.raised", sourdough), to("recipes.cooked", steamed), to("recipes.from", old)}, 0}} {
		choice := page(t, at(application.Workshop, "pick"), c.puts...)
		holds(t, choice, fmt.Sprintf("Recipes with all of that | %d", c.want))
		if _, has := choice.Ways["Show them"]; has != (c.want > 0) {
			t.Errorf("%v: a way to %d recipes: %v", c.puts, c.want, has)
		}
	}
}

// FR-064, FR-065: a recipe whole with its weights and its percentages; one with no weights says why it has none.
func TestARecipe(t *testing.T) {
	t.Parallel()
	said := whole(t, "recipe/wb-4658422")
	for _, want := range []string{"4 cups: 500 g", "3 teaspoons: 18 g", "The times and the heat are the recipe's own.", "425 °F is 218 °C", "Wikibooks Cookbook: Focaccia I", "Sprinkle one teaspoon of the yeast over"} {
		if !strings.Contains(said, want) {
			t.Errorf("Focaccia I has no %q", want)
		}
	}
	shares := page(t, leaves.At(application.Workshop, "percents of", "wb-4658422"))
	parts := testkit.Held().Mixes.One("wb-4658422").Parts
	const five, salt = 5, "3.6%"
	if len(parts) != five {
		t.Errorf("%d parts", len(parts))
	}
	holds(t, shares, "100%", "500 g", salt)
	for _, m := range testkit.Held().Mixes {
		if len(m.Parts) == 0 {
			continue
		}
		most := slices.MaxFunc(m.Parts, func(a, b workshop.Part) int { return cmp.Compare(a.Grams, b.Grams) })
		flour := most.Grams / most.Percent * 100
		for _, p := range m.Parts {
			if off := p.Grams/flour*100 - p.Percent; off > 1 || off < -1 {
				t.Errorf("%s: %s is %.1f g and %.1f%% of %.0f g", m.ID, p.Name, p.Grams, p.Percent, flour)
			}
		}
	}
	for _, id := range []string{"wb-4658399", "wb-4658447"} { // bagels in their water, doughnuts in their fat
		p := page(t, leaves.At(application.Workshop, "percents of", id))
		holds(t, p, "is no part of the dough and has no bar")
		lacks(t, p, "3,780 g", "frying |")
	}
	old := whole(t, "recipe/pg9935-7117")
	for _, want := range []string{"1/2 cake compressed yeast", "does not say how heavy its cake of yeast is", "Tb.: tablespoon", "Shown as history, not as guidance", "1918"} {
		if !strings.Contains(old, want) {
			t.Errorf("the white bread of the old book has no %q", want)
		}
	}
	holds(t, page(t, leaves.At(application.Workshop, "book", "pg9935")), "Woman's Institute Library of Cookery", "public domain")
}

// FR-021, FR-026: the page of every bread that a recipe is of leads to it.
func TestABreadLeadsToItsRecipes(t *testing.T) {
	t.Parallel()
	made := map[string][]string{}
	for _, r := range testkit.Held().Almanac.Recipes.All() {
		if r.Of != "" {
			made[string(r.Of)] = append(made[string(r.Of)], r.ID)
		}
	}
	if len(made) == 0 {
		t.Fatal("no recipe is of a bread")
	}
	for bread, of := range made {
		to := leaves.At(application.Workshop, "recipes of", bread)
		if len(of) == 1 {
			to = leads("recipe/" + of[0])
		}
		if !reaches(see(t, bread), to) {
			t.Errorf("%s does not lead to its %d recipes", bread, len(of))
		}
	}
}

// FR-066: 13 faults against 17 sorts, each of the 74 causes under one at least.
func TestTheFaults(t *testing.T) {
	t.Parallel()
	const faults, sorts, causes = 13, 17, 74
	h := testkit.Held()
	if len(h.Faults) != faults || application.Causes() != sorts || h.Faults.Causes() != causes {
		t.Errorf("%d faults, %d sorts, %d causes", len(h.Faults), application.Causes(), h.Faults.Causes())
	}
	for _, f := range h.Faults {
		for _, c := range f.Causes {
			if len(c.Sorts) == 0 {
				t.Errorf("%s: %q is under no sort", f.ID, c.Words)
			}
		}
	}
	first := page(t, at(application.Faults, ""))
	holds(t, first, "13 faults and 74 causes", "The sorts are ours.")
	table, _ := testkit.Book().Leaf(at(application.Faults, ""), nil)
	if table.Listing.Wide >= faults || table.Listing.Tall < faults {
		t.Errorf("landscape has %d and portrait %d faults a page", table.Listing.Wide, table.Listing.Tall)
	}
	for sort := range sorts {
		of := page(t, leaves.At(application.Faults, "cause", fmt.Sprint(sort)))
		for _, f := range h.Faults.Of(sort) {
			if !reaches(of, leads("fault/"+f.ID)) {
				t.Errorf("the cause %d does not lead to %s", sort, f.ID)
			}
		}
	}
}

// FR-067: every cause of a fault in the manual's words with ways to its subject.
func TestAFault(t *testing.T) {
	t.Parallel()
	const eight = 8
	h := testkit.Held()
	if n := len(h.Faults.One("lack-of-volume").Causes); n != eight {
		t.Errorf("lack of volume has %d causes", n)
	}
	holds(t, see(t, "fault/lack-of-volume"), "8 causes", "Too much salt", "paragraph 55 a of the manual", "The shape is ours.")
	for _, f := range h.Faults {
		p := see(t, "fault/"+f.ID)
		for _, c := range f.Causes {
			holds(t, p, strings.TrimSuffix(c.Words, "."))
		}
		if !slices.ContainsFunc(p.Acts, func(a leaves.Act) bool {
			return a.Kind == leaves.Goes && a.Link.Subject != 0 && a.Link.Subject != application.Faults
		}) {
			t.Errorf("no cause of %s leads on", f.ID)
		}
	}
}

// FR-068: the regions add up to every moment; the page says that its sources lean to Europe.
func TestTheLineOfTime(t *testing.T) {
	t.Parallel()
	const moments, europe = 90, 49
	all := testkit.Held().Almanac.Moments.All()
	if len(all) != moments {
		t.Errorf("%d moments", len(all))
	}
	line := page(t, at(application.History, ""))
	holds(t, line, fmt.Sprintf("Our sources lean to Europe: %d of these %d moments.", europe, moments), "One step is", "9000 years", "50 years")
	goes(t, line, "page/maize", "page/steamed", "page/africa", "page/early")
	of := map[string]int{}
	for _, m := range all {
		of[m.Region]++
	}
	sum := 0
	for region, n := range of {
		holds(t, line, fmt.Sprintf("%s | %d", strings.TrimSuffix(region, " and the Caribbean"), n))
		sum += n
	}
	if sum != moments {
		t.Errorf("the regions add up to %d", sum)
	}
}

// FR-069, FR-070: both dates of the crumbs; a date as exact as its source gives it; a patent is no place of an invention.
func TestMoments(t *testing.T) {
	t.Parallel()
	shows(t, application.History, "early", "14,600 to 11,600 years ago", "14,500-year-old", "Nobody can say that bread began at this place.")
	about, before := 0, 0
	for _, m := range testkit.Held().Almanac.Moments.All() {
		p := see(t, "moment/"+m.ID)
		holds(t, p, m.Date)
		if strings.HasPrefix(m.Date, "around") {
			about++
		}
		if strings.Contains(m.Date, "before") {
			before++
		}
		lacks(t, p, "Invented in |", "Invented at |")
	}
	if about == 0 || before == 0 {
		t.Errorf("%d dates are around a year, %d before one", about, before)
	}
}

// FR-071: 25 people with what each did; a life in slavery is told plainly; Lee's page shows his own patent.
func TestThePeople(t *testing.T) {
	t.Parallel()
	const people = 25
	if n := len(testkit.Held().Almanac.People.All()); n != people {
		t.Errorf("%d people", n)
	}
	holds(t, see(t, "person/lee"), "who were both enslaved, and grew up in South Carolina, also enslaved", "Joseph Lee's kneading machine, first sheet of the patent")
	holds(t, see(t, "person/eurysaces"), "freedman")
	if all := listed(every(t, at(application.History, "trades"), nil), "person"); len(all) != people {
		t.Errorf("the trades have %d of %d people", len(all), people)
	}
}
