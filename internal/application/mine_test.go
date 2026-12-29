package application_test

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/record"
	"remarkablepro-common/testkit/leafkit"
	"remarkablepro-common/testkit/leafkit/ledger"

	"inkbread/internal/application"
	"inkbread/testkit"
)

// The entries of the pictures by their numbers.
const (
	firstPlain   = 3
	secondPlain  = 4
	thirdPlain   = 5
	plainFormula = 6
	wheatStarter = 9
	ryeStarter   = 10
	strongFlour  = 11
	wednesday    = 15
	saturday     = 17
	sundayRye    = 19
	sample       = 19 // so many there are
)

// mine is a page of My bread.
func mine(view string, no int, with string) leaves.Link {
	id := ""
	if no > 0 {
		id = strconv.Itoa(no)
	}
	return leaves.Link{Subject: application.Mine, Place: leaves.Place{View: view, ID: id, With: with}}
}

// reads is a reader on a page of My bread.
func reads(t *testing.T, m *testkit.Mine, at leaves.Link) *leafkit.Reader {
	t.Helper()
	return &leafkit.Reader{TB: t, Book: m, At: at}
}

// on takes a reader to a page.
func on(r *leafkit.Reader, to leaves.Link) *leafkit.Reader {
	r.At = to
	return r
}

// kept is an entry as the store has it.
func kept(t *testing.T, m *testkit.Mine, no int) record.Entry {
	t.Helper()
	i := slices.IndexFunc(m.Store.All, func(e record.Entry) bool { return e.No == no })
	if i < 0 {
		t.Fatalf("there is no entry %d", no)
	}
	return m.Store.All[i]
}

// entry is one of a sort with a name and with facts, given as pairs.
func entry(no int, sort, name string, facts ...string) record.Entry {
	e := record.Entry{No: no, Sort: sort, Day: testkit.Today}
	if name != "" {
		e = e.Writing(diary.Name, testkit.Typed(name))
	}
	for i := 0; i < len(facts); i += 2 {
		e = e.With(facts[i], facts[i+1])
	}
	return e
}

// rows are the names of the rows of a list.
func rows(r *leafkit.Reader) (out []string) {
	for _, b := range r.Leaf().Tall {
		switch of := b.(type) {
		case leaves.Items:
			for _, row := range of.Rows {
				out = append(out, row.Name)
			}
		case leaves.Entries:
			for _, row := range of.Rows {
				out = append(out, row.Name.Typed)
			}
		}
	}
	return out
}

// taps enters figures into one of the boxes of a page that has several.
func taps(r *leafkit.Reader, box int, of string) *leafkit.Reader {
	r.Helper()
	leaf := func() (boxes []leaves.Typed, pad leaves.Pad) {
		for _, b := range r.Leaf().Tall {
			switch b := b.(type) {
			case leaves.Split:
				for _, part := range b.Parts {
					boxes = append(boxes, part.Blocks[1].(leaves.Typed))
				}
			case leaves.Pad:
				pad = b
			}
		}
		return boxes, pad
	}
	const most = 9
	boxes, _ := leaf()
	r.Do(boxes[box].Act)
	for range most {
		_, pad := leaf()
		r.Do(pad.Deletes)
	}
	for _, c := range of {
		_, pad := leaf()
		r.Do(pad.Types(string(c)))
	}
	return r
}

// nowhere fails where a page is there that should not be.
func nowhere(t *testing.T, m *testkit.Mine, to ...leaves.Link) {
	t.Helper()
	for _, at := range to {
		if of, has := m.Leaf(at, nil); has {
			t.Errorf("%v: there is %q", at, of.Title)
		}
	}
}

// FR-085 to FR-088: whatever the pages over the entries of the pictures lead to is there and each of their drawings
// can be drawn.
func TestEveryPageOfMineLeadsSomewhere(t *testing.T) {
	const least = 100
	m := testkit.Wrote(testkit.SomeWeeks()...)
	leafkit.Walk{Book: m, Least: least}.Everywhere(t)
}

