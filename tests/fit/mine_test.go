package fit

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/record"
	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/testkit/leafkit"
	"remarkablepro-common/testkit/leafkit/ledger"
	"remarkablepro-common/ui/leaf"
	"remarkablepro-common/ui/screens"

	"inkbread/internal/application"
	"inkbread/internal/ui/shot"
	"inkbread/testkit"
)

// longest is more than any line holds: what a reader types may be of any length.
var longest = ink.Words{Typed: strings.TrimSpace(strings.Repeat("WIDE WORDS ", 9))}

// The numbers of the wordy entries begin at these.
const (
	wordyBake = 1000 * (iota + 1)
	wordyFormula
	wordyStarter
	wordyFeeding
	wordyFlour
)

// filled is an entry of a sort with the words given in its boxes and with its facts, given as pairs.
func filled(no int, sort string, boxes []string, facts ...string) record.Entry {
	e := record.Entry{No: no, Sort: sort, Day: testkit.Today}
	for _, box := range boxes {
		e = e.Writing(box, longest)
	}
	for i := 0; i < len(facts); i += 2 {
		e = e.With(facts[i], facts[i+1])
	}
	return e
}

// jar is one looked at so many times, every so many minutes.
func jar(times, every int) string {
	of := make([]string, times)
	for i := range of {
		of[i] = fmt.Sprintf("%d min %d.5 cm", i*every, 10+i%80)
	}
	return strings.Join(of, ", ")
}

// wordy are entries in which everything is as long as it gets: names that no line holds, every fact with its widest
// figure, many ingredients, jars looked at often, seldom and late and more starters and flours than a page has.
func wordy(each int) (all []record.Entry) {
	const lines, long, days = 13, "10080", 7 * 24 * 60
	jars := []string{"", "0 min 100 cm", "90 min 99.5 cm", jar(60, 25), jar(3, 150), jar(2, days), "0 min 0.1 cm, 5 min 0.2 cm", jar(4, 125)}
	name := []string{diary.Name}
	for i := range each {
		formula := filled(wordyFormula+i, application.MyFormula, []string{diary.Name, diary.How}, diary.Pieces, "10000")
		if i == 1 {
			formula = formula.With(diary.FromHeld, "wb-4658422")
		}
		for k := range lines {
			kind := []string{"FLOUR ", "WATER ", "STARTER ", "SALT ", ""}[k%5]
			formula = formula.Holding(k, record.Ingredient{Name: kind + longest.Typed + strconv.Itoa(k), Grams: "99999.9", Price: "9999.99"})
		}
		if i == 2 {
			formula.Lines[4].Grams, formula.Lines[5].Price = "", ""
		}
		formula = formula.Marked(formula.Lines[3].Name)
		made := filled(wordyBake+i, application.MyBake, []string{diary.Name, "came", "next", "crust words", "crumb words", "flavour words"},
			"formula", longest.Typed, "flour", longest.Typed, "dough", "49.5", "room", "49.5", "in", "99999.9", "out", "88888.8", "crust", "5", "crumb", "5", "flavour", "5", diary.Pieces, "10000").Rated(5)
		for k, phase := range []string{"mix", "bulk", "shape", "proof", "bake", "cool"} {
			if made = made.With("plan "+phase, long); k != i {
				made = made.With(phase, long)
			}
		}
		made.Lines, made.Marks = formula.Lines, formula.Marks
		all = append(all, formula, made.Linked(diary.OfRecipe, formula.No))
	}
	for i := range jars {
		all = append(all,
			filled(wordyStarter+i, application.MyStarter, name, "begun", "2026-12-26", "fed with", longest.Typed, "water", "499.5", "kept at", longest.Typed),
			filled(wordyFeeding+i, application.MyFeeding, nil, "at", "23:59", "kept", "9999.9", "water", "499.5", "flour", "9999.9", "wet", "9999.9", "room", "49.5", "heights", jars[i%len(jars)]).Linked("starter", wordyStarter),
			filled(wordyFlour+i, application.MyFlour, []string{diary.Name, "behaves"}, "grain", "buckwheat", "type", longest.Typed, "protein", strconv.Itoa(12*i+i%2)+".5", "ash", "99.9", "ground", "at home"))
	}
	// The most parts that the upright page lists, with all that may stand under them.
	five := record.Entry{No: wordyFormula + each, Sort: application.MyFormula, Day: testkit.Today}.With(diary.FromHeld, "wb-4658422")
	for _, part := range []string{"Country grain wholemeal flour", "Strong white flour", "Finely-ground cornmeal", "Water", "Starter"} {
		five.Lines = append(five.Lines, record.Ingredient{Name: part, Grams: "120"})
	}
	return append(all, five, filled(wordyFeeding+len(jars), application.MyFeeding, nil, "heights", jar(9, 60)).Linked("starter", 9999))
}

