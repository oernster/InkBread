package application

import (
	"slices"
	"strconv"
	"strings"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/letters"
	"remarkablepro-common/domain/record"

	"inkbread/internal/domain/rise"
)

// sheet is what the keys entered on a page with several boxes of figures, with the box they enter into.
type sheet struct {
	at   leaves.Link
	text []string
	on   int
}

// figuresMost is how many figures a box takes.
const figuresMost = 6

// sheetAt is what was entered on a page so far, else what stood there from the start.
func (b *Book) sheetAt(first sheet) sheet {
	if b.sheet.at == first.at && len(b.sheet.text) == len(first.text) {
		return b.sheet
	}
	return first
}

// sheets has the sheet of a page changed.
func (b *Book) sheets(first sheet, by func(*sheet)) leaves.Act {
	return leaves.Write(func() leaves.Link {
		s := b.sheetAt(first)
		s.text = slices.Clone(s.text)
		by(&s)
		b.sheet = s
		return s.at
	})
}

// pad is the board of figures of a page.
func (b *Book) pad(first sheet) leaves.Pad {
	press := func(key string) leaves.Act {
		return b.sheets(first, func(s *sheet) { s.text[s.on] = letters.Entered(s.text[s.on], key, key == "", figuresMost) })
	}
	return leaves.Pad{Types: press, Deletes: press("")}
}

// figured are boxes of a page beside one another from one on, each under its name.
func (b *Book) figured(first sheet, from int, names ...string) leaves.Split {
	now := b.sheetAt(first)
	out := leaves.Split{}
	for i, name := range names {
		at := from + i
		out.Parts = append(out.Parts, leaves.Column{Share: 1, Blocks: []leaves.Block{diary.Loud(name), leaves.Typed{Words: now.text[at], On: now.on == at, Act: b.sheets(first, func(s *sheet) { s.on = at })}}})
	}
	return out
}

// turnsTo lets go of what was being entered, does something and goes where that says.
func (b *Book) turnsTo(label string, do func() leaves.Link) leaves.Button {
	return leaves.Button{Label: label, Act: leaves.Write(func() leaves.Link {
		b.sheet = sheet{}
		return do()
	})}
}

func (b *Book) leaving(to leaves.Link) leaves.Button {
	return b.turnsTo("Leave it as it was", func() leaves.Link { return to })
}

// minutesIn is a length from its box of hours and its box of minutes: nothing where both are empty, false
// for what is no length.
func minutesIn(hours, minutes string, most int) (string, bool) {
	if hours == "" && minutes == "" {
		return "", true
	}
	whole := func(s string) (int, bool) {
		if s == "" {
			return 0, true
		}
		n, err := strconv.Atoi(s)
		return n, err == nil
	}
	h, is := whole(hours)
	m, has := whole(minutes)
	all := h*hour + m
	return figure(all), is && has && m < hour && h <= most/hour && all <= most
}

// hoursOf are a length as its two boxes have it.
func hoursOf(minutes string) (string, string) {
	v, known := record.Known(minutes)
	if !known {
		return "", ""
	}
	return figure(int(v) / hour), figure(int(v) % hour)
}

// phaseOf is the page the two lengths of a phase are entered on.
func (b *Book) phaseOf(e record.Entry, at leaves.Link) (leaves.Leaf, bool) {
	i := slices.IndexFunc(phases, func(p phase) bool { return p.id == at.With })
	if i < 0 {
		return leaves.Leaf{}, false
	}
	const boxes = 4 // the hours and the minutes of the plan, then those of how it went
	p, home := phases[i], b.mine.Link(hoursView, e.No, "")
	first := sheet{at: at, text: make([]string, boxes), on: boxes / 2}
	first.text[0], first.text[1] = hoursOf(e.Facts[p.planned()])
	first.text[2], first.text[3] = hoursOf(e.Facts[p.took()])
	now := b.sheetAt(first)
	plan, may := minutesIn(now.text[0], now.text[1], mostPhase)
	took, can := minutesIn(now.text[2], now.text[3], mostPhase)
	foot := []leaves.Button{b.leaving(home)}
	if may && can && plan != "0" && took != "0" {
		foot = append(foot, b.turnsTo("Set it", func() leaves.Link { return b.mine.Change(e.With(p.planned(), plan).With(p.took(), took), home) }))
	}
	out := b.mine.Leaf(p.name, b.credited(e), leaves.Button{}, foot...)
	left := []leaves.Block{bar("As it was planned", ""), b.figured(first, 0, "Hours", "Minutes"), bar("As it went", ""), b.figured(first, 2, "Hours", "Minutes"), says("Tap a box, then the figures. Leave it empty if you do not know: an empty one is told as not written down and never counted as nothing.")}
	return diary.TwoAcross(out, 1, left, []leaves.Block{b.pad(first)}), true
}