// FR-085: a bake keeps what is written down about it by pen or by keys. It is there after a restart.
func TestABakeIsWrittenDown(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote()
	r := reads(t, m, mine("", 0, "")).Sees("Nothing written down yet").Tap("A bake")
	if r.Offers("Bake it again") || r.Offers("What it cost") || r.Offers("Side by side") {
		t.Error("what an empty bake cannot do is offered")
	}
	r.Tap("Its name").Types("RYE").Tap("Flour").Types("WHOLE RYE").Tap("Dough warmth").Types("25")
	r.Tap("Into the oven").Types("965").Tap("Out of the oven").Types("825").Sees("RYE", "WHOLE RYE", "14.5% lost")
	r.Tap("Out of the oven").Types("970").Sees("more than went in").Writes("How it came out", ledger.Stroke(20, 20))
	r.Tap("Crust, crumb and flavour").Rates(4).Sees("The whole loaf")
	again := reads(t, testkit.Wrote(m.Store.All...), mine("", 0, "")).Sees("RYE", "1, latest first")
	if again.Offers("Sort by rating") || again.Offers("Side by side") {
		t.Error("one bake is offered to be sorted or set beside others")
	}
	if e := m.Store.All[0]; e.Facts["crust"] != "4" || e.Rating != 0 || e.Words["came"].Empty() || e.Facts["dough"] != "25" {
		t.Errorf("kept is %+v", e)
	}
	r.Rates(leaves.NoRating)
	if of := m.Store.All[0].Facts["crust"]; of != "" {
		t.Errorf("the rating taken back is %q", of)
	}
	if !m.Penned(application.Mine) || m.Penned(application.Dough) {
		t.Error("the pen writes elsewhere than in My bread")
	}
}

// FR-085: the latest first or the best; the page says what else of the reader's own there is.
func TestTheListOfBakes(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote(testkit.SomeWeeks()...)
	r := reads(t, m, mine("", 0, ""))
	order := func() (out []int) {
		for _, a := range leafkit.Of(r.Leaf()).Acts {
			if no, err := strconv.Atoi(a.Link.ID); err == nil && a.Link.View == application.MyBake && !slices.Contains(out, no) {
				out = append(out, no)
			}
		}
		return out
	}
	r.Sees("5, latest first", "3 of your own", "2 in the kitchen", "4 with their figures")
	if got := order(); !slices.Equal(got, []int{5, 4, 3, 2, 1}) {
		t.Errorf("by day they are %v", got)
	}
	if r.Tap("Sort by rating").Sees("best first"); order()[4] != firstPlain {
		t.Errorf("by rating they are %v", order())
	}
	r.Tap("Sort by day").Sees("latest first")
	reads(t, testkit.Wrote(testkit.SomeWeeks()[thirdPlain:]...), mine("", 0, "")).Sees("No bake is written down yet.")
	lost := testkit.Opened(&ledger.Store{ReadErr: ledger.ErrFull, Err: ledger.ErrFull})
	r = reads(t, lost, mine("", 0, "")).Tap("New bake", "Its name").Types("RYE").Tap("Go back to it")
	on(r, mine("", 0, "")).Sees(diary.NotRead, "RYE", "none yet")
}

// FR-085: a bake keeps its formula as it was on the day, whatever the formula becomes.
func TestABakeKeepsItsFormula(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote(testkit.SomeWeeks()...)
	r := reads(t, m, mine(application.MyFormula, plainFormula, "")).Sees("73%", "the flour is 100%", "The starter is a part of its own")
	r.Tap("Bake it").Sees("In grams: Strong white flour 450", "Water: 73% of the flour.").Misses("450 g", " g,")
	made := r.At.ID
	r.Tap("Formula").Sees("as it was on").Tap("The formula, the same today", "Water", "How much").Types("400")
	no, _ := strconv.Atoi(made)
	on(r, mine("that day", no, "")).Sees("The formula today", "73%").Misses("80%")
	on(r, mine(application.MyFormula, plainFormula, "")).Sees("80%")
	if e := kept(t, m, no); e.Refs[diary.OfRecipe] != plainFormula || e.Facts[diary.Pieces] != "1" || e.Facts["formula"] != "Plain sourdough" {
		t.Errorf("begun as %+v", e)
	}
	on(r, mine(application.MyBake, 1, "")).Tap("Formula").Sees("Which formula?").Tap("Focaccia").Sees("Flour 500", "Water: 75% of the flour.")
	loose := entry(1, application.MyBake, "")
	loose.Lines = []record.Ingredient{{Name: "Flour"}, {Name: "Water", Grams: "300"}}
	on(reads(t, testkit.Wrote(loose), r.At), mine("that day", 1, "")).Sees("What went in", "over 300 g", "One of the flours has no weight yet").Misses("against the flour |")
}

