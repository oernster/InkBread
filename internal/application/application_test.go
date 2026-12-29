package application_test

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/figures"
	"remarkablepro-common/domain/letters"
	"remarkablepro-common/domain/told"
	"remarkablepro-common/testkit/leafkit"

	"inkbread/internal/application"
	"inkbread/testkit"
)

func at(s leaves.Subject, view string) leaves.Link { return leaves.At(s, view, "") }

func to(dial string, at int) leaves.Preset { return leaves.Preset{Dial: dial, To: at} }

// page is one of the app's own with some dials put.
func page(t *testing.T, at leaves.Link, puts ...leaves.Preset) leafkit.Page {
	t.Helper()
	b := testkit.Book()
	set := dials.Set{}
	for _, p := range puts {
		set = b.Settled(b.Rack().With(set, p.Dial, p.To), p.Dial)
	}
	of, has := b.Leaf(at, set)
	if !has {
		t.Fatalf("there is no page at %v", at)
	}
	return leafkit.Of(of)
}

// see is the page that a name in the data leads to.
func see(t *testing.T, ref string) leafkit.Page {
	t.Helper()
	return page(t, leads(ref))
}

func leads(ref string) leaves.Link { return testkit.Book().Leads(told.Ref(ref)) }

// painted is what a page says that a reader sees as a colour or as a pattern.
var painted = regexp.MustCompile("^([0-9a-f]{6}|dots|up|waves|level|grid|cross|upright)$")

// worded are the words of a page as a reader reads them.
func worded(p leafkit.Page) string {
	return strings.Join(slices.DeleteFunc(slices.Clone(p.Words), painted.MatchString), " | ")
}

// holds says which of some words a page has not.
func holds(t *testing.T, p leafkit.Page, want ...string) {
	t.Helper()
	said := worded(p)
	for _, w := range want {
		if !strings.Contains(said, w) {
			t.Errorf("%q is not in: %.300s", w, said)
		}
	}
}

func lacks(t *testing.T, p leafkit.Page, never ...string) {
	t.Helper()
	for _, w := range never {
		if strings.Contains(p.Says(), w) {
			t.Errorf("%q is on the page: %.900s", w, p.Says())
		}
	}
}

// reaches says whether a page has a way to a place.
func reaches(p leafkit.Page, link leaves.Link) bool {
	return slices.ContainsFunc(p.Acts, func(a leaves.Act) bool { return a.Kind == leaves.Goes && a.Link == link })
}

// goes says which of some things a page has no way to.
func goes(t *testing.T, p leafkit.Page, to ...string) {
	t.Helper()
	for _, ref := range to {
		if link := leads(ref); link.Subject == 0 || !reaches(p, link) {
			t.Errorf("no way to %s from: %.300s", ref, p.Says())
		}
	}
}

// ids are the IDs of the things of a sort.
func ids(sort string) (out []string) {
	for _, one := range testkit.Held().Almanac.Things {
		if one.Sort == sort {
			out = append(out, one.ID)
		}
	}
	return out
}

// every is each page of a list.
func every(t *testing.T, at leaves.Link, set dials.Set) (out []leafkit.Page) {
	t.Helper()
	for {
		of, has := testkit.Book().Leaf(at, set)
		if !has {
			t.Fatalf("there is no page at %v", at)
		}
		out = append(out, leafkit.Of(of))
		if of.Listing.Tall == 0 || at.From+of.Listing.Tall >= of.Listing.Rows {
			return out
		}
		at.From += of.Listing.Tall
	}
}

// listed are the things of a view that the pages of a list lead to, each once.
func listed(of []leafkit.Page, view string) map[string]bool {
	out := map[string]bool{}
	for _, p := range of {
		for _, a := range p.Acts {
			if a.Link.View == view {
				out[a.Link.ID] = true
			}
		}
	}
	return out
}

// drawnWith is the page of a book over what is built in with something changed, for what the data has no case of.
func drawnWith(change func(*application.Held), at leaves.Link, puts ...leaves.Preset) string {
	h := testkit.Fresh()
	change(&h)
	b := testkit.Over(h)
	set := dials.Set{}
	for _, p := range puts {
		set = b.Rack().With(set, p.Dial, p.To)
	}
	of, has := b.Leaf(at, set)
	return fmt.Sprint(has, " ", leafkit.Of(of).Says())
}

// drawnIn are the marks of a page's drawings in a room of some size.
func drawnIn(t *testing.T, at leaves.Link, wide, high float64) (out []leaves.Mark) {
	t.Helper()
	of, has := testkit.Book().Leaf(at, nil)
	if !has {
		t.Fatalf("there is no page at %v", at)
	}
	blocks := slices.Clone(of.Tall)
	for _, c := range of.Wide {
		blocks = append(blocks, c.Blocks...)
	}
	for i := 0; i < len(blocks); i++ {
		switch b := blocks[i].(type) {
		case leaves.Draw:
			out = append(out, b.What(leafkit.Room(wide, high))...)
		case leaves.Split:
			for _, c := range b.Parts {
				blocks = append(blocks, c.Blocks...)
			}
		}
	}
	return out
}

