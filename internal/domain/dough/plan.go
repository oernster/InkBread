package dough

import (
	"errors"
	"fmt"
)

// Why a plan is refused.
var (
	ErrNoLength = errors.New("a step has no length")
	ErrCircle   = errors.New("the steps wait for one another")
	ErrPassed   = errors.New("the beginning has passed")
)

// Step is one of a plan: how many minutes it takes and the step it comes after, by its place in the plan; below 0
// for none. One left out is On false: what came after it comes after the step before it.
type Step struct {
	Name    string
	Minutes int
	After   int
	On      bool
}

// Planned is a step with the minute it begins at, counted from the midnight that the plan's end is counted from.
type Planned struct {
	Step
	At int
}

// Backwards is when each step begins, as late as the steps after it allow, so that the last ends at a minute. A plan that begins
// before now is refused with its steps still given.
func Backwards(steps []Step, end, now int) ([]Planned, error) {
	after := make([]int, len(steps))
	for i, s := range steps {
		if !s.On {
			continue
		}
		if s.Minutes <= 0 {
			return nil, fmt.Errorf("%s: %w", s.Name, ErrNoLength)
		}
		n, met := s.After, 0
		for n >= 0 && !steps[n].On { // a step left out stands for the one before it
			if met++; met > len(steps) {
				return nil, fmt.Errorf("%s: %w", s.Name, ErrCircle)
			}
			n = steps[n].After
		}
		after[i] = n
	}
	for i, s := range steps {
		met := 0
		for n := i; s.On && n >= 0; n = after[n] {
			if met++; met > len(steps) {
				return nil, fmt.Errorf("%s: %w", s.Name, ErrCircle)
			}
		}
	}
	const none = -1
	ends, first := make([]int, len(steps)), end
	for i := range ends {
		ends[i] = end
	}
	var begin func(i int) int
	begin = func(i int) int {
		for k, s := range steps {
			if s.On && k != i && after[k] == i {
				ends[i] = min(ends[i], begin(k))
			}
		}
		return ends[i] - steps[i].Minutes
	}
	var out []Planned
	for i, s := range steps {
		if s.On {
			at := begin(i)
			first = min(first, at)
			s.After = max(after[i], none)
			out = append(out, Planned{Step: s, At: at})
		}
	}
	if first < now {
		return out, ErrPassed
	}
	return out, nil
}

// Begins is the minute a plan begins at and where in it the step stands that begins it.
func Begins(of []Planned) (at, step int) {
	for i, p := range of {
		if i == 0 || p.At < at {
			at, step = p.At, i
		}
	}
	return at, step
}
