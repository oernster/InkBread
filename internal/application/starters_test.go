package application_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/record"
	"remarkablepro-common/testkit/leafkit"

	"inkbread/internal/application"
	"inkbread/testkit"
)

// drawn are the marks of the drawings of a page, as large as the upright page has room for.
func drawn(r *leafkit.Reader) (out []leaves.Mark) {
	const wide, high = 1500, 500
	for _, b := range r.Leaf().Tall {
		if d, is := b.(leaves.Draw); is {
			out = append(out, d.What(leafkit.Room(wide, high))...)
		}
	}
	return out
}

// words are the words of some marks.
func words(of []leaves.Mark) (out []string) {
	for _, m := range of {
		if w, is := m.(leaves.Text); is {
			out = append(out, w.Words)
		}
	}
	return out
}

// FR-086: a starter is fed with one tap: today, at this hour and with its own water.
func TestAStarterIsFed(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote()
	r := reads(t, m, mine("", 0, "")).Tap("A starter").Sees("No feeding is written down yet.")
	if r.Offers("Feed it now") {
		t.Error("a starter with nothing in it can be fed")
	}
	r.Tap("Its water").Types("80").Tap("Feed it now").Sees("No height is written down yet.").Misses("After the feeding there were")
	r.Tap("Starter kept").Types("20").Tap("Flour").Types("80").Tap("Water").Types("80").Sees("After the feeding there were 180 g")
	if e := kept(t, m, 2); e.Facts["at"] != "12:00" || e.Facts["water"] != "80" || e.Refs["starter"] != 1 || e.Day != testkit.Today {
		t.Errorf("fed as %+v", e)
	}
	r.Tap("Starter kept").Types("0").Misses("After the feeding there were").Tap("Starter").Sees("0 g kept, 80 g flour and 80 g water", "1, latest first")
	on(r, mine("", 0, "")).Tap("New feeding").Sees("fed on")
	on(r, mine(application.MyStarter, 1, "")).Sees("no weights written down", "2, latest first")
	on(r, mine("starters", 0, "")).Sees("fed ").Tap("New starter", "Its name").Types("RYE")
	on(r, mine("starters", 0, "")).Sees("no feeding written down yet", "RYE")
}

// FR-086: what was worked out in the Laboratory goes to the starter fed last; one is begun where there is none.
func TestAFeedingIsKeptWithOneTap(t *testing.T) {
	t.Parallel()
	bench := leaves.At(application.Laboratory, "starter", "")
	puts := sets(leaves.Preset{Dial: "lab.starter", To: 30}, leaves.Preset{Dial: "lab.starter water", To: 50})
	m := testkit.Wrote()
	r := reads(t, m, bench)
	r.Set = puts
	r.Tap("Keep this feeding").Sees("After the feeding there were 150 g with a water of 87.5%.")
	if len(m.Store.All) != 2 || kept(t, m, 2).Facts["water"] != "50" || kept(t, m, 2).Facts["kept"] != "30" {
		t.Errorf("kept are %+v", m.Store.All)
	}
	if on(r, bench).Tap("Keep this feeding"); len(m.Store.All) != 3 {
		t.Errorf("a second starter was begun: %+v", m.Store.All)
	}
	m = testkit.Wrote(testkit.SomeWeeks()...)
	if reads(t, m, bench).Tap("Keep this feeding"); kept(t, m, sample+1).Refs["starter"] != wheatStarter {
		t.Error("the feeding went to another starter than the one fed last")
	}
	only := testkit.Wrote(entry(7, application.MyStarter, "Rye"))
	if reads(t, only, bench).Tap("Keep this feeding"); kept(t, only, 8).Refs["starter"] != 7 {
		t.Error("the only starter was not fed")
	}
}

// FR-086: the heights are those written down: neighbours are joined, a longer stretch is a gap and the scale ends
// close above the highest.
func TestHowFarAStarterRose(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote(testkit.SomeWeeks()...)
	r := reads(t, m, mine(application.MyFeeding, saturday, "")).Sees("2.4 times", "The highest mark, 6 h after the feeding")
	of := drawn(r)
	if says := words(of); !slices.Contains(says, "12") || slices.Contains(says, "15") {
		t.Errorf("the scale of 9.6 cm says %q", says)
	}
	joined, gaps := 0, 0
	for _, one := range of {
		line, is := one.(leaves.Poly)
		switch {
		case !is:
		case line.Fill != nil && line.Fill.Pattern == "up":
			gaps++
		case line.Dash != [2]float64{}:
			joined++
		}
	}
	if joined != 7+1 || gaps != 1+1 { // each with one in the key
		t.Errorf("%d stretches are joined and %d are gaps", joined, gaps)
	}
	on(r, mine(application.MyFeeding, 18, "")).Sees("How many times over it rose is told once")
	low := testkit.Wrote(entry(1, application.MyFeeding, "", "heights", "0 min 5 cm, 60 min 4.8 cm, 10080 min 4.1 cm"))
	low.Store.All[0] = low.Store.All[0].Linked("starter", 9)
	r = reads(t, low, mine(application.MyFeeding, 1, "")).Sees("The highest mark, at the feeding", "its starter is not here any more")
	drawn(r)
}