const leastPages = 1000

// FR-004, FR-005, FR-018, FR-020, FR-021, NFR-COLOUR-001: every page that a tap leads to is there and is told by somebody, each
// dial of it at its least and its most as well.
func TestEveryPageIsThere(t *testing.T) {
	leafkit.Walk{Book: testkit.Book(), Least: leastPages}.Everywhere(t)
}

// FR-001, FR-019: twelve subjects under a bread that is another one every day until each with a photograph has come once.
func TestTheFrontPage(t *testing.T) {
	t.Parallel()
	const subjects = 12
	front := testkit.Book().Front()
	if len(front.Tiles) != subjects || len(testkit.Book().Subjects()) != subjects {
		t.Errorf("%d tiles", len(front.Tiles))
	}
	for i, tile := range front.Tiles {
		if tile.Name != testkit.Book().Subjects()[i] || tile.Count == "" || tile.Draw == nil {
			t.Errorf("the tile %d is %q, %q", i, tile.Name, tile.Count)
		}
	}
	h := testkit.Held()
	holds(t, leafkit.Of(front), fmt.Sprintf("%d breads", len(h.Breads)), fmt.Sprintf("%d lands or peoples", len(ids("land"))), fmt.Sprintf("%d customs", len(h.Customs)),
		fmt.Sprintf("%d grains, %d flours", len(ids("grain")), len(ids("flour"))), fmt.Sprintf("%d mills, %d ovens", len(ids("mill")), len(ids("oven"))),
		fmt.Sprintf("%d recipes", len(h.Almanac.Recipes.All())), fmt.Sprintf("%d moments", len(h.Almanac.Moments.All())), fmt.Sprintf("%d and their causes", len(h.Faults)), "What is built in needs no network.")
	if again := testkit.Book().Front(); again.Name != front.Name {
		t.Errorf("one day has %q and %q", front.Name, again.Name)
	}
	days := testkit.Fronts()
	seen := map[leaves.Link]bool{}
	for i, f := range days {
		if f.Picture.Key == "" || len(f.Words) == 0 || seen[f.Link] {
			t.Errorf("after %d days %s comes again or has no photograph or no words", i, f.Name)
		}
		seen[f.Link] = true
	}
	if len(days) == 0 || !seen[front.Link] {
		t.Errorf("%d days without %s", len(days), front.Name)
	}
}

// found is what the letters typed find, in the order Find shows it.
func found(typed string) (out []leaves.Entry) {
	b := testkit.Book()
	var folded []string
	var rows []leaves.Entry
	for i := range b.Subjects() {
		for _, e := range b.Entries(leaves.Subject(i + 1)) {
			for _, called := range append([]string{e.Name}, e.Also...) {
				folded, rows = append(folded, letters.Fold(figures.OnLine(called))), append(rows, e)
			}
		}
	}
	for _, i := range letters.Find(folded, typed) {
		out = append(out, rows[i])
	}
	return out
}

// FR-014, FR-018: what Find finds: breads first, other names as well and accents counting for nothing.
func TestFind(t *testing.T) {
	t.Parallel()
	bar := found("bar")
	if len(bar) == 0 || bar[0].Link != leads("bread/barbari-bread") {
		t.Errorf("bar finds %+v", bar)
	}
	for typed, want := range map[string]string{"bar": "grain/barley", "ruisreikaleipa": "bread/ruisreikaleipa", "tand": "oven/tandoor", "eury": "person/eurysaces", "focaccia i": "recipe/wb-4658422", "millst": "mill/millstone"} {
		if !slices.ContainsFunc(found(typed), func(e leaves.Entry) bool { return e.Link == leads(want) }) {
			t.Errorf("%q does not find %s", typed, want)
		}
	}
	for typed, sort := range map[string]string{"bar": "bread: ", "barley": "grain: ", "focaccia i": "recipe, ", "india": "country"} {
		if e := found(typed)[0]; !strings.HasPrefix(e.Under, sort) {
			t.Errorf("%q finds %q, said to be %q", typed, e.Name, e.Under)
		}
	}
	if title := testkit.Book().FindTitle(); strings.Contains(title, "atlas") {
		t.Errorf("the search is headed %q", title)
	}
	if none := found("zzz"); len(none) != 0 {
		t.Errorf("zzz finds %+v", none)
	}
}

// FR-004: About these figures says of each subject what its numbers cover, with the numbers of the data, then its sources.
func TestWhatTheNumbersCover(t *testing.T) {
	t.Parallel()
	b := testkit.Book()
	for of, want := range map[leaves.Subject]string{
		application.Breads: "262 breads: 201 in full, 61 with a shorter page. 34 of them are next to bread and are marked so. They are those that our sources describe, not all there are.",
		application.World:  "Of 61 protected names, 7 are applied for", application.Customs: "45 customs", application.Grain: "FAO keeps no line of its own for teff", application.Mill: "33 mills and machines; 17 ovens",
		application.Dough: "None foretells yours", application.Oven: "None foretells yours", application.Workshop: "211 recipes, whole. None was baked for this app.", application.Faults: "13 faults",
		application.History: "49 of these 90 moments", application.Laboratory: "is our own", application.Mine: "what you did not write down is never filled in",
	} {
		said := b.Behind(of)
		if !strings.Contains(said[0], want) || len(said) == 1 {
			t.Errorf("%s says %q", b.Subjects()[of-1], said)
		}
	}
}

