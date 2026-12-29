package application

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dials"

	"inkbread/internal/domain/dough"
)

const (
	hour    = 60 // minutes
	day     = 24 * hour
	quarter = 15
)

// planned are the steps a plan can have, with lengths that are an example and no advice; one that is out can be taken in.
var planned = []struct {
	name    string
	minutes int
	out     bool
	fill    leaves.Fill
}{
	{"feed the starter", 480, true, yeastFill}, {"mix", 20, false, yeastFill}, {"rise", 150, false, flourFill}, {"shape", 20, false, crustFill},
	{"rise again", 75, false, gasFill}, {"heat the oven", 45, true, leaves.Fill{Hue: leaves.Red, Pattern: "grid"}}, {"bake", 40, false, leaves.Fill{Hue: leaves.Red, Pattern: "upright"}}, {"cool", 60, false, leaves.Fill{Hue: leaves.Cyan, Pattern: "cross"}},
}

const (
	readyDial = "lab.ready at"
	dayDial   = "lab.ready day"
	mostDays  = 3
)

func lengthDial(i int) string { return fmt.Sprintf("lab.step %d length", i) }
func afterDial(i int) string  { return fmt.Sprintf("lab.step %d after", i) }
func inDial(i int) string     { return fmt.Sprintf("lab.step %d in", i) }

func planRack(r dials.Rack) {
	const first, most = 7*hour + 30, 2 * day
	r[readyDial] = dials.Dial{First: first / quarter, Most: (day - quarter) / quarter, Per: 1, Taps: [][2]int{{day / quarter, 1}}}
	r[dayDial] = whole(0, 1, mostDays)
	for i, s := range planned {
		in := 1
		if s.out {
			in = 0
		}
		r[lengthDial(i)] = dials.Dial{First: s.minutes, Most: most, Per: 1, Taps: [][2]int{{hour, 5}, {4 * hour, quarter}, {most, hour}}}
		r[afterDial(i)] = whole(0, i, len(planned)) // 0 for none, else one more than the place of the step it comes after
		r[inDial(i)] = whole(0, in, 1)
	}
}

func planDials() []string {
	out := []string{readyDial, dayDial}
	for i := range planned {
		out = append(out, lengthDial(i), afterDial(i), inDial(i))
	}
	return out
}

// daySaid is a day by how far off it is.
func daySaid(days float64) string {
	switch days {
	case 0:
		return "today"
	case 1:
		return "tomorrow"
	}
	return "in " + leaves.Exact(days) + " days"
}

// clocked is a minute counted from the midnight that began today; one of another day says so.
func clocked(minute int) string {
	days := int(math.Floor(float64(minute) / day))
	at := minute - days*day
	said := fmt.Sprintf("%02d:%02d", at/hour, at%hour)
	switch {
	case days == -1:
		return said + " yesterday"
	case days < 0:
		return said + ", " + figure(-days) + " days ago"
	case days > 0:
		return said + " " + daySaid(float64(days))
	}
	return said + " today"
}

// steps are those of the plan as they are set.
func stepsOf(d leaves.Reckoner) []dough.Step {
	out := make([]dough.Step, len(planned))
	for i, s := range planned {
		out[i] = dough.Step{Name: s.name, Minutes: d.At(lengthDial(i)), After: d.At(afterDial(i)) - 1, On: d.At(inDial(i)) == 1}
	}
	return out
}

// wholePlan is the page of the whole plan, which is that of no step.
const wholePlan = -1

// reckoned is a plan: when to begin or why it cannot be worked out, with what would mend it.
func (b *Book) reckoned(d leaves.Reckoner, here int) (draw leaves.Drawing, result []leaves.Block, mending []leaves.Button) {
	const label = "Begin at"
	of := stepsOf(d)
	end := d.At(dayDial)*day + d.At(readyDial)*quarter
	plan, err := dough.Backwards(of, end, b.clock.Minute())
	about := slices.IndexFunc(of, func(s dough.Step) bool {
		return err != nil && err.Error() == fmt.Errorf("%s: %w", s.Name, errors.Unwrap(err)).Error()
	})
	switch {
	case err == nil && len(plan) == 0:
		return listed(of, nil, end, here), failed(label, "Every step is left out, so there is nothing to begin."), []leaves.Button{{Label: "The first steps", Act: leaves.Reset(planDials()...)}}
	case err == nil:
		at, _ := dough.Begins(plan)
		return listed(of, plan, end, here), []leaves.Block{big(label, clocked(at))}, nil
	case errors.Is(err, dough.ErrPassed):
		at, first := dough.Begins(plan)
		return listed(of, plan, end, here), failed(label, "It would have begun at "+clocked(at)+" with the step “"+plan[first].Name+"”, which has passed."), mend(d, "Ready a day later", dayDial, d.At(dayDial)+1)
	case errors.Is(err, dough.ErrCircle):
		var order []string
		for i := range of {
			order = append(order, afterDial(i))
		}
		return listed(of, nil, end, here), failed(label, "The step “"+of[about].Name+"” waits for steps that wait for it in turn: a circle."), []leaves.Button{{Label: "Put them in order", Act: leaves.Reset(order...)}}
	}
	return listed(of, nil, end, here), failed(label, "The step “"+of[about].Name+"” has no length. We do not fill it in."), []leaves.Button{way("Set its length", Laboratory, planStepView, figure(about)), chosen("Leave it out", inDial(about), 0)}
}

