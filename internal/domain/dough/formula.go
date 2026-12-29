package dough

import "errors"

// ErrUnweighed is a flour whose weight is not known: no share of all the flour can then be told.
var ErrUnweighed = errors.New("a flour has no weight")

// Portion is one of a formula in grams. Weighed says that its weight is known, Flour that it counts as flour.
type Portion struct {
	Grams          float64
	Weighed, Flour bool
}

// Percents are the parts of a formula in percent of all its flour, which is 100 together, in their order. One
// without a weight has 0 there; its Weighed says so.
func Percents(of []Portion) ([]float64, error) {
	flour := 0.0
	for _, p := range of {
		if p.Flour && !p.Weighed {
			return nil, ErrUnweighed
		}
		if p.Flour {
			flour += p.Grams
		}
	}
	out := make([]float64, len(of))
	for i, p := range of {
		if !p.Weighed {
			continue
		}
		var err error
		if out[i], err = Share(p.Grams, flour); err != nil {
			return nil, err
		}
	}
	if flour <= 0 {
		return nil, ErrNoFlour
	}
	return out, nil
}

// Phase is one of a bake in minutes: as it was planned and as long as it took. 0 is not known.
type Phase struct{ Planned, Took int }

// Lasted adds up what is known of some phases by one of their lengths; missing are the places of those that
// are not known.
func Lasted(of []Phase, length func(Phase) int) (minutes int, missing []int) {
	for i, p := range of {
		if m := length(p); m > 0 {
			minutes += m
		} else {
			missing = append(missing, i)
		}
	}
	return minutes, missing
}
