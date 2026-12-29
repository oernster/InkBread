package application

import (
	"slices"
	"strconv"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/record"

	"inkbread/internal/domain/dough"
)

// phase is one of a bake. step is the place of the Laboratory's step that is the same.
type phase struct {
	id, name string
	step     int
	fill     leaves.Fill
}

// phases are those of a bake in their order, filled as the steps of the Laboratory's plan are.
var phases = []phase{
	{"mix", "Mix", 1, planned[1].fill}, {"bulk", "Bulk rise", 2, planned[2].fill}, {"shape", "Shape", 3, planned[3].fill},
	{"proof", "Proof", 4, planned[4].fill}, {"bake", "Bake", 6, planned[6].fill}, {"cool", "Cool", 7, planned[7].fill},
}

// planned and took are the fields of its two lengths, in minutes.
func (p phase) planned() string { return "plan " + p.id }
func (p phase) took() string    { return p.id }

// timed are the phases of a bake with what is known of their lengths.
func timed(e record.Entry) []dough.Phase {
	out := make([]dough.Phase, len(phases))
	minutes := func(id string) int {
		v, _ := record.Known(e.Facts[id]) // 0 is not known
		return int(v)
	}
	for i, p := range phases {
		out[i] = dough.Phase{Planned: minutes(p.planned()), Took: minutes(p.took())}
	}
	return out
}

func asPlanned(p dough.Phase) int { return p.Planned }
func asItWent(p dough.Phase) int  { return p.Took }

// lastedSaid is how long a bake took, with how many phases nobody timed; empty where none was.
func lastedSaid(e record.Entry) string {
	minutes, missing := dough.Lasted(timed(e), asItWent)
	switch {
	case len(missing) == len(phases):
		return ""
	case len(missing) == 0:
		return lasting(float64(minutes))
	}
	return lasting(float64(minutes)) + ", " + figure(len(missing)) + " not timed"
}

// without names the phases that are missing from a sum.
func without(label string, missing []int) string {
	const named = 2 // more are counted: their names do not go on a line
	switch {
	case len(missing) == 0:
		return label
	case len(missing) > named:
		return label + ", without " + figure(len(missing)) + " of the " + figure(len(phases)) + " phases"
	}
	of := make([]string, len(missing))
	for i, at := range missing {
		of[i] = "“" + phases[at].id + "”"
	}
	return label + ", without " + leaves.Joined(of)
}

// summed is the sum of one of the lengths as a result; none where nothing of it is known.
func summed(of []dough.Phase, length func(dough.Phase) int, label, hue string) []leaves.Block {
	minutes, missing := dough.Lasted(of, length)
	if minutes == 0 {
		return nil
	}
	return []leaves.Block{leaves.Big{Label: without(label, missing), Value: lasting(float64(minutes)), Fill: hue}}
}

// hours is what the phases of a bake were planned to take beside what they took (FR-085).
func (b *Book) hours(e record.Entry, d leaves.Reckoner) leaves.Leaf {
	const low = 560
	of := timed(e)
	plan, _ := dough.Lasted(of, asPlanned)
	foot := []leaves.Button{b.goes("Crust, crumb and flavour", cameOutView, e.No, "")}
	if plan == 0 {
		foot = append(foot, b.plansAsSet(e, d))
	}
	if b.mine.IsKept(e) {
		foot = append(foot, b.bakesAgain(e))
	}
	out := b.mine.Of(e, "Its hours", foot...)
	out.Middle = b.goes("Bake", MyBake, e.No, "")
	out.Credit = b.credited(e)
	out.Before.Link.View, out.After.Link.View = hoursView, hoursView
	head := bar("Hour by hour", "tap a phase to change it")
	key := leaves.Key{Across: 2, Rows: []leaves.Keyed{{Fill: white, Words: "as it was planned"}, {Fill: flourFill, Words: "as it went, phase by phase"}}}
	chart := leaves.Draw{What: b.besidePlan(e), Low: low, Weight: 1}
	tell := says("The plan is yours alone: no rising time is right for every dough.")
	sums := []leaves.Column{}
	for _, one := range [][]leaves.Block{summed(of, asPlanned, "Planned", leaves.White), summed(of, asItWent, "It took", leaves.Yellow)} {
		if len(one) > 0 {
			sums = append(sums, leaves.Column{Share: 1, Blocks: one})
		}
	}
	blocks := []leaves.Block{head, chart, key}
	tall := slices.Clone(blocks)
	if len(sums) > 0 {
		blocks = append(blocks, leaves.Split{Parts: sums})
		for _, s := range sums {
			tall = append(tall, s.Blocks...)
		}
	}
	out.Wide, out.Tall = []leaves.Column{{Share: 1, Blocks: append(blocks, tell)}}, append(tall, tell)
	return out
}

