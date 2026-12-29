package application

import (
	"cmp"
	"slices"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/record"

	"inkbread/internal/domain/dough"
	"inkbread/internal/domain/rise"
)

// latestFed puts feedings in order, the latest first; one without an hour stands after those of its day.
func latestFed(all []record.Entry) []record.Entry {
	slices.SortStableFunc(all, func(a, b record.Entry) int {
		return cmp.Or(b.Day.Compare(a.Day), cmp.Compare(b.Facts[fedAt], a.Facts[fedAt]))
	})
	return all
}

// feedingsOf are those of a starter by its number, the latest first.
func (b *Book) feedingsOf(starter int) []record.Entry {
	return latestFed(slices.DeleteFunc(b.mine.All(MyFeeding), func(e record.Entry) bool { return e.Refs[itsStarter] != starter }))
}

// strays are the feedings whose starter is gone.
func (b *Book) strays() []record.Entry {
	return latestFed(slices.DeleteFunc(b.mine.All(MyFeeding), func(e record.Entry) bool {
		of, has := b.mine.Numbered(e.Refs[itsStarter])
		return has && of.Sort == MyStarter
	}))
}

// lastFed is the starter that was fed last, the latest begun where none was; false for none at all.
func (b *Book) lastFed() (record.Entry, bool) {
	for _, f := range latestFed(b.mine.All(MyFeeding)) {
		if of, has := b.mine.Numbered(f.Refs[itsStarter]); has && of.Sort == MyStarter {
			return of, true
		}
	}
	if all := b.mine.All(MyStarter); len(all) > 0 {
		return all[0], true
	}
	return record.Entry{}, false
}

// whenFed is the day and the hour of a feeding.
func whenFed(e record.Entry) string {
	if at := e.Facts[fedAt]; at != "" {
		return record.Said(e) + ", " + at
	}
	return record.Said(e)
}

// feeds keeps a feeding of a starter as given by now (today at this hour) then opens it.
func (b *Book) feeds(label string, of record.Entry, given record.Entry) leaves.Button {
	return leaves.Button{Label: label, Act: leaves.Write(func() leaves.Link { return b.fed(of, given) })}
}

func (b *Book) fed(of record.Entry, given record.Entry) leaves.Link {
	given.Sort = MyFeeding
	if given.Facts[itsWater] == "" {
		given = given.With(itsWater, of.Facts[itsWater])
	}
	return b.mine.Page(b.mine.Add(given.With(fedAt, atClock(b.clock.Minute())).Linked(itsStarter, of.No)))
}

// keepsFeeding has what is worked out in the Laboratory go to the starter fed last (FR-086); one is begun where
// the reader has none.
func (b *Book) keepsFeeding(kept, wetness float64, of dough.Fed) leaves.Button {
	given := record.Entry{}.With(keptOf, leaves.Exact(kept)).With(itsWater, leaves.Exact(wetness)).With(addFlour, leaves.Exact(of.Flour)).With(addWater, leaves.Exact(of.Water))
	return leaves.Button{Label: "Keep this feeding", Act: leaves.Write(func() leaves.Link {
		to, has := b.lastFed()
		if !has {
			to = b.mine.Add(record.Entry{Sort: MyStarter}.With(itsWater, leaves.Exact(wetness)))
		}
		return b.fed(to, given)
	})}
}

// given is what a feeding was in a line; what is not written down is not mentioned.
func given(e record.Entry) string {
	var of []string
	for _, p := range []struct{ id, name string }{{keptOf, "kept"}, {addFlour, "flour"}, {addWater, "water"}} {
		if v := e.Facts[p.id]; v != "" {
			of = append(of, v+" g "+p.name)
		}
	}
	if len(of) == 0 {
		return "no weights written down"
	}
	return leaves.Joined(of)
}

// timesSaid is how far a starter rose, as told by marks; empty where they do not say.
func timesSaid(m rise.Marks) string {
	times, known := m.Times()
	if !known {
		return ""
	}
	return leaves.Digits(times, 2) + " times"
}