// FR-089: the reader says what counts as flour; a bake and one made again keep it.
func TestWhatCountsAsFlour(t *testing.T) {
	t.Parallel()
	of := entry(1, application.MyFormula, "Bran loaf")
	of.Lines = []record.Ingredient{{Name: "Flour", Grams: "400"}, {Name: "Wheat bran", Grams: "100"}, {Name: "Water", Grams: "300"}, {Name: "Salt"}}
	m := testkit.Wrote(of)
	r := reads(t, m, mine(application.MyFormula, 1, "")).Sees("75%", "1 part has no weight yet").Tap("What counts as flour", "Wheat bran").Sees("60%", "80%")
	r.Tap("Done", "Bake it").Sees("Water: 60% of the flour.").Tap("Bake it again").Sees("Bran loaf, again", "Water: 60% of the flour.").Tap("Bake it again").Misses("again, again")
	on(r, mine("counts as flour", 1, "")).Tap("Flour", "Wheat bran").Sees("No flour is weighed yet")
	on(r, mine(application.MyFormula, 1, "")).Sees("No flour is weighed yet")
}

// FR-089: a formula of many parts is drawn in part, says so and is whole on the page of what counts as flour.
func TestALongFormula(t *testing.T) {
	t.Parallel()
	of := entry(1, application.MyFormula, "Fruit loaf", diary.Pieces, "2").Writing(diary.How, testkit.Typed("Slowly"))
	for i := range 12 {
		of.Lines = append(of.Lines, record.Ingredient{Name: "Flour of the sort number " + strconv.Itoa(i+1), Grams: "100"})
	}
	of.Lines[11] = record.Ingredient{Name: "Water", Grams: "550"}
	m := testkit.Wrote(of)
	r := reads(t, m, mine(application.MyFormula, 1, "")).Sees("12 things", "All 12 parts are drawn under What counts as flour.")
	seen := 0
	r.Tap("What counts as flour")
	for each := r.Leaf().Listing.Wide; r.At.From < r.Leaf().Listing.Rows; r.At.From += each {
		for _, b := range r.Leaf().Tall {
			if c, is := b.(leaves.Choices); is {
				seen += len(c.Of)
			}
		}
	}
	if seen != len(of.Lines) {
		t.Errorf("%d parts can be told to be flour, not %d", seen, len(of.Lines))
	}
	r.At.From = 7
	r.Tap("Water")
	if r.At.From != 7 || !slices.Contains(m.Store.All[0].Marks, "Water") {
		t.Errorf("a tap on the second page goes to %v and marks %q", r.At, m.Store.All[0].Marks)
	}
}

// FR-089: a formula is copied from a recipe held here, which stays as it is; one can be begun from nothing.
func TestAFormulaOfOnesOwn(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote()
	r := reads(t, m, mine("", 0, "")).Tap("A formula").Sees("No formula of yours is written down yet.").Tap("Copy one held here")
	r.Tap(rows(r)[0]).Sees("Begun from")
	copied := m.Store.All[0]
	if from := m.Almanac.Recipes.One(copied.Facts[diary.FromHeld]); from == nil || len(from.Amounts) != len(copied.Lines) {
		t.Fatalf("%+v is no copy", copied)
	}
	on(r, mine("formulas", 0, "")).Sees("begun from ").Tap("New formula").Sees("Add the flour first").Tap("Its name").Types("MINE")
	on(r, mine("formulas", 0, "")).Sees("your own from the start", "MINE")
}

// FR-085: the hours are what was planned beside what it took; a phase nobody timed is named and never 0.
func TestTheHoursOfABake(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote(testkit.SomeWeeks()...)
	r := reads(t, m, mine("hours", thirdPlain, "")).Sees("Planned | 9 h 50 min", "It took, without “cool” | 8 h 55 min", "how long it took is not written down")
	on(r, mine("phase", thirdPlain, "cool"))
	if taps(taps(r, 2, "2"), 3, "75").Offers("Set it") {
		t.Error("75 minutes past the hour are taken")
	}
	taps(r, 3, "5").Tap("Set it").Sees("It took | 11 h")
	if of := kept(t, m, thirdPlain); of.Facts["cool"] != "125" || of.Facts["plan cool"] != "120" {
		t.Errorf("cooling is kept as %q of %q", of.Facts["cool"], of.Facts["plan cool"])
	}
	on(r, mine("phase", thirdPlain, "cool"))
	taps(r, 0, "3").Tap("Leave it as it was").Sees("Planned | 9 h 50 min")
	on(r, mine("phase", thirdPlain, "cool"))
	if taps(taps(r, 0, "0"), 1, "0").Offers("Set it") {
		t.Error("no time at all is taken for a plan")
	}
	on(r, mine("hours", 2, "")).Sees("no plan written down").Misses("Planned |", "It took |")
	on(r, mine("hours", firstPlain, "")).Tap("Plan as in the Laboratory").Sees("Planned")
	on(r, mine("hours", 1, "")).Sees("without 5 of the 6 phases")
	on(r, mine(application.MyBake, thirdPlain, "")).Tap("Bake it again", "Its hours").Sees("Planned | 11 h").Misses("It took |")
	nowhere(t, m, mine("phase", thirdPlain, "rest"))
}

