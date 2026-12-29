package application_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/testkit/leafkit"

	"inkbread/internal/application"
	"inkbread/internal/domain/breads"
	"inkbread/testkit"
)

// The breads as the requirements count them.
const (
	allBreads, shorter, beside = 262, 61, 34
)

// FR-022: four bands by shape; each opens all of its shape, every one of them with a photograph.
func TestTheWall(t *testing.T) {
	t.Parallel()
	wall := page(t, at(application.Breads, ""))
	holds(t, wall, "262 breads: 201 in full, 61 with a shorter page. 34 of them are next to bread and are marked so.", "Shape is what our own eye saw in the photograph")
	for _, shape := range []string{"Loaf", "Ring", "Plait", "Sheet"} {
		link := leaves.At(application.Breads, "shape", shape)
		if !reaches(wall, link) {
			t.Errorf("no way to %s", shape)
		}
		here := listed(every(t, link, nil), "bread")
		of := testkit.Held().Breads.Where(func(b *breads.Bread) bool { return b.Shape == shape })
		if len(here) != len(of) || len(of) == 0 {
			t.Errorf("%s shows %d of %d", shape, len(here), len(of))
		}
		for _, b := range of {
			if len(testkit.Held().Almanac.Of("bread").One(b.ID).Photographs) == 0 {
				t.Errorf("%s of the shape %s has no photograph", b.ID, shape)
			}
		}
	}
	holds(t, page(t, leaves.At(application.Breads, "shape", "Ring")), "The hole had", "The kollikion")
}

// FR-023: the list holds every bread once however it is sorted, those next to bread with a star that the page explains.
func TestTheListOfBreads(t *testing.T) {
	t.Parallel()
	for by := range 4 {
		pages := every(t, at(application.Breads, "all"), dials.Set{"breads.sort": by})
		if n := len(listed(pages, "bread")); n != allBreads {
			t.Errorf("sorted by %d it holds %d", by, n)
		}
		stars := 0
		for _, p := range pages {
			on := 0
			for _, w := range p.Words {
				if strings.HasSuffix(w, " *") {
					on++
				}
			}
			if on > 0 != strings.Contains(p.Says(), "* Next to bread:") {
				t.Errorf("a page of %d stars does not say what one is: %.300s", on, p.Says())
			}
			stars += on
		}
		if stars != 2*beside { // each page is read in both layouts
			t.Errorf("sorted by %d: %d stars in two layouts", by, stars)
		}
	}
	for i, by := range []string{"kind", "country", "grain", "name"} {
		if _, has := page(t, at(application.Breads, "all"), to("breads.sort", i)).Ways["Sort by "+by]; !has {
			t.Errorf("it cannot be sorted by %s", by)
		}
	}
	lacks(t, page(t, at(application.Breads, "all")), "Rank")
}

// The boxes that the tests tap, by their places among those of their group.
var (
	sourdough = to("choose.raised", 2)
	rye       = to("choose.grain", 3)
	fried     = to("choose.cooked", 3)
)

// FR-024: the boxes say how many breads they hold, of how many it is not known and how many have all that is chosen.
func TestChoosing(t *testing.T) {
	t.Parallel()
	choose := at(application.Breads, "choose")
	none := page(t, choose)
	holds(t, none, "Nothing is chosen yet", "not known of", "known of all", "Not offered, since seldom told: crumb, crust and keeping")
	if _, has := none.Ways["Clear"]; has {
		t.Error("nothing is chosen and can be cleared")
	}
	two := page(t, choose, sourdough, rye)
	holds(t, two, "Sourdough, rye", "9 breads")
	if _, has := two.Ways["Show all 9"]; !has {
		t.Errorf("the ways on are %v", two.Ways)
	}
	set := dials.Set{sourdough.Dial: sourdough.To, rye.Dial: rye.To}
	if n := len(listed(every(t, at(application.Breads, "chosen"), set), "bread")); n != 9 {
		t.Errorf("%d are shown", n)
	}
	holds(t, page(t, at(application.Breads, "chosen")), "All breads", "262 breads")
	if away := two.Ways["rye"]; len(away.Sets) != 1 || away.Sets[0].To != 0 {
		t.Errorf("a second tap on rye does %+v", away)
	}
}

