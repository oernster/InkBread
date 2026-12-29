package application

import (
	"slices"
	"strings"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/record"

	"inkbread/internal/domain/dough"
)

// The heights of the boxes to write in: one line for a name, two for what came of it. They are the same in
// both layouts, so that what is written stands on its lines in either.
const (
	oneLine  = 214
	twoLines = 314
)

// boxOf is the box of a field of an entry.
func (b *Book) boxOf(e record.Entry, id string, tall int) leaves.Block {
	f, _ := b.mine.SortOf(e.Sort).Field(id)
	return b.mine.Pen(e, f, tall, tall)
}

// asks are fields of an entry as lines that a tap changes.
func (b *Book) asks(e record.Entry, ids ...string) []leaves.Asked {
	return b.mine.Asked(e, b.mine.SortOf(e.Sort).Some(ids...)...)
}

// lost is what a loaf lost in the oven, as its line has it; empty where one of the two weights is not known.
func lost(e record.Entry) string {
	in, weighed := record.Known(e.Facts[weighedIn])
	out, has := record.Known(e.Facts[weighedOut])
	if !weighed || !has {
		return ""
	}
	gone, err := dough.Lost(in, out)
	if err != nil {
		return "more than went in"
	}
	return leaves.Digits(gone, 3) + "% lost"
}

// linesOf are the lines of a bake.
func (b *Book) linesOf(e record.Entry) []leaves.Asked {
	rows := b.asks(e, bakedOn, formulaOf, flourOf, doughWarm, roomWarm, weighedIn, weighedOut)
	const formulaRow, flourRow, ovenRows = 1, 2, 2
	to := b.mine.Link(whichView, e.No, "")
	if len(e.Lines) > 0 {
		to = b.mine.Link(thatDayView, e.No, "")
	}
	rows[formulaRow].Act = leaves.To(to)
	if len(b.mine.All(MyFlour)) == 0 { // there is none to choose
		rows[flourRow].Act = leaves.To(b.mine.Link(diary.TypeView, e.No, flourOf))
	}
	last := len(rows) - 1
	if gone := lost(e); gone != "" {
		rows[last].Value += ", " + gone
	}
	at := len(rows) - ovenRows
	hours := leaves.Asked{Label: "Its hours", Value: lastedSaid(e), Act: leaves.To(b.mine.Link(hoursView, e.No, ""))}
	return append(append(rows[:at:at], hours), rows[at:]...)
}

// bake is the page of one (FR-085).
func (b *Book) bake(e record.Entry) leaves.Leaf {
	const low, most = 76, 118
	see := leaves.See{Ways: []leaves.Button{b.goes("Crust, crumb and flavour", cameOutView, e.No, "")}}
	var day []leaves.Block
	if len(e.Lines) > 0 {
		see.Ways = append(see.Ways, b.goes("What it cost", diary.CostView, e.No, ""))
		day = []leaves.Block{bar("The formula on that day", ""), says(inShort(e))}
	}
	var foot []leaves.Button
	if b.mine.IsKept(e) {
		foot = append(foot, b.bakesAgain(e))
		if len(b.mine.All(MyBake)) > 1 {
			foot = append(foot, leaves.Button{Label: "Side by side", Act: leaves.To(b.mine.Picking(MyBake, figure(e.No)))})
		}
	}
	name, came, next := b.boxOf(e, diary.Name, oneLine), b.boxOf(e, cameOut, twoLines), b.boxOf(e, nextTime, twoLines)
	lines := leaves.Lines{Title: "Tap a line to change it", Rows: b.linesOf(e), Low: low, Most: most}
	out := b.mine.Of(e, b.mine.SortOf(MyBake).Title, append(foot, b.mine.Deleting(e)...)...)
	out.Wide = []leaves.Column{{Share: 1, Blocks: []leaves.Block{name, came, next, see}}, {Share: 1, Blocks: flat([]leaves.Block{lines}, day)}}
	out.Tall = flat([]leaves.Block{name, lines}, day, []leaves.Block{pair(1, []leaves.Block{came}, []leaves.Block{next}), see})
	return out
}

// bakesAgain begins the same bake once more: what the phases took becomes the plan, else what was planned.
func (b *Book) bakesAgain(e record.Entry) leaves.Button {
	const more = ", again"
	return leaves.Button{Label: "Bake it again", Act: leaves.Write(func() leaves.Link {
		now, _ := b.mine.Numbered(e.No)
		again := record.Again(now, b.mine.SortOf(MyBake).Fields)
		again.Marks = slices.Clone(now.Marks) // what counts as flour is of the formula
		for _, p := range phases {
			if took := now.Facts[p.took()]; took != "" {
				again = again.With(p.planned(), took)
			}
		}
		if w := again.Words[diary.Name]; w.Typed != "" && !strings.HasSuffix(w.Typed, more) {
			again = again.Writing(diary.Name, ink.Words{Typed: w.Typed + more})
		}
		return b.mine.Page(b.mine.Add(again))
	})}
}

// rates is a rating from 1 to the most of one sense of a bake.
func (b *Book) rates(e record.Entry, sense record.Field) leaves.Rating {
	given, _ := record.Known(e.Facts[sense.ID])
	return leaves.Rating{Label: sense.Name, Given: int(given), Most: mostMarks, Give: func(n int) leaves.Act {
		return leaves.Write(func() leaves.Link {
			now, _ := b.mine.Numbered(e.No)
			said := ""
			if n > 0 {
				said = figure(n)
			}
			return b.mine.Change(now.With(sense.ID, said), b.mine.Link(cameOutView, e.No, ""))
		})
	}}
}

// outcome is what the reader makes of the crust, the crumb and the flavour of a loaf (FR-085).
func (b *Book) outcome(e record.Entry) leaves.Leaf {
	out := b.mine.Of(e, "Crust, crumb and flavour", append([]leaves.Button{b.goes("The bake", MyBake, e.No, ""), b.goes("Its hours", hoursView, e.No, "")}, b.mine.Deleting(e)...)...)
	out.Credit = b.credited(e)
	out.Before.Link.View, out.After.Link.View = cameOutView, cameOutView
	whole := b.mine.Rating(e)
	whole.Label = "The whole loaf"
	tell := says("Rate it, write a few words, do both or leave it empty. The flavour is that of the loaf once it is baked and has cooled.")
	split := leaves.Split{}
	for i, s := range senses {
		rated := b.rates(e, s)
		tall := []leaves.Block{rated, b.boxOf(e, s.ID+inWords, twoLines)}
		out.Tall = append(out.Tall, tall...)
		rated.Label = ""
		split.Parts = append(split.Parts, leaves.Column{Share: 1, Blocks: []leaves.Block{bar(s.Name, ""), leaves.Draw{What: looksAt[i], Low: 200, Most: 330, Weight: 1}, rated, tall[1]}})
	}
	out.Wide = []leaves.Column{{Share: 1, Blocks: []leaves.Block{split, whole, tell}}}
	out.Tall = append(out.Tall, whole, tell)
	return out
}
