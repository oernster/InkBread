package application

import (
	"slices"
	"strconv"
	"strings"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/record"
)

// sideBySide is two or three bakes with their hours under one another and what a loaf of each cost (FR-085,
// FR-088).
func (b *Book) sideBySide(of []record.Entry) (leaves.Leaf, bool) {
	const two, low, tallLow, most, ratio = 2, 480, 420, 760, 1.6
	if len(of) < two {
		return leaves.Leaf{}, false
	}
	sort := b.mine.SortOf(MyBake)
	table := b.mine.Compare(of, true, sort.Some(flourOf, doughWarm, roomWarm)...)
	row := func(label string, cell func(record.Entry) leaves.Cell) {
		to := leaves.Compared{Label: label}
		for _, e := range of {
			to.Cells = append(to.Cells, cell(e))
		}
		table.Rows = append(table.Rows, to)
	}
	says1 := func(said func(record.Entry) string) func(record.Entry) leaves.Cell {
		return func(e record.Entry) leaves.Cell { return leaves.Cell{Words: typedAs(said(e))} }
	}
	row("Water", says1(wet))
	for _, s := range senses {
		row(s.Name, func(e record.Entry) leaves.Cell {
			if given, known := record.Known(e.Facts[s.ID]); known {
				return leaves.Cell{Rating: int(given), Most: mostMarks}
			}
			return leaves.Cell{Words: e.Words[s.ID+inWords]}
		})
	}
	row("In the oven", says1(lost))
	row("A loaf cost", says1(func(e record.Entry) string { said, _ := loafCost(e); return said }))

	var heads []ink.Words
	var numbers []string
	hours := false
	for _, e := range of {
		heads, numbers = append(heads, b.mine.Head(e)), append(numbers, strconv.Itoa(e.No))
		hours = hours || lastedSaid(e) != ""
	}
	tell := tellsOf(of)
	out := b.mine.Leaf("Side by side", "", leaves.Button{}, leaves.Button{Label: "Choose others", Act: leaves.To(b.mine.Picking(MyBake, strings.Join(numbers, ",")))})
	if !hours {
		return both(out, table, tell), true
	}
	key := leaves.Key{Across: 3}
	for _, p := range phases {
		key.Rows = append(key.Rows, leaves.Keyed{Fill: p.fill, Words: p.id})
	}
	chart := func(low int) []leaves.Block {
		return []leaves.Block{bar("Their hours", "as they went"), leaves.Draw{What: strips(of, heads), Low: low, Most: most, Weight: 1}, key}
	}
	out.Wide = []leaves.Column{{Share: ratio, Blocks: []leaves.Block{table, tell}}, {Share: 1, Blocks: chart(low)}}
	out.Tall = flat([]leaves.Block{table}, chart(tallLow), []leaves.Block{tell})
	return out, true
}

// tellsOf says what is missing from bakes that stand side by side: phases that nobody timed and prices.
func tellsOf(of []record.Entry) leaves.Say {
	var out, names []string
	if slices.ContainsFunc(of, func(e record.Entry) bool { return strings.Contains(lastedSaid(e), "not timed") }) {
		out = append(out, "A question mark is a phase that was not timed: how wide its box is means nothing.")
	}
	lacks := map[string][]string{} // the bakes that have no price for a part
	for i, e := range of {
		said, missing := loafCost(e)
		place := []string{"the first", "the second", "the third"}[i]
		if said == notWorked && len(missing) == 0 {
			out = append(out, "How many loaves "+place+" made is not written down, so what one cost is not worked out.")
		}
		for _, m := range missing {
			name := strings.ToLower(plainly(m))
			if len(lacks[name]) == 0 {
				names = append(names, name)
			}
			lacks[name] = append(lacks[name], place)
		}
	}
	if len(names) > 0 {
		for i, name := range names {
			if len(lacks[name]) == len(of) {
				names[i] += " in all of them"
			} else {
				names[i] += " in " + leaves.Joined(lacks[name])
			}
		}
		out = append(out, "What a loaf cost is not worked out while a price is missing: "+strings.Join(names, "; ")+".")
	}
	return says(append(out, "A few bakes prove little: the flour, the weather and the hand change too.")...)
}