// FR-090, FR-088: bakes side by side; what one lacks is said to be missing and is never filled in.
func TestBakesSideBySide(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote(append(testkit.SomeWeeks(), entry(30, application.MyBake, "Bun"), entry(31, application.MyBake, "Bap"))...)
	r := reads(t, m, mine("side", 0, "3,4,5")).Sees("0.94", "not worked out", "A question mark is a phase that was not timed", "water in the first and the third")
	r.Tap("Choose others").Sees("3 chosen")
	on(r, mine("side", 0, "30,31")).Sees("A few bakes prove little").Misses("Their hours", "not worked out", "question mark")
	on(r, mine("side", 0, "5,30")).Sees("Their hours", "none of it timed")
	on(r, mine(application.MyBake, thirdPlain, "")).Tap("Side by side").Sees("1 chosen")
	nowhere(t, m, mine("side", 0, "5"), mine("side", 0, ""))
	priced := func(no int, loaves string) record.Entry {
		e := entry(no, application.MyBake, "Bun", diary.Pieces, loaves)
		e.Lines = []record.Ingredient{{Name: "Flour", Grams: "500", Price: "2"}, {Name: "Salt", Grams: "10"}}
		return e
	}
	whole := priced(3, "")
	whole.Lines = whole.Lines[:1]
	reads(t, testkit.Wrote(priced(1, "2"), priced(2, "2"), whole), mine("side", 0, "1,2")).Sees("salt in all of them")
	reads(t, testkit.Wrote(priced(1, "2"), priced(2, "2"), whole), mine("side", 0, "1,2,3")).Sees("How many loaves the third made is not written down", "salt in the first and the second")
}

// FR-088: half a kilogram at 1.60 a kilogram adds 0.80; without one of the prices the cost is not worked out.
func TestWhatALoafCost(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote(testkit.SomeWeeks()...)
	r := reads(t, m, mine(application.MyBake, secondPlain, "")).Tap("What it cost").Sees("0.72", "0.94", "One loaf")
	r.Tap("Loaves").Types("2").Sees("0.47")
	on(r, mine(diary.CostView, thirdPlain, "")).Sees("without water", "not worked out")
}

// FR-021: what an entry of another sort or none at all would lead to is no page.
func TestNoSuchPageOfMine(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote(testkit.SomeWeeks()...)
	nowhere(t, m, mine(application.MyBake, 99, ""), mine(application.MyBake, plainFormula, ""), mine("none", thirdPlain, ""), mine("phase", plainFormula, "mix"),
		mine("counts as flour", thirdPlain, ""), mine("mark", wheatStarter, ""), mine("whose feeding", ryeStarter, ""))
}

// FR-085: the pen's words from after the page was drawn are in what a tap on that page keeps.
func TestATapKeepsWhatThePenWrote(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote(testkit.SomeWeeks()...)
	r := reads(t, m, mine(application.MyFormula, plainFormula, ""))
	page := r.Leaf()
	m.Put(page.Pens()[0].Slot, ledger.Stroke(5, 5))
	leafkit.Of(page).Ways["Bake it"].Do()
	if e := kept(t, m, sample+1); len(e.Words[diary.Name].Strokes) == 0 {
		t.Errorf("begun as %+v", e)
	}
	if m.Unwrites(func(string) error { return nil }); m.Keep() {
		t.Error("nothing was there to keep, yet it says something")
	}
}

// sets is a rack of dials set to some steps.
func sets(of ...leaves.Preset) dials.Set {
	out := dials.Set{}
	for _, p := range of {
		out[p.Dial] = p.To
	}
	return out
}

// long is a name that no row holds.
var long = strings.Repeat("Bread of the week ", 4)