// FR-012, FR-016: a page about one thing has its article and its notes; a list has neither.
func TestArticlesAndNotes(t *testing.T) {
	t.Parallel()
	b := testkit.Book()
	for _, ref := range []string{"bread/sangak", "page/yeast", "page/lavash", "page/early"} {
		one, _ := b.Leaf(leads(ref), nil)
		if one.Article == "" || one.Matter.Key == "" {
			t.Errorf("%s has the article %q and the notes %v", ref, one.Article, one.Matter)
		}
	}
	wall, _ := b.Leaf(at(application.Breads, ""), nil)
	if wall.Article != "" || wall.Matter.Key != "" || b.NotFor() == "" {
		t.Errorf("the wall has the article %q and the notes %v", wall.Article, wall.Matter)
	}
	if _, has := see(t, "step/divide").Ways["Read about it"]; has {
		t.Error("a step of the manual has no article and offers one")
	}
}

// FR-021: what there is not has no page.
func TestNoSuchPage(t *testing.T) {
	t.Parallel()
	b := testkit.Book()
	views := map[string]bool{"none": true, "fault": true, "tool": true, "flour": true, "study": true, "topic": true, "step": true, "moment": true, "person": true, "patent": true}
	for _, view := range strings.Split("bread,shape,group,change,country,where,custom,class,land,grain,mill,oven,recipe,recipes of,percents of,book,cause,plan step", ",") {
		views[view] = true
	}
	for i := range b.Subjects() {
		for view := range views {
			if _, has := b.Leaf(leaves.At(leaves.Subject(i+1), view, "none"), nil); has {
				t.Errorf("%s has a %s called none", b.Subjects()[i], view)
			}
		}
	}
	for _, link := range []leaves.Link{{}, leaves.At(application.Laboratory, "plan step", "8"), leaves.At(application.Faults, "cause", "17"), leaves.At(application.Faults, "cause", "0,x"), leaves.At(application.Workshop, "percents of", "pg9935-7117"),
		leaves.At(application.Breads, "group", "holds:none"), leaves.At(application.Workshop, "recipes of", "bread/bagel")} {
		if _, has := b.Leaf(link, nil); has {
			t.Errorf("there is a page at %v", link)
		}
	}
	if to := b.Leads("page/none"); to.Subject != 0 {
		t.Errorf("a page there is not leads to %v", to)
	}
	if names := application.Pages(); len(names) == 0 || slices.ContainsFunc(names, func(n string) bool { return b.Leads(told.Ref("page/"+n)).Subject == 0 }) {
		t.Errorf("one of the pages %v leads nowhere", names)
	}
}

// FR-003, FR-011: every sentence says whose it is.
func TestEverySentenceHasItsSource(t *testing.T) {
	t.Parallel()
	check := func(what string, of []cited.Words) {
		for _, w := range of {
			if w.From.Name == "" || w.From.Address == "" || w.From.Licence == "" {
				t.Errorf("%s: %+v", what, w.From)
			}
		}
	}
	for _, one := range testkit.Held().Almanac.Things {
		check(one.Sort+"/"+one.ID, one.Words)
	}
	for _, m := range testkit.Held().Almanac.Moments.All() {
		check("moment/"+m.ID, m.Words)
	}
	for _, p := range testkit.Held().Almanac.People.All() {
		check("person/"+p.ID, p.Words)
	}
}

// Nothing here is said to be the best, to be free of anything or to come first from a country; nobody is told what to eat.
func TestWhatIsNeverSaid(t *testing.T) {
	t.Parallel()
	b := testkit.Book()
	never := []string{"free of gluten.", "gluten-free bread here", "healthiest", "the best bread", "good for you", "was invented in", " atlas "}
	for i := range b.Subjects() {
		for _, e := range b.Entries(leaves.Subject(i + 1)) {
			of, has := b.Leaf(e.Link, nil)
			if !has {
				t.Fatalf("%v is no page", e.Link)
			}
			quoted := map[string]bool{}
			if one := testkit.Held().Almanac.One(told.Ref(e.Key)); one != nil {
				for _, s := range one.Says() {
					quoted[s] = true
				}
				for _, aside := range one.Asides { // a legend, told as one
					for _, s := range aside.Words.Sentences {
						quoted[s] = true
					}
				}
			}
			for _, w := range leafkit.Of(of).Words {
				for _, n := range never {
					if strings.Contains(w, n) && !quoted[w] {
						t.Errorf("%v says %q", e.Link, w)
					}
				}
			}
		}
	}
}
