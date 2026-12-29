package workshop

import (
	"slices"
	"testing"
)

// FR-063: a recipe by what raises it and how it is cooked.
func TestRecipes(t *testing.T) {
	t.Parallel()
	of := Mixes{{ID: "a", Raised: "yeast", Cooked: []string{"oven", "pan"}}, {ID: "b"}}
	a := of.One("a")
	for _, c := range []struct {
		raised, cooked string
		want           bool
	}{{"", "", true}, {"yeast", "pan", true}, {"yeast", "fried", false}, {"soda", "", false}} {
		if got := a.Is(c.raised, c.cooked); got != c.want {
			t.Errorf("it is raised by %q and cooked by %q: %v", c.raised, c.cooked, got)
		}
	}
	if none := of.One("none"); none.ID != "none" || none.Weighed {
		t.Errorf("a recipe there is not is %+v", none)
	}
}

// FR-066, FR-067: faults by their causes and causes by how many faults they have.
func TestFaults(t *testing.T) {
	t.Parallel()
	of := Faults{{ID: "a", Causes: []Cause{{Sorts: []int{1}}, {Sorts: []int{2, 1}}}}, {ID: "b", Causes: []Cause{{Sorts: []int{2}}}}, {ID: "c", Causes: []Cause{{Sorts: []int{2}}}}}
	if of.One("b") != of[1] || of.One("none") != nil {
		t.Error("a fault is not found by its ID")
	}
	if of.Causes() != 4 || len(of.Of(2)) != 3 || len(of.Of(0)) != 0 {
		t.Errorf("%d causes, %d faults with one", of.Causes(), len(of.Of(2)))
	}
	if got := of.Most(3); !slices.Equal(got, []int{2, 1, 0}) {
		t.Errorf("the causes stand as %v", got)
	}
}