// plansAsSet takes the lengths that are set in the Laboratory's plan as the plan of a bake.
func (b *Book) plansAsSet(e record.Entry, d leaves.Reckoner) leaves.Button {
	of := stepsOf(d)
	return leaves.Button{Label: "Plan as in the Laboratory", Act: leaves.Write(func() leaves.Link {
		now, _ := b.mine.Numbered(e.No)
		for _, p := range phases {
			if s := of[p.step]; s.On && s.Minutes > 0 {
				now = now.With(p.planned(), figure(s.Minutes))
			}
		}
		return b.mine.Change(now, b.mine.Link(hoursView, e.No, ""))
	})}
}

// besidePlan are the phases down the page, each planned over how it went, all on one scale from nothing. A
// tap on one changes it.
func (b *Book) besidePlan(e record.Entry) leaves.Drawing {
	const (
		left, right, under, air = 220, 350, 60, 8 // round the bars; under them stand the hours
		px, small               = 40, 34
		edge, share, drop, tick = 4, .36, 13, 44
	)
	of := timed(e)
	most := hour
	for _, p := range of {
		most = max(most, p.Planned, p.Took)
	}
	every, top := hoursTo(most)
	return func(r leaves.Room) (out []leaves.Mark) {
		foot := r.H - under
		each, wide := foot/float64(len(phases)), r.W-left-right
		x := func(m int) float64 { return left + wide*float64(m)/float64(top) }
		for m := 0; m <= top; m += every {
			out = append(out, leaves.Line(x(m), 0, x(m), foot, 2, leaves.Grey), text(hoursSaid(m), x(m), foot+tick, small, leaves.Middle, leaves.Plain, 0))
		}
		for i, p := range phases {
			y := each * float64(i)
			out = append(out, text(p.name, 0, y+each/2+drop, px, leaves.Start, leaves.Bold, left-air), leaves.Line(0, y, r.W, y, 2, leaves.Grey))
			for k, one := range []struct {
				minutes int
				fill    leaves.Fill
				said    string
				looks   leaves.Looks
			}{{of[i].Planned, white, "planned ", leaves.Plain}, {of[i].Took, p.fill, "it took ", leaves.Bold}} {
				mid := y + each*(.29+.42*float64(k))
				if one.minutes == 0 {
					words := "no plan written down"
					if k > 0 {
						words = "how long it took is not written down"
					}
					out = append(out, leaves.Text{Words: words, X: left + air + air, Y: mid + drop, Px: small, Looks: leaves.Slanted, Room: wide, Halo: true})
					continue
				}
				deep := each * share
				out = append(out, leaves.Box(x(0), mid-deep/2, max(edge, x(one.minutes)-x(0)), deep, one.fill, edge),
					text(one.said+lasting(float64(one.minutes)), r.W, mid+drop, small, leaves.End, one.looks, right-air))
			}
			out = append(out, leaves.Tap{Y: y, W: r.W, H: each, Act: leaves.To(b.mine.Link(phaseView, e.No, p.id))})
		}
		return append(out, leaves.Line(0, foot, r.W, foot, edge, ""), leaves.Line(left, 0, left, foot, edge, ""))
	}
}

