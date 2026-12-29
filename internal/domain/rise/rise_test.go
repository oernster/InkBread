package rise

import (
	"slices"
	"testing"
)

// Marks are read back as they were written, in the order of time; what is no mark is left out.
func TestMarksAreReadBack(t *testing.T) {
	t.Parallel()
	const written = "0 min 4.2 cm, 150 min 5.5 cm"
	for _, c := range []struct{ given, wanted string }{
		{written, written}, {"150 min 5.5 cm, 0 min 4.2 cm", written}, {"", ""}, {"0 min 4.2 cm, soon, -5 min 3 cm, 9 min 0 cm, 9 min +Inf cm", "0 min 4.2 cm"}, {"60 min 4 cm, 60 min 5 cm", "60 min 5 cm"},
	} {
		if got := Read(c.given).String(); got != c.wanted {
			t.Errorf("%q is read as %q, not %q", c.given, got, c.wanted)
		}
	}
}

// How far it rose is told of marks alone and only from a height at the feeding.
func TestHowFarItRose(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		of    Marks
		times float64
		known bool
	}{
		{Marks{{0, 4}, {120, 6}, {360, 9}, {480, 8}}, 2.25, true}, {Marks{{60, 4}, {120, 8}}, 0, false}, {Marks{{0, 4}}, 0, false}, {nil, 0, false}, {Marks{{0, 4}, {60, 3}}, 1, true},
	} {
		if times, known := c.of.Times(); times != c.times || known != c.known {
			t.Errorf("%v rose %v times, %v; wanted %v, %v", c.of, times, known, c.times, c.known)
		}
	}
	if top, has := (Marks{{0, 4}, {60, 9}, {120, 9}}).Highest(); top.Minute != 60 || !has {
		t.Errorf("the highest is at %d, %v", top.Minute, has)
	}
}

// A stretch as long as is allowed is no gap; a longer one is. Taking a mark out opens one.
func TestGaps(t *testing.T) {
	t.Parallel()
	m := Marks{{0, 4}, {120, 6}, {241, 9}, {300, 8}}
	if got := m.Gaps(120); !slices.Equal(got, []Gap{{120, 241}}) {
		t.Errorf("the gaps are %v", got)
	}
	if got := m.Without(120).Gaps(120); !slices.Equal(got, []Gap{{0, 241}}) {
		t.Errorf("without a mark the gaps are %v", got)
	}
	if len(m) != 4 {
		t.Error("taking a mark out changed the marks it was taken from")
	}
}