// FR-086: a height is written down, put right and taken out again; one that cannot be is not taken.
func TestAHeightIsWrittenDown(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote(testkit.SomeWeeks()...)
	heights := func() string { return kept(t, m, wednesday).Facts["heights"] }
	r := reads(t, m, mine(application.MyFeeding, wednesday, "")).Tap("Write a height down")
	if r.Offers("Write it down") || r.Offers("Take it out") {
		t.Error("nothing is offered to be written down")
	}
	taps(taps(r, 0, "2"), 1, "30")
	if taps(r, 2, "0").Offers("Write it down") || taps(r, 2, "101").Offers("Write it down") {
		t.Error("a height of nothing or of over a metre is taken")
	}
	taps(r, 2, "5.5").Tap("Write it down")
	r.Tap("Write a height down")
	taps(taps(r, 0, "0"), 2, "4.2").Tap("Write it down")
	if got := heights(); got != "0 min 4.2 cm, 150 min 5.5 cm" {
		t.Errorf("kept is %q", got)
	}
	on(r, mine("mark", wednesday, "150"))
	taps(r, 2, "6").Tap("Write it down")
	on(r, mine("mark", wednesday, "0")).Tap("Take it out")
	if got := heights(); got != "150 min 6 cm" {
		t.Errorf("put right it is %q", got)
	}
	if on(r, mine("mark", wednesday, "7")).Offers("Take it out") {
		t.Error("what is not there can be taken out")
	}
}

// FR-086: the hour of a feeding is one of the day or none.
func TestTheHourOfAFeeding(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote(testkit.SomeWeeks()...)
	r := reads(t, m, mine(application.MyFeeding, saturday, "")).Tap("At")
	if taps(r, 0, "24").Offers("Set it") || taps(taps(r, 0, "5"), 1, "3.5").Offers("Set it") {
		t.Error("an hour that no clock has is taken")
	}
	taps(taps(r, 0, "7"), 1, "5").Tap("Set it").Sees("07:05").Tap("At")
	taps(taps(r, 0, ""), 1, "").Tap("Set it").Misses("07:05")
	if at := kept(t, m, saturday).Facts["at"]; at != "" {
		t.Errorf("the hour taken back is %q", at)
	}
}

// FR-086: a feeding can be given to another starter; one whose starter was deleted stays and is found.
func TestWhoseFeeding(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote(testkit.SomeWeeks()...)
	r := reads(t, m, mine(application.MyFeeding, sundayRye, ""))
	if page := r.Leaf(); page.Arrows || page.Before.Does() {
		t.Error("the only feeding of a starter has neighbours")
	}
	for _, b := range r.Tap("Another starter").Sees("to that starter").Leaf().Tall {
		if of, is := b.(leaves.Entries); is {
			if len(of.Rows[1].Name.Strokes) == 0 {
				t.Error("the name written by hand is not shown")
			}
			r.Do(of.Rows[1].Act)
		}
	}
	if page := r.Leaf(); kept(t, m, sundayRye).Refs["starter"] != wheatStarter || !page.Before.Does() || page.After.Does() {
		t.Errorf("it is now of %v", kept(t, m, sundayRye).Refs)
	}
	on(r, mine(application.MyStarter, wheatStarter, "")).Tap("Delete", "Yes, delete it")
	on(r, mine("starters", 0, "")).Sees("5 feedings of a starter that is gone").Tap("5 feedings of a starter that is gone").Sees("Whose is it?").Tap("Choose its starter", "The rye one").Sees("The rye one")
	on(r, mine("", 0, "")).Tap("New feeding").Sees("The rye one")
	alone := testkit.Wrote(entry(1, application.MyFeeding, "", "kept", "20"))
	if r := reads(t, alone, mine(application.MyFeeding, 1, "")); r.Offers("Choose its starter") {
		t.Error("there is no starter to choose")
	}
	if reads(t, alone, mine("", 0, "")).Offers("New feeding") {
		t.Error("there is no starter to feed")
	}
}

// FR-086: a flour is read back as it was written; the reader's flours stand in one line by their protein.
func TestAFlourOfOnesOwn(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote(testkit.SomeWeeks()...)
	r := reads(t, m, mine("flours", 0, "")).Sees("12.6%", "rye").Tap("Strong white").Sees("Second Sunday", "as their bags say")
	if says := words(drawn(r)); !slices.Contains(says, "Strong white") || !slices.Contains(says, "White spelt") {
		t.Errorf("on the line stand %q", says)
	}
	r.Tap("Mix it with another").Sees("Mix two flours")
	on(r, mine("flours", 0, "")).Tap("New flour").Sees("no place on the line").Misses("Baked with it")
	if r.Offers("Mix it with another") {
		t.Error("a flour without its protein can be mixed")
	}
	r.Tap("Its name").Types("OAT").Tap("Grain", "oats", "Done", "Protein").Types("11.5").Sees("OAT", "oats", "11.5%")
	on(r, mine(application.MyBake, 1, "")).Tap("Flour", "OAT").Sees("OAT")
	on(r, mine(application.MyFlour, sample+1, "")).Sees("Baked with it")
}

