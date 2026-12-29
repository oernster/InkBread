package application_test

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"testing"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/countries"
	"remarkablepro-common/domain/told"
	"remarkablepro-common/testkit/leafkit"

	"inkbread/internal/application"
	"inkbread/internal/domain/breads"
	"inkbread/internal/domain/world"
	"inkbread/testkit"
)

// landsOn is the map of a page in the landscape layout.
func landsOn(t *testing.T, at leaves.Link) (leaves.Lands, []leaves.Mark) {
	t.Helper()
	of, has := testkit.Book().Leaf(at, nil)
	if !has {
		t.Fatalf("there is no page at %v", at)
	}
	for _, column := range of.Wide {
		for _, b := range column.Blocks {
			if draw, is := b.(leaves.Draw); is {
				marks := draw.What(leafkit.Room(1400, 900))
				if of, is := marks[0].(leaves.Lands); is {
					return of, marks[1:]
				}
			}
		}
	}
	t.Fatalf("no map at %v", at)
	return leaves.Lands{}, nil
}

// FR-031: each country is filled by how many breads are told of there; the key has every step and the dot is explained.
func TestTheMapOfBreads(t *testing.T) {
	t.Parallel()
	first := page(t, at(application.World, ""))
	holds(t, first, "10 breads or more", "3 to 9", "1 or 2", "none told of", "A red dot: one of", "It is never a proof of where the bread began.")
	h := testkit.Held()
	of, dots := landsOn(t, at(application.World, ""))
	for _, code := range ids("land") {
		n := len(h.Breads.Told(code))
		want := leaves.Cyan
		switch {
		case n >= 10:
			want = leaves.Orange
		case n >= 3:
			want = leaves.Yellow
		}
		if got := of.Fills[code].Hue; got != want {
			t.Errorf("%s with %d breads is %s", code, n, got)
		}
	}
	if len(of.Fills) != len(ids("land")) {
		t.Errorf("%d countries are filled", len(of.Fills))
	}
	places := 0
	for _, s := range h.Spots {
		if strings.HasPrefix(s.Of, "bread/") {
			places++
		}
	}
	holds(t, first, fmt.Sprintf("one of %d places", places))
	if len(dots) == 0 || len(dots) > places {
		t.Errorf("%d dots for %d places", len(dots), places)
	}
	goes(t, first, "page/maize", "page/steamed", "page/africa", "page/protected")
	for part, name := range []string{"Europe", "Middle East", "Asia", "Africa", "North America", "South America"} {
		holds(t, page(t, at(application.World, "nearer"), to("world.near", part)), "Nearer: "+name)
	}
}

// FR-032: a country shows its breads with a number on the map for each that has a place, each explained beside it.
func TestACountry(t *testing.T) {
	t.Parallel()
	link := leads("land/IN")
	pages := every(t, link, nil)
	if n := len(listed(pages, "bread")); n != 19 || len(pages) != 3 {
		t.Errorf("India has %d breads on %d pages", n, len(pages))
	}
	for _, code := range ids("land") {
		at := leads("land/" + code)
		for {
			of, has := testkit.Book().Leaf(at, nil)
			if !has {
				t.Fatalf("%s has no page", code)
			}
			numbersHaveLines(t, code, of)
			if at.From += of.Listing.Tall; at.From >= of.Listing.Rows {
				break
			}
		}
	}
	holds(t, page(t, link, to("world.sort", 1)), "Sort by name")
	goes(t, see(t, "land/IT"), "bread/focaccia")
	if italy := see(t, "land/IT"); len(testkit.Held().Customs.In("Italy")) > 0 && !reaches(italy, leaves.At(application.Customs, "land", "Italy")) {
		t.Error("Italy does not lead to its customs")
	}
}

// numbersHaveLines holds the numbers on a map to the lines beside it, which are 1, 2, 3 and so on.
func numbersHaveLines(t *testing.T, who string, of leaves.Leaf) {
	t.Helper()
	var onMap, inKey []string
	for _, column := range of.Wide {
		for _, b := range column.Blocks {
			switch b := b.(type) {
			case leaves.Draw:
				for _, m := range b.What(leafkit.Room(700, 900)) {
					if w, is := m.(leaves.Text); is {
						onMap = append(onMap, w.Words)
					}
				}
			case leaves.Items:
				for _, row := range b.Rows {
					inKey = append(inKey, row.Before)
				}
			}
		}
	}
	for i, n := range inKey {
		if n != strconv.Itoa(i+1) {
			t.Errorf("%s: the line %d is number %s", who, i+1, n)
		}
	}
	if slices.Sort(onMap); !slices.Equal(onMap, slices.Sorted(slices.Values(inKey))) {
		t.Errorf("%s: the map has %v and its lines %v", who, onMap, inKey)
	}
}

