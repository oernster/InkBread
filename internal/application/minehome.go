package application

import (
	"slices"
	"strings"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/record"
)

// byRating has the best of the bakes first on the page My bread opens on.
const byRating = "rating"

// neverCalls is why there is no reminder, which stands where a reader would look for one.
const neverCalls = "InkBread does not run while it is closed, so it cannot remind you to feed or to bake."

// bakes is the page My bread opens on: the bakes with the way to all else (FR-085).
func (b *Book) bakes(at leaves.Link) leaves.Leaf {
	const each, most, ratio, low, wideLow = 6, 180, 1.9, 92, 110
	begin := b.begins("New bake", MyBake)
	if b.mine.Empty() {
		return b.mine.First(back(Laboratory), []leaves.Item{
			{Name: "A bake", Under: "what you made, its hours and how it came out", Act: begin.Act},
			{Name: "A formula", Under: "a copy of a recipe held here or one of your own", Act: leaves.To(b.mine.Link(formulasView, 0, ""))},
			{Name: "A starter", Under: "its feedings and how far each made it rise", Act: b.mine.Beginning(MyStarter)},
			{Name: "A flour", Under: "the figures printed on its bag", Act: b.mine.Beginning(MyFlour)},
		}, begin, b.mine.Bringing())
	}
	all, order, foot := b.mine.All(MyBake), "latest first", []leaves.Button{begin}
	if of, has := b.lastFed(); has {
		foot = append(foot, b.feeds("New feeding", of, record.Entry{}))
	}
	switch {
	case at.With == byRating:
		all, order = diary.ByRating(all), "best first"
		foot = append(foot, b.goes("Sort by day", "", 0, ""))
	case len(all) > 1:
		foot = append(foot, b.goes("Sort by rating", "", 0, byRating))
	}
	out := b.mine.Leaf(subjects[Mine-1], "", back(Laboratory), foot...)
	out.Listing = leaves.Listing{Rows: len(all), Wide: each, Tall: each}
	part := leaves.PartOf(len(all), each, at.From)
	list := []leaves.Block{bar("Bakes", ""), says("No bake is written down yet.")}
	if len(all) > 0 {
		list = []leaves.Block{bar("Bakes", figure(len(all))+", "+order), leaves.Entries{Rows: b.mine.Kept(all[part.From:part.To], cameOut, b.mine.Opens), Most: most}}
	}
	if b.mine.Lost() {
		list = append([]leaves.Block{diary.Loud(diary.NotRead)}, list...)
	}
	more, title := b.moreOfMine(len(all)), bar("More of yours", "")
	half := (len(more) + 1) / 2
	out.Wide = []leaves.Column{{Share: ratio, Blocks: list}, {Share: 1, Blocks: []leaves.Block{title, leaves.Items{Rows: more, Low: wideLow, Most: most}, leaves.Note{Words: neverCalls}}}}
	out.Tall = flat(list, []leaves.Block{title, pair(1, []leaves.Block{leaves.Items{Rows: more[:half], Low: low}}, []leaves.Block{leaves.Items{Rows: more[half:], Low: low}}), leaves.Note{Words: neverCalls}})
	return out
}

// moreOfMine are the ways on from the bakes, those that lead somewhere.
func (b *Book) moreOfMine(bakes int) []leaves.Item {
	so := func(sort, what string) string {
		if n := len(b.mine.All(sort)); n > 0 {
			return figure(n) + " " + what
		}
		return "none yet"
	}
	out := []leaves.Item{
		{Name: "My formulas", Under: so(MyFormula, "of your own"), Act: leaves.To(b.mine.Link(formulasView, 0, ""))},
		{Name: "My starters", Under: so(MyStarter, "in the kitchen"), Act: leaves.To(b.mine.Link(startersView, 0, ""))},
		{Name: "My flours", Under: so(MyFlour, "with their figures"), Act: leaves.To(b.mine.Link(floursOfMine, 0, ""))},
	}
	if bakes > 1 {
		out = append(out, leaves.Item{Name: "Side by side", Under: "two or three bakes", Act: leaves.To(b.mine.Picking(MyBake, ""))})
	}
	return append(out, leaves.Item{Name: "A copy", Under: "out to files or in from them", Act: leaves.To(b.mine.Link(diary.CopyView, 0, ""))})
}

// How many letters of a name the reader gave go on a button or a row, where there is no room for one of any length.
const (
	longName = 44
	listName = 32
)

// clipped is some words with what is over so many letters left out behind three points.
func clipped(s string, most int) string {
	const more = "..."
	of := []rune(s)
	if len(of) <= most {
		return s
	}
	return strings.TrimSpace(string(of[:most-len(more)])) + more
}

// inList is what an entry is called on a row or a button of its own.
func (b *Book) inList(e record.Entry) string { return clipped(capital(b.mine.Called(e)), listName) }