// starterOf is the page of a starter: what it is and its feedings, the latest first (FR-086).
func (b *Book) starterOf(e record.Entry, from int) leaves.Leaf {
	const each, low, most, lineLow, lineMost = 5, 104, 150, 80, 110
	fed := b.feedingsOf(e.No)
	var foot []leaves.Button
	if b.mine.IsKept(e) {
		foot = append(foot, b.feeds("Feed it now", e, record.Entry{}))
	}
	foot = append(foot, way("Work out a feeding", Laboratory, starterView, ""))
	out := b.mine.Of(e, b.mine.SortOf(MyStarter).Title, append(foot, b.mine.Deleting(e)...)...)
	out.Arrows, out.Before, out.After = false, leaves.Act{}, leaves.Act{} // the arrows turn its feedings
	out.Listing = leaves.Listing{Rows: len(fed), Wide: each, Tall: each}
	left := []leaves.Block{b.boxOf(e, diary.Name, oneLine), leaves.Lines{Title: "Tap a line to change it", Rows: b.asks(e, begunOn, fedWith, itsWater, keptAt), Low: lineLow, Most: lineMost}}
	list := []leaves.Block{bar("Feedings", ""), says("No feeding is written down yet.")}
	if len(fed) > 0 {
		part := leaves.PartOf(len(fed), each, from)
		rows := leaves.Items{Low: low, Most: most}
		for _, f := range fed[part.From:part.To] {
			rows.Rows = append(rows.Rows, leaves.Item{Name: whenFed(f), Under: given(f), End: timesSaid(rise.Read(f.Facts[heights])), Act: b.mine.Opens(f)})
		}
		list = []leaves.Block{bar("Feedings", figure(len(fed))+", latest first"), rows, says("“2 times” is twice as high at the highest mark as at the feeding.")}
	}
	tell := []leaves.Block{says(neverCalls), leaves.See{Ways: []leaves.Button{way("Sourdough", Dough, sourdoughView, ""), way("Raw flour and mould", Dough, safetyView, "")}}}
	out.Wide = []leaves.Column{{Share: 1, Blocks: flat(left, tell)}, {Share: 1, Blocks: list}}
	out.Tall = flat(left, list, tell)
	return out
}

// afterwards is a starter after a feeding, as the Laboratory works it out; empty where a weight is missing.
func afterwards(e record.Entry) string {
	var v [4]float64
	for i, id := range []string{keptOf, itsWater, addFlour, addWater} {
		of, known := record.Known(e.Facts[id])
		if !known {
			return ""
		}
		v[i] = of
	}
	if v[0] <= 0 {
		return ""
	}
	fed := dough.Feed(v[0], v[1], v[2]/v[0], v[3]/v[0])
	return "After the feeding there were " + gramsSaid(fed.All) + " with a water of " + percentSaid(fed.Hydration) + "."
}