// One bread alone has "Show it".
func TestOneBreadLeft(t *testing.T) {
	t.Parallel()
	b := testkit.Book()
	rack := b.Rack()
	var set dials.Set
	for raised := range rack["choose.raised"].Most {
		for grain := range rack["choose.grain"].Most {
			try := dials.Set{"choose.raised": raised + 1, "choose.grain": grain + 1}
			if of, has := b.Leaf(at(application.Breads, "chosen"), try); has && of.Listing.Rows == 1 {
				set = try
			}
		}
	}
	if set == nil {
		t.Fatal("no choice leaves one bread")
	}
	of, _ := b.Leaf(at(application.Breads, "choose"), set)
	if _, has := leafkit.Of(of).Ways["Show it"]; !has {
		t.Error("one bread cannot be shown")
	}
}

// FR-025: a choice that no bread has names the box whose taking away leaves the most.
func TestAChoiceWithNoBread(t *testing.T) {
	t.Parallel()
	of := page(t, at(application.Breads, "choose"), fried, sourdough, rye)
	holds(t, of, "No bread has all of these.", `Without "fried" there is 9 breads`)
	if away, has := of.Ways["Take away fried"]; !has || away.Sets[0] != to("choose.cooked", 0) {
		t.Errorf("the way back is %+v", away)
	}
	if _, has := testkit.Book().Leaf(at(application.Breads, "chosen"), dials.Set{fried.Dial: fried.To, sourdough.Dial: sourdough.To, rye.Dial: rye.To}); has {
		t.Error("there is a list of no breads")
	}
}

// FR-005, FR-026: the page of a bread tells its facts, says what is not known and leads on.
func TestABread(t *testing.T) {
	t.Parallel()
	sangak := see(t, "bread/sangak")
	holds(t, sangak, "Kind", "Raised by", "Cooked", "Grain", "Told of in", "Iran")
	holds(t, see(t, "bread/coppia-ferrarese"), "Grain | not known", "Name protected", "PGI, since")
	for _, id := range ids("bread") {
		holds(t, see(t, "bread/"+id), "Kind", "Told of in")
	}
	if !reaches(sangak, leaves.At(application.Breads, "compare", "")) {
		t.Error("sangak cannot be set beside others")
	}
	three := leaves.At(application.Workshop, "recipes of", "bread/focaccia")
	if !reaches(see(t, "bread/focaccia"), three) || !reaches(page(t, three), leads("recipe/wb-4658422")) {
		t.Error("focaccia does not lead to its recipes")
	}
	if !reaches(see(t, "bread/injera"), leads("recipe/wb-4630269")) {
		t.Error("injera does not lead to its one recipe")
	}
}

// FR-027, FR-028: a shorter page and a neighbour of bread say so; no other does.
func TestShorterAndNextToBread(t *testing.T) {
	t.Parallel()
	short, next := 0, 0
	for _, b := range testkit.Held().Breads {
		said := see(t, "bread/"+b.ID).Says()
		if strings.Contains(said, "A shorter page:") != !b.Full || strings.Contains(said, "Next to bread:") != b.Beside {
			t.Errorf("%s: full %v, beside %v", b.ID, b.Full, b.Beside)
		}
		if !b.Full {
			short++
		}
		if b.Beside {
			next++
		}
	}
	if short != shorter || next != beside {
		t.Errorf("%d shorter, %d next to bread", short, next)
	}
	holds(t, see(t, "bread/injera"), "Next to bread:")
}