// copies are those of two days, the latest with entries that are new and one that is here with other words.
func copies(of []record.Entry) map[string][]record.Entry {
	other := of[len(of)-1]
	other.Rating = 1
	return map[string][]record.Entry{"2026-12-20": nil, "2026-12-24": append(of[:len(of)-1:len(of)-1], other, record.Entry{No: 9000, Sort: application.MyBake, Day: testkit.Today})}
}

// others leaves out the pages of bakes side by side that are others over again: those of any but the first three.
func others(at leaves.Link) bool {
	if at.With == "" || at.View != diary.PickView && at.View != "side" {
		return false
	}
	return slices.ContainsFunc(strings.Split(at.With, ","), func(no string) bool {
		return !slices.Contains([]string{"3", "4", "5", "1000", "1001", "1002"}, no)
	})
}

// only leaves out whatever the pages looked at lead to.
func only(leaves.Link) bool { return true }

// goes through My bread alone, from its own first page and from some further ones.
func goes(t *testing.T, name string, m *testkit.Mine, without func(leaves.Link) bool, further ...leaves.Link) {
	t.Run(name, func(t *testing.T) {
		leafkit.Crawl{Book: reached{m, further}, Name: application.Name, Motto: application.Motto, Kinds: []string{diary.Yours}, Least: 1 + len(further), Only: application.Mine, Leaves: without}.Everywhere(t)
	})
}

// reached is the app with pages that only an act leads to among those to look at.
type reached struct {
	*testkit.Mine
	further []leaves.Link
}

func (r reached) Entries(of leaves.Subject) []leaves.Entry {
	out := r.Mine.Entries(of)
	if of == application.Mine {
		for _, to := range r.further {
			out = append(out, leaves.Entry{Name: to.View, Link: to})
		}
	}
	return out
}

// FR-085 to FR-090, NFR-LEGIBLE-001: every page of the reader's own in both layouts, over nothing, over the entries of
// the pictures and over some in which everything is as long as it gets.
func TestEveryPageOfMineFits(t *testing.T) {
	for name, all := range map[string][]record.Entry{"empty": nil, "of some weeks": shot.Entries(), "wordy": wordy(3)} {
		m := testkit.Wrote(all...)
		if len(all) > 0 {
			m.Copies.Kept = copies(all)
		}
		goes(t, name, m, others)
	}
}

// FR-089: a copy of every recipe held here with a bake by it holds its words.
func TestEveryCopyOfAHeldRecipeFits(t *testing.T) {
	m := testkit.Wrote()
	r := &leafkit.Reader{TB: t, Book: m, At: leaves.At(application.Mine, diary.HeldView, "")}
	var makes []leaves.Act
	for rows := r.Leaf().Listing.Rows; r.At.From < rows; r.At.From += r.Leaf().Listing.Wide {
		for _, c := range r.Leaf().Wide {
			for _, b := range c.Blocks {
				if of, is := b.(leaves.Items); is {
					for _, row := range of.Rows {
						makes = append(makes, row.Act)
					}
				}
			}
		}
	}
	var further []leaves.Link
	for _, act := range makes {
		copied := act.Do()
		r.At = copied
		made := r.Tap("Bake it").At
		further = append(further, copied, leaves.At(application.Mine, "that day", made.ID), leaves.At(application.Mine, "counts as flour", copied.ID))
	}
	if len(makes) == 0 {
		t.Fatal("there is no recipe to copy")
	}
	goes(t, "copied", m, only, further...)
}

// FR-087, FR-088: the pages that stand only while something is under way.
func TestThePagesUnderWayFit(t *testing.T) {
	all := wordy(2)
	open := func() (*testkit.Mine, *leafkit.Reader) {
		m := testkit.Wrote(all...)
		return m, &leafkit.Reader{TB: t, Book: m, At: leaves.At(application.Mine, "", "")}
	}
	bad := diary.Broken{File: longest.Typed[:60] + ".csv", Where: "line 1001", Found: strings.Repeat("9", 30) + "...", Wanted: "an entry with a number"}
	for name, broken := range map[string]*diary.Broken{"a copy": nil, "a broken copy": &bad} {
		m, r := open()
		m.Copies.Kept, m.Copies.Bad = copies(m.Store.All), broken
		goes(t, name, m, only, r.Tap("A copy", "Bring a copy in").At)
	}
	m, r := open()
	m.Store.Err = ledger.ErrFull
	r.At = leaves.At(application.Mine, "came out", strconv.Itoa(wordyBake))
	r.Rates(2)
	atlaskit.Over(t, 1, func(f atlaskit.Fit, l surface.Layout, _ int) {
		d := leafkit.Desk(m, &commonkit.Kept[dials.Set]{})
		d.Do(leaves.To(r.At))
		drawn := leaf.Shown(d, leaf.New(l, f.Fonts, screens.About{}, application.Motto, leafkit.Grey), "").Drawn
		f.Boxes("not saved", drawn)
		f.Fits("not saved", drawn)
	})
}
