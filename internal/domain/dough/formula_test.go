package dough

import (
	"errors"
	"slices"
	"testing"
)

// Two flours are 100 together; what has no weight is passed over unless it is a flour.
func TestPercents(t *testing.T) {
	t.Parallel()
	white, rye := Portion{400, true, true}, Portion{100, true, true}
	for name, c := range map[string]struct {
		of     []Portion
		wanted []float64
		err    error
	}{
		"two flours":        {[]Portion{white, rye, {360, true, false}, {10, true, false}}, []float64{80, 20, 72, 2}, nil},
		"salt not weighed":  {[]Portion{white, {0, false, false}, {300, true, false}}, []float64{100, 0, 75}, nil},
		"flour not weighed": {[]Portion{white, {0, false, true}}, nil, ErrUnweighed},
		"no flour":          {[]Portion{{300, true, false}}, nil, ErrNoFlour},
		"nothing weighed":   {[]Portion{{0, false, false}}, nil, ErrNoFlour},
		"nothing":           {nil, nil, ErrNoFlour},
	} {
		if got, err := Percents(c.of); !slices.Equal(got, c.wanted) || !errors.Is(err, c.err) {
			t.Errorf("%s: %v, %v; wanted %v, %v", name, got, err, c.wanted, c.err)
		}
	}
}

// A phase nobody timed is named and adds nothing.
func TestLasted(t *testing.T) {
	t.Parallel()
	of := []Phase{{15, 20}, {120, 0}, {0, 45}}
	if m, missing := Lasted(of, func(p Phase) int { return p.Took }); m != 65 || !slices.Equal(missing, []int{1}) {
		t.Errorf("it took %d without %v", m, missing)
	}
	if m, missing := Lasted(of, func(p Phase) int { return p.Planned }); m != 135 || !slices.Equal(missing, []int{2}) {
		t.Errorf("%d were planned without %v", m, missing)
	}
}
