package dough

import "testing"

const (
	hour  = 60
	day   = 24 * hour
	early = -day // a now that no plan begins before
)

// night is the plan of the requirements: six steps, one after the other.
func night() []Step {
	out := []Step{{Name: "mix", Minutes: 20}, {Name: "rise", Minutes: 150}, {Name: "shape", Minutes: 20}, {Name: "rise again", Minutes: 75}, {Name: "bake", Minutes: 40}, {Name: "cool", Minutes: 60}}
	for i := range out {
		out[i].After, out[i].On = i-1, true
	}
	return out
}

// begins are the minutes that a plan's steps begin at.
func begins(of []Planned) (out []int) {
	for _, p := range of {
		out = append(out, p.At)
	}
	return out
}

func planned(t *testing.T, steps []Step, end int, want ...int) []Planned {
	t.Helper()
	got, err := Backwards(steps, end, early)
	if err != nil {
		t.Fatal(err)
	}
	if at := begins(got); len(at) != len(want) {
		t.Fatalf("begins at %v, not %v", at, want)
	}
	for i, at := range begins(got) {
		if at != want[i] {
			t.Errorf("%s begins at %d, not %d", got[i].Name, at, want[i])
		}
	}
	return got
}

// FR-083: a loaf cooled at 07:30 is begun at 01:25.
func TestAPlanIsCountedBackwards(t *testing.T) {
	t.Parallel()
	of := planned(t, night(), 7*hour+30, 85, 105, 255, 275, 350, 390)
	if at, step := Begins(of); at != hour+25 || step != 0 {
		t.Errorf("begins at %d with step %d", at, step)
	}
}

// FR-083, the research's own case: the oven is heated while the loaf rises again, each as late as it may.
func TestTwoStepsAtOnce(t *testing.T) {
	t.Parallel()
	steps := []Step{{Name: "mix", Minutes: 20, After: -1}, {Name: "bulk", Minutes: 180, After: 0}, {Name: "shape", Minutes: 20, After: 1}, {Name: "proof", Minutes: 60, After: 2}, {Name: "preheat", Minutes: 45, After: -1}, {Name: "bake", Minutes: 40, After: 3}, {Name: "cool", Minutes: 120, After: 5}}
	for i := range steps {
		steps[i].On = true
	}
	of := planned(t, steps, 8*hour, 40, 60, 240, 260, 435, 320, 360)
	if at, step := Begins(of[1:]); at != 60 || step != 0 {
		t.Errorf("begins at %d with step %d", at, step)
	}
}

// FR-083: a step left out leaves the ones after it where the one before it was.
func TestAStepLeftOut(t *testing.T) {
	t.Parallel()
	steps := night()
	steps[2].On = false
	of := planned(t, steps, 7*hour+30, 105, 125, 275, 350, 390)
	if of[2].After != 1 {
		t.Errorf("the second rise comes after %d", of[2].After)
	}
}

// FR-083: what cannot be planned is refused.
func TestPlansThatAreRefused(t *testing.T) {
	t.Parallel()
	steps := night()
	steps[1].Minutes = 0
	_, err := Backwards(steps, day, early)
	refused(t, "no length", err, ErrNoLength)
	steps = night()
	steps[0].After = 3
	_, err = Backwards(steps, day, early)
	refused(t, "a circle", err, ErrCircle)
	steps = night()
	steps[0].After, steps[0].On, steps[1].On = 1, false, false
	_, err = Backwards(steps, day, early)
	refused(t, "a circle of steps left out", err, ErrCircle)
	of, err := Backwards(night(), 7*hour+30, 2*hour)
	refused(t, "too late", err, ErrPassed)
	if len(of) != len(night()) {
		t.Errorf("%d steps of a plan that has passed", len(of))
	}
}