// headed is what an entry is called on a row of a list: as it was written, by hand or by keys.
func (b *Book) headed(e record.Entry) ink.Words {
	of := b.mine.Listed(e)
	of.Typed = clipped(of.Typed, listName)
	return of
}

// credited is what stands small under a page of an entry: which one it is and that it stays here.
func (b *Book) credited(e record.Entry) string {
	name := b.mine.Dated(e)
	if typed := b.mine.NameOf(e).Typed; typed != "" {
		name = clipped(typed, listName) + ", " + record.Said(e)
	}
	return name + ". " + diary.Stays
}

// ownList is a list of the reader's own of one sort: a row for each with what is good to know beside it.
func (b *Book) ownList(title, right string, all []record.Entry, from int, row func(record.Entry) leaves.Kept, none string, tell []string, foot ...leaves.Button) leaves.Leaf {
	const each, low, most, ratio = 6, 110, 170, 1.4
	out := b.mine.Leaf(title, "", leaves.Button{}, foot...)
	out.Listing = leaves.Listing{Rows: len(all), Wide: each, Tall: each}
	left := []leaves.Block{bar(title, ""), says(none)}
	if len(all) > 0 {
		part := leaves.PartOf(len(all), each, from)
		rows := leaves.Entries{Low: low, Most: most}
		for _, e := range all[part.From:part.To] {
			rows.Rows = append(rows.Rows, row(e))
		}
		left = []leaves.Block{bar(title, right), rows}
	}
	good := []leaves.Block{bar("Good to know", "")}
	for _, t := range tell {
		good = append(good, says(t))
	}
	return diary.TwoAcross(out, ratio, left, good)
}

// formulas is the list of the reader's own (FR-085).
func (b *Book) formulas(from int) leaves.Leaf {
	return b.ownList("My formulas", "how much each makes", b.mine.All(MyFormula), from, func(e record.Entry) leaves.Kept {
		return leaves.Kept{Name: b.headed(e), Under: b.begunFrom(e), End: makes(e), Act: b.mine.Opens(e)}
	}, "No formula of yours is written down yet.", []string{
		"A copy of a recipe held here is yours to change; the one held here stays as it is.", "A bake keeps the formula as it was on the day.",
		"Each part is worked out against the flour, which is 100%.", "One printed in cups is copied in cups. Weigh yours and write the grams in.",
	}, b.begins("New formula", MyFormula), b.mine.Copying())
}

// begunFrom says where a formula is from.
func (b *Book) begunFrom(e record.Entry) string {
	if r := b.Almanac.Recipes.One(e.Facts[diary.FromHeld]); r != nil {
		return "begun from " + r.Name
	}
	return "your own from the start"
}

// makes is the dough of a formula; empty where none of it is weighed.
func makes(e record.Entry) string {
	all := e.Weight()
	switch {
	case len(all.Missing) == len(e.Lines):
		return ""
	case !all.Whole():
		return "over " + diary.Grams(all.Sum)
	}
	return diary.Grams(all.Sum)
}

// starters is the list of them, each with its last feeding. Feedings whose starter was deleted are named.
func (b *Book) starters(from int) leaves.Leaf {
	out := b.ownList("My starters", "", b.mine.All(MyStarter), from, func(e record.Entry) leaves.Kept {
		under := "no feeding written down yet"
		if fed := b.feedingsOf(e.No); len(fed) > 0 {
			under = "fed " + whenFed(fed[0])
		}
		return leaves.Kept{Name: b.headed(e), Under: under, Act: b.mine.Opens(e)}
	}, "No starter of yours is written down yet.", []string{neverCalls, "A feeding worked out in the Laboratory goes to a starter here with one tap."},
		b.begins("New starter", MyStarter), way("Work out a feeding", Laboratory, starterView, ""))
	if strays := b.strays(); len(strays) > 0 {
		row := leaves.Items{Rows: []leaves.Item{{Name: count(len(strays), "feeding") + " of a starter that is gone", Under: "the latest opens", Act: b.mine.Opens(strays[0])}}}
		out.Tall = append(out.Tall, row)
		last := len(out.Wide) - 1
		out.Wide[last].Blocks = append(slices.Clone(out.Wide[last].Blocks), row)
	}
	return out
}

// myFlours is the list of the reader's flours.
func (b *Book) myFlours(from int) leaves.Leaf {
	protein, _ := b.mine.SortOf(MyFlour).Field(proteinOf)
	return b.ownList("My flours", "protein", b.mine.All(MyFlour), from, func(e record.Entry) leaves.Kept {
		return leaves.Kept{Name: b.headed(e), Under: e.Facts[grainOf], End: protein.Of(e).Typed, Act: b.mine.Opens(e)}
	}, "No flour of yours is written down yet.", []string{
		"Copy the figures from the bag as they are printed. A type means something else from one country to the next.",
		"What the figures do to a dough is under Flour's strength.",
	}, b.begins("New flour", MyFlour), way("Flour's strength", Dough, strengthView, ""))
}