// hoursTo is an axis of whole hours that holds some minutes: how far apart its figures stand and where it ends.
func hoursTo(minutes int) (every, top int) {
	const parts = 8
	steps := []int{hour / 2, hour, 2 * hour, 3 * hour, 4 * hour, 6 * hour, day / 2, day}
	every = steps[len(steps)-1]
	for i := len(steps) - 1; i >= 0; i-- {
		if minutes <= steps[i]*parts {
			every = steps[i]
		}
	}
	return every, (minutes + every - 1) / every * every
}

// hoursSaid is minutes as an axis has them.
func hoursSaid(minutes int) string {
	return strconv.FormatFloat(float64(minutes)/hour, 'f', -1, 64) + " h"
}

// strips are bakes under one another as one bar each on one scale, a part for each phase. One nobody timed
// is a dashed box of no length that counts for nothing.
func strips(of []record.Entry, heads []ink.Words) leaves.Drawing {
	const (
		head, under, right = 46, 58, 20
		px, small, tick    = 38, 34, 42
		gone, edge, drop   = 44, 4, 13 // gone is how wide a phase that nobody timed is drawn
		share              = .86
	)
	most := hour
	for _, e := range of {
		minutes, _ := dough.Lasted(timed(e), asItWent)
		most = max(most, minutes)
	}
	every, top := hoursTo(most)
	return func(r leaves.Room) (out []leaves.Mark) {
		foot := r.H - under
		each := foot / float64(len(of))
		wide := r.W - right - right - gone*2
		x := func(m int) float64 { return right + wide*float64(m)/float64(top) }
		for m := 0; m <= top; m += every {
			out = append(out, leaves.Line(x(m), 0, x(m), foot, 2, leaves.Grey), text(hoursSaid(m), x(m), foot+tick, small, leaves.Middle, leaves.Plain, 0))
		}
		for i, e := range of {
			y := each * float64(i)
			minutes, missing := dough.Lasted(timed(e), asItWent)
			total := "none of it timed"
			if minutes > 0 {
				total = lasting(float64(minutes))
			}
			if len(missing) > 0 && minutes > 0 {
				total += " and ?"
			}
			room := r.Width(total, small, leaves.Plain)
			out = append(out, leaves.Box(0, y-1, r.W, head, white, 0), overStrip(heads[i], y, r.W-room-gone, head),
				text(total, r.W, y+head-drop, small, leaves.End, leaves.Plain, r.W))
			at, deep := x(0), (each-head)*share
			for k, p := range timed(e) {
				if p.Took == 0 && minutes > 0 {
					out = append(out, filled([][2]float64{{at, y + head}, {at + gone, y + head}, {at + gone, y + head + deep}, {at, y + head + deep}}, white, 0),
						leaves.Poly{At: [][2]float64{{at, y + head}, {at + gone, y + head}, {at + gone, y + head + deep}, {at, y + head + deep}, {at, y + head}}, Edge: edge, Dash: [2]float64{10, 7}},
						text("?", at+gone/2, y+head+deep/2+drop, px, leaves.Middle, leaves.Bold, 0))
					at += gone
					continue
				}
				long := x(p.Took) - x(0)
				if long > 0 {
					out = append(out, leaves.Box(at, y+head, long, deep, phases[k].fill, edge))
				}
				at += long
			}
		}
		return append(out, leaves.Line(0, foot, r.W, foot, edge, ""))
	}
}

// overStrip is a name over a strip of a chart, by hand or in type, in a row from y on.
func overStrip(name ink.Words, y, room, deep float64) leaves.Mark {
	const px, least, drop, letter = 38, 30, 13, 2.4
	if name.Typed == "" {
		return leaves.Hand{Strokes: name.Strokes, Y: y, W: room, H: deep - 2, Most: letter}
	}
	return leaves.Text{Words: name.Typed, Y: y + deep - drop, Px: px, Least: least, Looks: leaves.Bold, Room: room, Cut: true}
}