// feeding is the page of one: what was given and how far the starter rose after it (FR-086).
func (b *Book) feeding(e record.Entry) leaves.Leaf {
	const wide, tall, lineLow, lineMost, ratio = 520, 480, 70, 96, 1.35
	marks := rise.Read(e.Facts[heights])
	chart := []leaves.Block{bar("How far it rose", ""), says("No height is written down yet. Write down how high it stands at the feeding, then again whenever you look. Your marks are drawn here by the hour.")}
	if len(marks) > 0 {
		chart = []leaves.Block{bar("How far it rose", "tap a mark to put it right"), leaves.Draw{What: b.risen(e, marks), Low: wide, Weight: 1}, risenKey(marks)}
	}
	if times := timesSaid(marks); times != "" {
		top, _ := marks.Highest()
		label := "The highest mark, " + lasting(float64(top.Minute)) + " after the feeding"
		if top.Minute == 0 {
			label = "The highest mark, at the feeding"
		}
		chart = append(chart, leaves.Big{Label: label, Value: times, Fill: leaves.Yellow})
	} else if len(marks) > 0 {
		chart = append(chart, says("How many times over it rose is told once its height at the feeding is written down with one after it."))
	}
	const atRow, half = 1, 4
	facts := b.asks(e, fedOn, fedAt, keptOf, itsWater, addFlour, addWater, roomWarm)
	facts[atRow].Act = leaves.To(b.mine.Link(hourView, e.No, ""))
	const title = "Tap a line to change it"
	rows := func(title string, of []leaves.Asked) []leaves.Block {
		return []leaves.Block{leaves.Lines{Title: title, Rows: of, Low: lineLow, Most: lineMost}}
	}
	var tell []leaves.Block
	if after := afterwards(e); after != "" {
		tell = append(tell, says(after))
	}
	var head leaves.Block = leaves.Name{Name: "Whose is it?", Under: "its starter is not here any more"}
	var see []leaves.Button
	back := b.goes("Starters", startersView, 0, "")
	if of, has := b.mine.Numbered(e.Refs[itsStarter]); has && of.Sort == MyStarter {
		head, back = b.mine.Entitled(of, "fed on "+whenFed(e)), leaves.Button{Label: "Starter", Act: b.mine.Opens(of)}
		if len(b.mine.All(MyStarter)) > 1 {
			see = append(see, b.goes("Another starter", whoseView, e.No, ""))
		}
	} else if len(b.mine.All(MyStarter)) > 0 {
		see = append(see, b.goes("Choose its starter", whoseView, e.No, ""))
	}
	out := b.mine.Of(e, b.mine.SortOf(MyFeeding).Title, append([]leaves.Button{b.goes("Write a height down", markView, e.No, "")}, b.mine.Deleting(e)...)...)
	out.Middle = back
	b.neighbours(&out, e)
	if len(see) > 0 {
		tell = append(tell, leaves.See{Ways: see})
	}
	out.Wide = []leaves.Column{{Share: ratio, Blocks: chart}, {Share: 1, Blocks: flat([]leaves.Block{head}, rows(title, facts), tell)}}
	chart = slices.Clone(chart)
	if draw, is := chart[1].(leaves.Draw); is {
		draw.Low = tall
		chart[1] = draw
	}
	out.Tall = flat([]leaves.Block{head}, chart, []leaves.Block{bar(title, ""), pair(1, rows("", facts[:half]), rows("", facts[half:]))}, tell)
	return out
}

// neighbours has the arrows of a feeding go to those of the same starter, before and after it.
func (b *Book) neighbours(out *leaves.Leaf, e record.Entry) {
	all := b.feedingsOf(e.Refs[itsStarter])
	i := slices.IndexFunc(all, func(o record.Entry) bool { return o.No == e.No })
	out.Arrows, out.Before, out.After = len(all) > 1, leaves.Act{}, leaves.Act{}
	if i > 0 {
		out.Before = b.mine.Opens(all[i-1])
	}
	if i >= 0 && i < len(all)-1 {
		out.After = b.mine.Opens(all[i+1])
	}
}

// whose is the page a feeding is given to another starter on.
func (b *Book) whose(e record.Entry, from int) leaves.Leaf {
	return b.ownList("Whose feeding?", "", b.mine.All(MyStarter), from, func(s record.Entry) leaves.Kept {
		return leaves.Kept{Name: b.headed(s), Under: count(len(b.feedingsOf(s.No)), "feeding"), Act: leaves.Write(func() leaves.Link {
			now, _ := b.mine.Numbered(e.No)
			return b.mine.Change(now.Linked(itsStarter, s.No), b.mine.Page(e))
		})}
	}, "No starter of yours is written down yet.", []string{"A tap gives the feeding of " + whenFed(e) + " to that starter."}, b.goes("Leave it", MyFeeding, e.No, ""))
}
