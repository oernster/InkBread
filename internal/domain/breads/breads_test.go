package breads

import (
	"slices"
	"testing"
)

// some are four breads: one of which no source gives anything but its name stands among them.
var some = List{
	{ID: "a", Name: "A", Kind: "loaf", Leaven: []string{"sourdough"}, Grain: []string{"rye"}, Cooked: []string{"oven"}, Lands: []string{"DE", "PL"}},
	{ID: "b", Name: "B", Kind: "flatbread", Grain: []string{"wheat", "rye"}, Cooked: []string{"pan"}, Lands: []string{"IN"}},
	{ID: "c", Name: "C"},
	{ID: "d", Name: "D", Kind: "loaf", Leaven: []string{"yeast", "sourdough"}, Grain: []string{"wheat"}, Cooked: []string{"oven"}, Lands: []string{"DE"}},
}

func ids(l List) (out string) {
	for _, b := range l {
		out += b.ID
	}
	return out
}

// FR-024, FR-025: choosing by what a bread is, with what has to go where nothing is left.
func TestChoosing(t *testing.T) {
	t.Parallel()
	sour, rye, pan := Pick{Raised, "sourdough"}, Pick{Grain, "rye"}, Pick{Cooked, "pan"}
	for want, picks := range map[string][]Pick{"abcd": nil, "ad": {sour}, "a": {sour, rye}, "": {sour, rye, pan}, "b": {rye, pan}, "ab": {rye}} {
		if got := ids(some.Chosen(picks...)); got != want {
			t.Errorf("%v chooses %q, not %q", picks, got, want)
		}
	}
	if best, left := some.Without([]Pick{sour, rye, pan}); best != sour || left != 1 {
		t.Errorf("without %v there are %d", best, left)
	}
	if got := some.Unknown(Raised); got != 2 {
		t.Errorf("of %d no source gives what raises them", got)
	}
	if got := some[0].Of(Kind); !slices.Equal(got, []string{"loaf"}) {
		t.Errorf("its kind is %v", got)
	}
}

// FR-023: sorted by each thing, what is not known last.
func TestSorting(t *testing.T) {
	t.Parallel()
	named := func(land string) string {
		return map[string]string{"DE": "Germany", "IN": "India", "PL": "Poland"}[land]
	}
	for by, want := range map[By]string{ByName: "abcd", ByKind: "badc", ByLand: "adbc", ByGrain: "abdc"} {
		if got := ids(some.Sorted(by, named)); got != want {
			t.Errorf("by %d they stand as %s, not %s", by, got, want)
		}
	}
}

// FR-030, FR-032: a bread by its ID, the breads of a country and whether two differ.
func TestFinding(t *testing.T) {
	t.Parallel()
	if some.One("b") != some[1] || some.One("none") != nil {
		t.Error("a bread is not found by its ID")
	}
	if got := ids(some.Told("DE")); got != "ad" {
		t.Errorf("Germany has %q", got)
	}
	if !Differ([]string{"x", "x", "y"}) || Differ([]string{"x", "x"}) {
		t.Error("a line differs where it does not")
	}
}