// A bread or a mill on the map: with a place, with countries alone or with neither.
func TestOnTheMap(t *testing.T) {
	t.Parallel()
	h := testkit.Held()
	where := func(ref string) leaves.Link { return leaves.At(application.World, "where", ref) }
	placed, alone := 0, 0
	for _, b := range h.Breads {
		ref := "bread/" + b.ID
		spot := slices.IndexFunc(h.Spots, func(s world.Spot) bool { return s.Of == ref })
		if !reaches(see(t, ref), where(ref)) {
			if spot >= 0 {
				t.Errorf("%s has a place and no map", ref)
			}
			if _, has := testkit.Book().Leaf(where(ref), nil); has {
				t.Errorf("%s has a map that nothing leads to", ref)
			}
			continue
		}
		p := page(t, where(ref))
		if spot >= 0 {
			placed++
			holds(t, p, "the dot: "+h.Spots[spot].Name, "A dot marks a town or about the middle of a region.")
		} else {
			alone++
			holds(t, p, "told of in ", "never a proof")
		}
	}
	if placed == 0 || alone == 0 {
		t.Errorf("%d with a place, %d without", placed, alone)
	}
	holds(t, page(t, where("mill/panemone-windmill")), "the dot: Nashtifan")
}

// FR-033: maize and cassava, steamed breads and those of Africa have a page each, one tap from the world and from history.
func TestTraditions(t *testing.T) {
	t.Parallel()
	for ref, want := range map[string]string{"page/maize": "breads of maize", "page/steamed": "breads cooked in steam", "page/africa": "a choice of our own"} {
		holds(t, see(t, ref), want)
		goes(t, page(t, at(application.World, "")), ref)
		goes(t, page(t, at(application.History, "")), ref)
	}
	if n := len(testkit.Held().Breads.Chosen(breads.Pick{Field: breads.Cooked, Of: "steam"})); !strings.Contains(see(t, "page/steamed").Says(), fmt.Sprintf("%d breads cooked in steam", n)) {
		t.Errorf("%d are cooked in steam", n)
	}
}

// FR-034: 54 registered and 7 applied for, told apart; none of them is the title of a recipe.
func TestProtectedNames(t *testing.T) {
	t.Parallel()
	h := testkit.Held()
	if of := len(h.Names.Of(world.Registered)); of != 54 || len(h.Names)-of != 7 {
		t.Errorf("%d registered of %d", of, len(h.Names))
	}
	holds(t, see(t, "page/protected"), "54 registered, 7 applied for", "It says nothing of its taste", "PDO: protected designation of origin")
	for _, view := range []string{"names", "years"} {
		rows, asked := map[string]bool{}, map[string]bool{}
		for _, p := range every(t, at(application.World, view), nil) {
			for i, w := range p.Words {
				for _, n := range h.Names {
					if w == n.Name {
						rows[n.Name] = true
						asked[n.Name] = asked[n.Name] || strings.Contains(strings.Join(p.Words[i:min(len(p.Words), i+4)], " | "), "asked for in")
					}
				}
			}
		}
		for _, n := range h.Names {
			if !rows[n.Name] || asked[n.Name] != (n.Status != world.Registered) {
				t.Errorf("%s: %s is listed %v, asked for %v, %s", view, n.Name, rows[n.Name], asked[n.Name], n.Status)
			}
		}
	}
	for _, p := range every(t, at(application.World, "names"), nil) {
		if i := slices.Index(p.Words, "Athienitiko psomi"); i >= 0 && !strings.HasPrefix(p.Words[i+1], "Cyprus") {
			t.Errorf("Athienitiko psomi is of %s", p.Words[i+1])
		}
	}
	for _, r := range h.Almanac.Recipes.All() {
		for _, n := range h.Names {
			if strings.EqualFold(r.Name, n.Name) || n.Own != "" && strings.EqualFold(r.Name, n.Own) {
				t.Errorf("the recipe %s has the protected name %s", r.ID, n.Name)
			}
		}
	}
}

