package application

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/record"

	"inkbread/internal/domain/dough"
)

// gramsUnit is the unit as the shared diary puts it after a figure.
const gramsUnit = " g"

// looksLikeFlour says that a part counts as flour by its name alone.
func looksLikeFlour(name string) bool { return partFill(name) == flourFill }

// isFlour says that a part of a formula counts as flour: by its name unless the reader said otherwise, which
// its entry marks.
func isFlour(e record.Entry, name string) bool {
	return looksLikeFlour(name) != slices.Contains(e.Marks, name)
}

// against are the parts of a formula in percent of its flour, those with a weight; why not where that cannot
// be told.
func against(e record.Entry) (out []weighing, why string) {
	parts := make([]dough.Portion, len(e.Lines))
	for i, l := range e.Lines {
		g, known := record.Known(l.Grams)
		parts[i] = dough.Portion{Grams: g, Weighed: known, Flour: isFlour(e, l.Name)}
	}
	percents, err := dough.Percents(parts)
	switch {
	case errors.Is(err, dough.ErrUnweighed):
		return nil, "One of the flours has no weight yet, so no share of the flour can be told."
	case err != nil:
		return nil, "No flour is weighed yet for the parts to be a share of."
	}
	for i, l := range e.Lines {
		if parts[i].Weighed {
			fill := partFill(l.Name)
			if parts[i].Flour {
				fill = flourFill
			}
			out = append(out, weighing{plainly(l.Name), parts[i].Grams, percents[i], fill})
		}
	}
	return out, ""
}

// wet is the water of a formula in percent of its flour; empty where that is not known. Only what is called
// water counts: milk and a starter are parts of their own.
func wet(e record.Entry) string {
	parts, why := against(e)
	sum, has := 0.0, false
	for _, p := range parts {
		if strings.Contains(strings.ToLower(p.name), "water") {
			sum, has = sum+p.percent, true
		}
	}
	if why != "" || !has {
		return ""
	}
	return percentSaid(sum)
}

// inShort is a formula in a sentence. Its unit is said once, before all: a line may end between a figure and its unit.
func inShort(e record.Entry) string {
	out := diary.SaysLines(e)
	if strings.Contains(out, gramsUnit) {
		out = "In grams: " + strings.ReplaceAll(strings.ReplaceAll(out, gramsUnit+",", ","), gramsUnit+".", ".")
	}
	if of := wet(e); of != "" {
		out += " Water: " + of + " of the flour."
	}
	return out
}

// sharesOf are the parts of a formula from one line up to another, drawn beside the flour; else why they cannot be.
// They have the scale of all of them.
func (b *Book) sharesOf(e record.Entry, from, to int) []leaves.Block {
	const left, most, right = 360, 140, "the flour is 100%"
	const low, lowTwo, long = 54, 70, 20 // a name of more letters may take two lines
	head := bar("Baker's percentages", right)
	parts, why := against(e)
	if why != "" {
		if len(e.Lines) == 0 {
			why = "Add the flour first, then all else. Each part is worked out against the flour."
		}
		return []leaves.Block{head, says(why)}
	}
	var shown []weighing
	row, weighed := low, 0
	for i, l := range e.Lines {
		if _, known := record.Known(l.Grams); !known {
			continue
		}
		if p := parts[weighed]; i >= from && i < to {
			shown = append(shown, p)
			if utf8.RuneCountInString(p.name) > long {
				row = lowTwo
			}
		}
		weighed++
	}
	out := []leaves.Block{head}
	if len(shown) > 0 {
		out = append(out, leaves.Draw{What: percents(shown, left, largest(parts)), Low: row * len(shown), Most: most * len(shown), Weight: 1})
	}
	if bare := len(e.Lines) - len(parts); bare > 0 {
		out = append(out, says(diary.Count(bare, "part has", "parts have")+" no weight yet and no bar."))
	}
	if slices.ContainsFunc(parts, func(p weighing) bool {
		return p.fill == yeastFill && strings.Contains(strings.ToLower(p.name), "starter")
	}) {
		out = append(out, says("The starter is a part of its own: the flour and the water in it are not counted with the others."))
	}
	return out
}

