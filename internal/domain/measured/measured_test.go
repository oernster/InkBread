package measured

import (
	"testing"

	"remarkablepro-common/domain/harvests"
)

// FR-048, FR-055: between two points a curve goes straight; beyond its ends it stays.
func TestCurves(t *testing.T) {
	t.Parallel()
	s := Sets{Curves: []Curve{{ID: "rise", X: []float64{0, 10, 20}, Y: []float64{1, 3, 2}}}}
	for x, want := range map[float64]float64{-5: 1, 0: 1, 5: 2, 10: 3, 15: 2.5, 20: 2, 99: 2} {
		if got := s.Curve("rise").At(x); got != want {
			t.Errorf("at %v it is %v, not %v", x, got, want)
		}
	}
	if none := s.Curve("none"); len(none.X) > 0 {
		t.Errorf("a curve of nothing: %v", none)
	}
}

// FR-048: what a dough made is what it kept and what it lost.
func TestGas(t *testing.T) {
	t.Parallel()
	if got := (Gas{Kept: 1000, Lost: 250}).Made(); got != 1250 {
		t.Errorf("made %v", got)
	}
}

// FR-042: a harvest with its last year and whether a country gave the figure itself.
func TestHarvests(t *testing.T) {
	t.Parallel()
	crops := []*Crop{{ID: "none"}, {ID: "wheat", Grain: "wheat", World: harvests.Series{Years: []int{1961, 2024}, Values: []float64{222, 799}}}}
	if year, value := Of(crops, "wheat").Last(); year != 2024 || value != 799 {
		t.Errorf("the last is %v in %d", value, year)
	}
	if Of(crops, "") != nil || Of(crops, "spelt") != nil {
		t.Error("a harvest of no grain")
	}
	if !(Row{Flag: "A"}).Official() || (Row{Flag: "E"}).Official() {
		t.Error("an estimate counts as official")
	}
}