// FR-035: 45 customs in six sorts, by the day of the year and by country.
func TestCustoms(t *testing.T) {
	t.Parallel()
	home := page(t, at(application.Customs, ""))
	sum := 0
	classes := map[string]int{}
	for _, c := range testkit.Held().Customs {
		classes[c.Class]++
	}
	for class, n := range classes {
		link := leaves.At(application.Customs, "class", class)
		if !reaches(home, link) || len(listed(every(t, link, nil), "custom")) != n {
			t.Errorf("%s has not its %d customs", class, n)
		}
		sum += n
	}
	if len(classes) != 6 || sum != 45 {
		t.Errorf("%d customs in %d sorts", sum, len(classes))
	}
	through := len(testkit.Held().Customs.Through())
	if n := len(listed(every(t, at(application.Customs, "days"), nil), "custom")); n != through {
		t.Errorf("%d of %d stand through the year", n, through)
	}
	holds(t, page(t, at(application.Customs, "days")), fmt.Sprintf("The other %d customs are of no day.", 45-through))
	lands := map[string]bool{}
	for _, p := range every(t, at(application.Customs, "lands"), nil) {
		maps.Copy(lands, listed([]leafkit.Page{p}, "land"))
	}
	if len(lands) != len(testkit.Held().Customs.Lands()) {
		t.Errorf("%d countries of customs", len(lands))
	}
	for l := range lands {
		page(t, leaves.At(application.Customs, "land", l))
	}
	for _, id := range ids("custom") {
		holds(t, see(t, "custom/"+id), "Sort", "Occasion")
	}
}

// FR-036: neither entry of lavash stands anywhere without the other.
func TestLavashListedTwice(t *testing.T) {
	t.Parallel()
	both := see(t, "page/lavash")
	holds(t, both, "2014", "2016", "the entry of 2014", "the entry of 2016", "Turkey", "Iran", "Kazakhstan", "Armenia", "Azerbaijan", "Kyrgyzstan")
	b := testkit.Book()
	for i := range b.Subjects() {
		for _, e := range b.Entries(leaves.Subject(i + 1)) {
			of, _ := b.Leaf(e.Link, nil)
			said := strings.Join(slices.DeleteFunc(leafkit.Of(of).Words, func(s string) bool {
				return !strings.Contains(s, "avash") || !strings.Contains(s, "UNESCO") && !strings.Contains(s, "Intangible")
			}), " ")
			if said == "" {
				continue
			}
			if strings.Contains(said, "2014") != strings.Contains(said, "2016") && !leafGoes(of, "page/lavash") {
				t.Errorf("%s tells of one entry alone: %.900s", e.Name, said)
			}
		}
	}
}

func leafGoes(of leaves.Leaf, ref string) bool { return reaches(leafkit.Of(of), leads(ref)) }

// What the data has no case of: a country the map does not have, a custom of no country, a bread in no country.
func TestALandWithLittle(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		change func(*application.Held)
		at     leaves.Link
		want   string
	}{
		{func(h *application.Held) { h.Breads.One("sangak").Lands = []string{"QQ"} }, leads("bread/sangak"), "Told of in | QQ"},
		{func(h *application.Held) {
			for i := range h.Spots { // two places at one point have two numbers
				h.Spots[i].Lat, h.Spots[i].Lon = 42.8, 12.6
			}
		}, leads("land/IT"), "A number: a town or the middle of a region."},
		{func(h *application.Held) { h.Customs.One("challah").Occasion = "" }, leads("custom/challah"), "Occasion | not known"},
		{func(h *application.Held) { h.Outlines = &countries.Outlines{} }, leads("land/GR"), "Breads told of in Greece"},
	} {
		if said := drawnWith(c.change, c.at); !strings.Contains(said, c.want) {
			t.Errorf("%q is not in %.700s", c.want, said)
		}
	}
	const crowded = 60 // a map with no room for its numbers still has every one of them
	if marks := drawnIn(t, leads("land/IT"), crowded, crowded); len(marks) == 0 {
		t.Error("nothing is drawn of a crowded country")
	}
	if told.Ref("land/QQ") == "" || testkit.Book().Leads("land/QQ").Subject != 0 {
		t.Error("a country there is not has a page")
	}
}