// formula is the page of one of the reader's own (FR-085): its parts, each worked out against the flour.
func (b *Book) formula(e record.Entry) leaves.Leaf {
	const wide, low, most = 7, 68, 96
	tall := 5                     // how many parts each layout has room for
	drawn := func(room int) int { // how many bars there are: of more than there is room for only the first
		const first = 3
		if len(e.Lines) > room {
			return first
		}
		return room
	}
	name, lines := b.boxOf(e, diary.Name, oneLine), func(room int) leaves.Block {
		rows := b.mine.Ingredients(e)
		if len(rows) > room {
			rows = []leaves.Asked{{Label: "What goes in", Value: diary.Count(len(rows), "thing", "things"), Act: leaves.To(b.mine.Link(diary.LinesView, e.No, ""))}}
		}
		return leaves.Lines{Title: "Tap a line to change it", Rows: append(rows, b.asks(e, diary.Pieces)...), Low: low, Most: most}
	}
	foot, see := []leaves.Button{b.mine.Adding(e)}, []leaves.Button{}
	if len(e.Lines) > 0 {
		foot = append(foot, b.bakesBy(e))
		see = append(see, b.goes("What counts as flour", countsView, e.No, ""), b.goes("What it costs", diary.CostView, e.No, ""), b.goes("More or less of it", diary.ScaleView, e.No, "0"))
	}
	bars := func(room int) []leaves.Block {
		out := b.sharesOf(e, 0, drawn(room))
		if more := len(e.Lines) - room; more > 0 {
			out = append(out, says("All "+figure(len(e.Lines))+" parts are drawn under What counts as flour."))
		}
		return out
	}
	right := []leaves.Block{b.boxOf(e, diary.How, twoLines)}
	if r := b.Almanac.Recipes.One(e.Facts[diary.FromHeld]); r != nil {
		tall-- // for one more row of buttons
		see = append(see, way("Begun from "+clipped(r.Name, listName), Workshop, recipeView, r.ID))
	}
	if len(see) > 0 {
		right = append(right, leaves.See{Ways: see})
	}
	out := b.mine.Of(e, b.mine.SortOf(MyFormula).Title, append(foot, b.mine.Deleting(e)...)...)
	all := diary.InAll(e)
	out.Wide = []leaves.Column{{Share: 1, Blocks: flat([]leaves.Block{name, lines(wide)}, all)}, {Share: 1, Blocks: flat(bars(wide), right)}}
	top := name
	if len(all) > 0 {
		top = pair(1, []leaves.Block{name}, all)
	}
	out.Tall = flat([]leaves.Block{top, lines(tall)}, bars(tall), right)
	return out
}

// taking is a bake with a formula as it is today; it stays so whatever the formula becomes.
func (b *Book) taking(bake, of record.Entry) record.Entry {
	bake.Lines, bake.Marks = slices.Clone(of.Lines), slices.Clone(of.Marks)
	return bake.With(formulaOf, b.mine.Called(of)).With(diary.Pieces, of.Facts[diary.Pieces]).Linked(itsFormula, of.No)
}

// bakesBy begins a bake by a formula, with what the pen wrote since the page was drawn.
func (b *Book) bakesBy(e record.Entry) leaves.Button {
	return leaves.Button{Label: "Bake it", Act: leaves.Write(func() leaves.Link {
		of, _ := b.mine.Numbered(e.No)
		return b.mine.Page(b.mine.Add(b.taking(record.Entry{Sort: MyBake}, of).Writing(diary.Name, of.Words[diary.Name])))
	})}
}

// countsAs is the page that says which parts of a formula count as flour. Of a long one it is so many parts at a time.
func (b *Book) countsAs(e record.Entry, from int) leaves.Leaf {
	const each, across, low, most, ratio = 7, 2, 84, 150, 1.1
	const long = 22 // more letters do not go on half a column
	part := leaves.PartOf(len(e.Lines), each, from)
	of := leaves.Choices{Across: across, Low: low, Most: most}
	here := b.mine.Link(countsView, e.No, "")
	here.From = part.From
	for _, l := range e.Lines[part.From:part.To] {
		label := clipped(plainly(l.Name), longName)
		if utf8.RuneCountInString(label) > long {
			of.Across = 1
		}
		of.Of = append(of.Of, leaves.Button{Label: label, On: isFlour(e, l.Name), Act: leaves.Write(func() leaves.Link {
			now, _ := b.mine.Numbered(e.No)
			return b.mine.Change(now.Marked(l.Name), here)
		})})
	}
	out := b.mine.Leaf("What counts as flour", clipped(b.mine.Called(e), listName)+". "+diary.Stays, leaves.Button{}, b.goes("Done", MyFormula, e.No, ""))
	left := []leaves.Block{bar("Black counts as flour", "tap to change"), of, says("InkBread goes by the names at first. Bran, cocoa or ground nuts may count or not: that is yours to say. All that counts is 100% together.")}
	out.Listing = leaves.Listing{Rows: len(e.Lines), Wide: each, Tall: each}
	return diary.TwoAcross(out, ratio, left, b.sharesOf(e, part.From, part.To))
}