// plan is when to begin so that the bread is there when it is wanted (FR-083).
func (b *Book) plan(d leaves.Reckoner) leaves.Leaf {
	draw, result, mending := b.reckoned(d, wholePlan)
	clock := func(v float64) string { m := int(v) * quarter; return fmt.Sprintf("%02d:%02d", m/hour, m%hour) }
	return worked{
		title: "Plan backwards", low: 640, draw: draw, bigs: result, head: bar("The steps", "tap one to change it"),
		set:  [][]leaves.Setting{{d.Setting(readyDial, "Ready at", clock), d.Setting(dayDial, "The day", daySaid)}},
		says: []leaves.Block{says("Every length is yours to set. The ones here are an example and no advice: your dough is ready when it looks and feels ready, not when a clock says so.")},
		no:   []string{"A beginning that has already passed.", "A step that waits for a later one: the circle is named.", "A length left empty: we do not fill it in."}, foot: append(mending, again(planDials()...)),
	}.leaf()
}

// planStep is one step of the plan: its length, what it comes after and whether it is in the plan.
func (b *Book) planStep(id string, d leaves.Reckoner) (leaves.Leaf, bool) {
	i, err := strconv.Atoi(id)
	if err != nil || i < 0 || i >= len(planned) {
		return leaves.Leaf{}, false
	}
	draw, result, _ := b.reckoned(d, i)
	after := func(v float64) string {
		if v == 0 {
			return "nothing"
		}
		return planned[int(v)-1].name
	}
	in := chosen("Take it in", inDial(i), 1)
	state := "left out of the plan"
	if d.At(inDial(i)) == 1 {
		in, state = chosen("Leave it out", inDial(i), 0), "in the plan"
	}
	set := [][]leaves.Setting{{d.Setting(lengthDial(i), "Its length", lasting)}, {d.Setting(afterDial(i), "It comes after", after)}}
	set[1][0].Limits = "nothing or any step"
	out := worked{
		title: "Step: " + planned[i].name, low: 640, draw: draw, bigs: result, head: bar(capital(planned[i].name), state), set: set,
		says: []leaves.Block{says("A step begins once the one it comes after has ended. Two steps can go on at the same time: heat the oven while the loaf rises again.")},
		no:   []string{"A length left empty: we do not fill it in.", "A step that waits for itself."}, foot: []leaves.Button{in, again(lengthDial(i), afterDial(i), inDial(i))},
	}.leaf()
	out.Middle = way("The plan", Laboratory, planView, "")
	at := func(n int) leaves.Act { return leaves.To(leaves.At(Laboratory, planStepView, figure(n))) }
	out.Arrows = true
	if i > 0 {
		out.Before = at(i - 1)
	}
	if i < len(planned)-1 {
		out.After = at(i + 1)
	}
	return out, true
}

// lasting is a length of time in hours and minutes.
func lasting(minutes float64) string {
	h, m := int(minutes)/hour, int(minutes)%hour
	switch {
	case h == 0:
		return figure(m) + " min"
	case m == 0:
		return figure(h) + " h"
	}
	return figure(h) + " h " + figure(m) + " min"
}

// listed are the steps down the page with the hours across, each step's bar where it is worked out. A tap on one opens it.
func listed(of []dough.Step, plan []dough.Planned, end, here int) leaves.Drawing {
	at := map[string]int{}
	first := end - day/2
	for i, p := range plan {
		at[p.Name] = p.At
		if i == 0 || p.At < first {
			first = p.At
		}
	}
	return func(r leaves.Room) (out []leaves.Mark) {
		const left, right, under, px, small, up, down, share, edge, drop, broad = 350, 40, 56, 40, 34, 4, 36, .6, 5, 44, 70
		foot := r.H - under
		each := foot / float64(len(of))
		every := hour
		for _, longer := range []int{2 * hour, 3 * hour, 6 * hour, day / 2, day} {
			if float64(end-first)/float64(every)*broad > r.W-left-right {
				every = longer
			}
		}
		lo := int(math.Floor(float64(first)/float64(every))) * every
		hi := int(math.Ceil(float64(end)/float64(every))) * every
		x := func(m int) float64 { return left + float64(m-lo)/float64(hi-lo)*(r.W-left-right) }
		for m := lo; m <= hi && len(plan) > 0; m += every {
			out = append(out, leaves.Line(x(m), 0, x(m), foot, 3, leaves.Grey), text(fmt.Sprintf("%02d", ((m%day)+day)%day/hour), x(m), foot+drop, small, leaves.Middle, leaves.Plain, 0))
		}
		for i, s := range of {
			y := each * float64(i)
			said := "left out"
			if s.On {
				said = lasting(float64(s.Minutes))
				if from, has := at[s.Name]; has {
					said += ", " + clocked(from)[:len("00:00")]
					out = append(out, leaves.Box(x(from), y+each*(1-share)/2, x(from+s.Minutes)-x(from), each*share, planned[i].fill, edge))
				}
			}
			out = append(out, text(s.Name, 0, y+each/2-up, px, leaves.Start, leaves.Bold, left-10), text(said, 0, y+each/2+down-4, small, leaves.Start, leaves.Plain, left-10))
			if i != here {
				out = append(out, leaves.Tap{Y: y, W: r.W, H: each, Act: leaves.To(leaves.At(Laboratory, planStepView, figure(i)))})
			}
		}
		return out
	}
}