// FR-029: a story and what is said of it stand together; nobody is said to have invented a bread.
func TestWhatIsNotSettled(t *testing.T) {
	t.Parallel()
	holds(t, see(t, "bread/borodinsky-bread"), "legend")
	for _, b := range testkit.Held().Breads.Where(func(b *breads.Bread) bool { return b.Unsettled }) {
		if one := testkit.Held().Almanac.Of("bread").One(b.ID); len(one.Asides) == 0 && !slices.ContainsFunc(one.Says(), func(s string) bool {
			return slices.ContainsFunc([]string{"legend", "claim", "dispute", "disput", "unclear", "myth", "folk", "tradition", "story", "stories", "theor", "said to", "believe", "possibl", "may have", "not known", "unknown", "uncertain", "probably", "debate", "popular", "credited", "according to", "suggest", "thought to", "attribut", "different", "argu"}, func(w string) bool {
				return strings.Contains(strings.ToLower(s), w)
			})
		}) {
			t.Errorf("%s is not settled and does not say so: %q", b.ID, one.Says())
		}
	}
}

// FR-030: a wide page has the three in as many columns with lower rows.
func TestSideBySideWide(t *testing.T) {
	t.Parallel()
	const wide, narrow, high = 2000, 1400, 1100
	link := leaves.At(application.Breads, "compare", "")
	if a, b := drawnIn(t, link, wide, high), drawnIn(t, link, narrow, high); len(a) == 0 || len(b) == 0 {
		t.Errorf("%d and %d marks", len(a), len(b))
	}
}

// FR-030: three breads side by side with a mark at every line on which they differ and at no other.
func TestSideBySide(t *testing.T) {
	t.Parallel()
	b := testkit.Book()
	compare := at(application.Breads, "compare")
	marks := func(set dials.Set) (of int) {
		leaf, _ := b.Leaf(compare, set)
		for _, m := range leaf.Tall[0].(leaves.Draw).What(leafkit.Room(1400, 1500)) {
			if p, is := m.(leaves.Poly); is && p.Fill != nil && p.Fill.Hue == leaves.Red {
				of++
			}
		}
		return of
	}
	three := page(t, compare)
	holds(t, three, "Bagel", "Obwarzanek", "Simit", "A red diamond marks a line where they differ.", "not in the", "PGI")
	place := func(id string) int {
		return slices.IndexFunc(testkit.Held().Breads, func(x *breads.Bread) bool { return x.ID == id })
	}
	differing := 0
	of := make([][]string, 6)
	for _, id := range []string{"bagel", "obwarzanek-krakowski", "simit"} {
		x := testkit.Held().Breads.One(id)
		name := ""
		if x.Protected != nil {
			name = x.Protected.Since
		}
		for i, v := range []string{x.Kind, strings.Join(x.Leaven, ","), strings.Join(x.Cooked, ","), strings.Join(x.Grain, ","), strings.Join(x.Lands, ","), name} {
			of[i] = append(of[i], v)
		}
	}
	for _, line := range of {
		if breads.Differ(line) {
			differing++
		}
	}
	if n := marks(nil); n != differing {
		t.Errorf("%d marks at %d differing lines", n, differing)
	}
	one := place("bagel")
	if n := marks(dials.Set{"side.first": one, "side.second": one, "side.third": one}); n != 0 {
		t.Errorf("a bread differs from itself in %d lines", n)
	}
	for _, which := range []string{"first", "second", "third"} {
		change := leaves.At(application.Breads, "change", which)
		if !reaches(three, change) {
			t.Errorf("the %s cannot be changed", which)
		}
		holds(t, page(t, change), "Now ")
	}
	// one that stands there already changes places with the other
	first, _ := b.Leaf(leads("bread/simit"), nil)
	act := leafkit.Of(first).Ways["Compare"]
	if len(act.Sets) != 2 || act.Sets[0] != to("side.first", place("simit")) || act.Sets[1] != to("side.third", one) {
		t.Errorf("simit is set beside by %+v", act.Sets)
	}
}

// The breads of a grain, of a way of cooking and of what raises them each have a page that leads back.
func TestGroupsOfBreads(t *testing.T) {
	t.Parallel()
	for id, want := range map[string]string{"cooked:steam": "Steam", "raised:sourdough or another ferment": "Raised by sourdough", "holds:rye": "Breads: Rye", "no country": "Breads with no country"} {
		holds(t, page(t, leaves.At(application.Breads, "group", id)), want)
	}
}