// clockIn is an hour of the day from its two boxes, as "08:05"; nothing where both are empty.
func clockIn(hours, minutes string) (string, bool) {
	all, is := minutesIn(hours, minutes, day-1)
	if all == "" || !is {
		return "", is
	}
	n, _ := strconv.Atoi(all)
	return atClock(n), true
}

// atClock is a minute of the day as a clock has it.
func atClock(minute int) string { return clocked(minute)[:len("00:00")] }

// hourOf is the page the hour of a feeding is entered on.
func (b *Book) hourOf(e record.Entry, at leaves.Link) leaves.Leaf {
	home := b.mine.Page(e)
	first := sheet{at: at, text: make([]string, 2)}
	first.text[0], first.text[1], _ = strings.Cut(e.Facts[fedAt], ":")
	now := b.sheetAt(first)
	foot := []leaves.Button{b.leaving(home)}
	if said, is := clockIn(now.text[0], now.text[1]); is {
		foot = append(foot, b.turnsTo("Set it", func() leaves.Link { return b.mine.Change(e.With(fedAt, said), home) }))
	}
	return diary.TwoAcross(b.mine.Leaf("The hour of the feeding", "", leaves.Button{}, foot...), 1,
		[]leaves.Block{b.figured(first, 0, "Hour", "Minute"), says("By a clock of 24 hours. Leave both empty if you do not know.")}, []leaves.Block{b.pad(first)})
}

// The limits of a height in a jar and of how long after a feeding it is written down.
const (
	mostHeight = 100.0 // cm
	mostAfter  = 7 * day
)

// marking is the page a height in the jar is written down on, else put right where the place names its minute.
func (b *Book) marking(e record.Entry, at leaves.Link) leaves.Leaf {
	const boxes, height = 3, 2
	home, marks := b.mine.Page(e), rise.Read(e.Facts[heights])
	first := sheet{at: at, text: make([]string, boxes)}
	old := -1
	if minute, err := strconv.Atoi(at.With); err == nil {
		if i := slices.IndexFunc(marks, func(m rise.Mark) bool { return m.Minute == minute }); i >= 0 {
			old, first.on = minute, height
			first.text[0], first.text[1] = hoursOf(at.With)
			first.text[2] = leaves.Exact(marks[i].Height)
		}
	}
	now := b.sheetAt(first)
	foot := []leaves.Button{b.leaving(home)}
	if old >= 0 {
		foot = append(foot, b.turnsTo("Take it out", func() leaves.Link { return b.mine.Change(e.With(heights, marks.Without(old).String()), home) }))
	}
	after, is := minutesIn(now.text[0], now.text[1], mostAfter)
	if tall, has := record.Known(now.text[height]); is && has && after != "" && tall > 0 && tall <= mostHeight {
		foot = append(foot, b.turnsTo("Write it down", func() leaves.Link {
			minute, _ := strconv.Atoi(after)
			return b.mine.Change(e.With(heights, marks.Without(old).With(rise.Mark{Minute: minute, Height: tall}).String()), home)
		}))
	}
	out := b.mine.Leaf("A height in the jar", b.credited(e), leaves.Button{}, foot...)
	left := []leaves.Block{bar("How long after the feeding", ""), b.figured(first, 0, "Hours", "Minutes"), bar("How high it stands", ""), b.figured(first, height, "Centimetres"),
		says("Measure from the foot of the jar to the top of the starter. Its height at the feeding is 0 hours and 0 minutes: how far it rose is counted from there."),
		says("If you missed an hour, leave it out. The chart shows the gap.")}
	return diary.TwoAcross(out, 1, left, []leaves.Block{b.pad(first)})
}