// FR-086: names of any length and many of them on one place leave the page whole: a long one is cut short, two
// bakes of one name are told apart by their day and a name without room keeps its mark.
func TestManyFloursWithLongNames(t *testing.T) {
	t.Parallel()
	var all []record.Entry
	for i := range 12 {
		all = append(all, entry(i+1, application.MyFlour, long, "protein", "12"))
	}
	all = append(all, entry(20, application.MyBake, "Bun", "flour", long), entry(21, application.MyBake, "Bun", "flour", long))
	m := testkit.Wrote(all...)
	r := reads(t, m, mine(application.MyFlour, 1, "")).Sees("That of ")
	names, dots := 0, 0
	for _, one := range drawn(r) {
		switch one := one.(type) {
		case leaves.Text:
			if one.Cut {
				names++
			}
		case leaves.Poly:
			if one.Fill != nil && one.Fill.Hue == leaves.Orange {
				dots++
			}
		}
	}
	if names == 0 || names >= 12 || dots < 11 {
		t.Errorf("%d names and %d marks stand on the line", names, dots)
	}
	short := strings.TrimSpace(long[:29]) + "..."
	if on(r, mine("flours", 0, "")).Sees(short); slices.Contains(rows(r), long) {
		t.Error("a list has the whole of a long name")
	}
}

// FR-086: two flours whose long names begin alike are never taken for one another: a bake keeps the whole name.
func TestAFlourKeepsItsWholeName(t *testing.T) {
	t.Parallel()
	const alike = "stoneground wholemeal from the old mill, "
	m := testkit.Wrote(entry(1, application.MyFlour, alike+"spring"), entry(2, application.MyFlour, alike+"autumn"), entry(3, application.MyBake, "loaf"))
	r := reads(t, m, mine(application.MyBake, 3, "")).Tap("Flour", capital(alike)+"autumn")
	if got := kept(t, m, 3).Facts["flour"]; got != capital(alike)+"autumn" {
		t.Errorf("the bake keeps %q", got)
	}
	on(r, mine(application.MyFlour, 1, "")).Misses("Baked with it")
	on(r, mine(application.MyFlour, 2, "")).Sees("Baked with it")
}

// capital is some words begun with a large letter.
func capital(s string) string { return strings.ToUpper(s[:1]) + s[1:] }

// FR-087: a copy has every entry with its tables and never the pages under Notes; brought in again it adds nothing.
func TestACopyOutAndIn(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote(testkit.SomeWeeks()...)
	r := reads(t, m, mine("", 0, "")).Tap("A copy").Sees("bakes.csv", "formulas.csv", "starters.csv", "feedings.csv", "flours.csv", "Notes").Tap("Write a copy").Sees("19 entries")
	for _, table := range m.Copies.Tables {
		if len(table.Rows) == 0 {
			t.Errorf("%s is empty", table.File)
		}
	}
	r.Tap("Bring a copy in").Sees("Nothing in it is new")
	empty := testkit.Wrote()
	empty.Copies.Kept = m.Copies.Kept
	reads(t, empty, mine("", 0, "")).Tap("Bring a copy in", "Add the new ones").Sees("5, latest first")
	if len(empty.Store.All) != sample {
		t.Fatalf("%d entries came in", len(empty.Store.All))
	}
	for i, e := range empty.Store.All {
		if e.Sort == application.MyFeeding && kept(t, empty, e.Refs["starter"]).Sort != application.MyStarter {
			t.Errorf("entry %d of the copy lost its starter: %v", i, e.Refs)
		}
	}
	m.Copies.Bad = &diary.Broken{File: diary.EntriesFile, Where: "line 187", Wanted: "the rest of an entry"}
	reads(t, m, mine("", 0, "")).Tap("A copy", "Bring a copy in").Sees("This copy is not whole", "line 187", "Nothing was added")
}

// FR-087: deleting asks first and says what goes; No leaves all as it was.
func TestDeletingABake(t *testing.T) {
	t.Parallel()
	m := testkit.Wrote(testkit.SomeWeeks()...)
	r := reads(t, m, mine(application.MyBake, secondPlain, "")).Tap("Delete").Sees("Second Sunday", "cannot be brought back").Tap("No, keep it").Sees("My bake")
	if len(m.Store.All) != sample {
		t.Error("No deleted something")
	}
	r.Tap("Delete", "Yes, delete it").Sees("4, latest first").Misses("Second Sunday")
	nowhere(t, m, mine(application.MyBake, secondPlain, ""))
}