// whichFormula is the page a bake takes its formula on.
func (b *Book) whichFormula(e record.Entry, from int) leaves.Leaf {
	out := b.ownList("Which formula?", "how much each makes", b.mine.All(MyFormula), from, func(f record.Entry) leaves.Kept {
		return leaves.Kept{Name: b.headed(f), Under: b.begunFrom(f), End: makes(f), Act: leaves.Write(func() leaves.Link {
			now, _ := b.mine.Numbered(e.No)
			return b.mine.Change(b.taking(now, f), b.mine.Page(e))
		})}
	}, "No formula of yours is written down yet.", []string{"The bake keeps the formula as it is now. What you change in it later does not reach the bake."},
		b.goes("Leave it", MyBake, e.No, ""), b.goes("Name it only", diary.TypeView, e.No, formulaOf), b.goes("Write what went in", diary.LinesView, e.No, ""))
	return out
}

// thatDay is the formula of a bake as it was on its day (FR-085), so many parts at a time.
func (b *Book) thatDay(e record.Entry, from int) leaves.Leaf {
	const each = 10
	part := leaves.PartOf(len(e.Lines), each, from)
	shares := b.sharesOf(e, part.From, part.To)
	name := e.Facts[formulaOf]
	if name == "" {
		name = "What went in"
	}
	facts := [][2]string{}
	add := func(label, value string) {
		if value != "" {
			facts = append(facts, [2]string{label, value})
		}
	}
	add("The whole dough", makes(e))
	add("Water, against the flour", wet(e))
	add("Loaves", e.Facts[diary.Pieces])
	left := []leaves.Block{leaves.Name{Name: name, Under: "as it was on " + record.Said(e)}, leaves.Facts{Rows: facts}, says("Your formula may change after that day. This stays as it was.")}
	see := []leaves.Button{b.goes("What it cost", diary.CostView, e.No, "")}
	if of, has := b.mine.Numbered(e.Refs[itsFormula]); has && of.Sort == MyFormula {
		label := "The formula today"
		if sameLines(of, e) {
			label = "The formula, the same today"
		}
		see = append([]leaves.Button{{Label: label, Act: b.mine.Opens(of)}}, see...)
	}
	out := b.mine.Leaf("The formula that day", b.credited(e), leaves.Button{}, b.goes("Put it right", diary.LinesView, e.No, ""), b.goes("Take another", whichView, e.No, ""))
	out.Middle = b.goes("Bake", MyBake, e.No, "")
	out.Listing = leaves.Listing{Rows: len(e.Lines), Wide: each, Tall: each}
	out = diary.TwoAcross(out, 1, append(left, leaves.See{Ways: see}), shares)
	out.Tall = flat(left[:1], shares, left[1:], []leaves.Block{leaves.See{Ways: see}})
	return out
}

// sameLines says that two entries weigh the same parts; their prices may differ.
func sameLines(a, c record.Entry) bool {
	return slices.EqualFunc(a.Lines, c.Lines, func(x, y record.Ingredient) bool { return x.Name == y.Name && x.Grams == y.Grams })
}

// loafCost is what one loaf of a bake cost; empty where nothing is priced and "not worked out" where only some
// of it is (FR-088).
func loafCost(e record.Entry) (said string, missing []string) {
	const places = 2
	all := e.Cost()
	n, known := record.Known(e.Facts[diary.Pieces])
	switch {
	case len(all.Missing) == len(e.Lines):
		return "", nil
	case !all.Whole():
		return notWorked, all.Missing
	case !known || n <= 0:
		return notWorked, nil
	}
	return strconv.FormatFloat(all.Sum/n, 'f', places, 64), nil
}

// typedAs is words that were typed.
func typedAs(s string) ink.Words { return ink.Words{Typed: s} }
