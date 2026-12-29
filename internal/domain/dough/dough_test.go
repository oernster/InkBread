package dough

import (
	"errors"
	"math"
	"testing"
)

const near = 1e-9

func same(t *testing.T, what string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > near*max(1, math.Abs(want)) {
		t.Errorf("%s: %v, not %v", what, got, want)
	}
}

func refused(t *testing.T, what string, err, want error) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Errorf("%s: answered %v, not %v", what, err, want)
	}
}

// Every case below is one of the research, worked out in two ways apart from the app (NFR-ACCURATE-002). A
// figure that does not end is written as its fraction.

// FR-074: the percentages of a dough.
func TestShares(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ part, flour, want float64 }{{350, 500, 70}, {10, 500, 2}, {7.5, 600, 1.25}, {0, 500, 0}} {
		got, err := Share(c.part, c.flour)
		refused(t, "a share", err, nil)
		same(t, "a share", got, c.want)
	}
	_, err := Share(10, 0)
	refused(t, "no flour", err, ErrNoFlour)
	same(t, "a dough", Mix{Flour: 500, Water: 350, Salt: 10, Yeast: 5}.All(), 865)
}

// FR-075: other batches, other loaves and what a tin holds.
func TestTimes(t *testing.T) {
	t.Parallel()
	got, err := Times(2, 3)
	refused(t, "three for two", err, nil)
	same(t, "three for two", got, 1.5)
	for _, c := range [][2]float64{{0, 3}, {2, 0}, {-1, 1}} {
		_, err := Times(c[0], c[1])
		refused(t, "no loaves", err, ErrNoLoaves)
	}
	same(t, "a tin", Tin{Long: 23, Wide: 13, High: 7}.Holds(), 2093)
}

// FR-076: what a preferment holds and what is still to add.
func TestAPrefermentIsPartOfTheDough(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ flour, water, preferment, hydration, flourLeft, waterLeft, share float64 }{
		{500, 350, 100, 100, 450, 300, 10}, {1000, 680, 300, 60, 812.5, 567.5, 18.75}, {600, 450, 240, 125, 1480. / 3, 950. / 3, 160. / 9},
	} {
		p, err := Part(c.flour, c.water, c.preferment, c.hydration)
		refused(t, "a preferment", err, nil)
		same(t, "flour to add", p.FlourLeft, c.flourLeft)
		same(t, "water to add", p.WaterLeft, c.waterLeft)
		same(t, "its share", p.Share, c.share)
		same(t, "what it holds", p.Flour+p.Water, c.preferment)
	}
	_, err := Part(0, 350, 100, 100)
	refused(t, "no flour", err, ErrNoFlour)
	p, err := Part(500, 350, 800, 100)
	refused(t, "too much water", err, ErrWaterOver)
	same(t, "too much water", p.WaterLeft, -50)
	p, err = Part(300, 700, 800, 100)
	refused(t, "too much flour", err, ErrFlourOver)
	same(t, "too much flour", p.FlourLeft, -100)
}

// FR-077: feeding a starter by parts.
func TestFeeding(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ kept, hydration, flour, water, all, after float64 }{
		{20, 100, 2, 2, 100, 100}, {20, 100, 5, 5, 220, 100}, {30, 50, 2, 2, 150, 87.5}, {10, 125, 10, 6, 170, 2950. / 47},
	} {
		f := Feed(c.kept, c.hydration, c.flour, c.water)
		same(t, "flour", f.Flour, c.kept*c.flour)
		same(t, "water", f.Water, c.kept*c.water)
		same(t, "all", f.All, c.all)
		same(t, "its water in percent", f.Hydration, c.after)
	}
}

// FR-078, FR-079: how warm the water has to be, whether or not a preferment goes in; what mixing gave too.
func TestWarmth(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		wanted float64
		others []float64
		want   float64
	}{
		{26, []float64{22, 21, 6}, 29}, {25, []float64{20, 19, 12}, 24}, {24, []float64{28, 26, 10}, 8}, {26, []float64{22, 21, 24, 6}, 31}, {25, []float64{20, 19, 26, 12}, 23},
	} {
		got, err := Water(c.wanted, c.others...)
		refused(t, "the water", err, nil)
		same(t, "the water", got, c.want)
	}
	got, err := Water(27, 24, 23, 5, 8)
	refused(t, "too warm", err, ErrTooWarm)
	same(t, "too warm", got, 48)
	got, err = Water(20, 26, 24, 10)
	refused(t, "freezing", err, ErrFrozen)
	same(t, "freezing", got, 0)
	for _, c := range []struct{ measured, flour, room, water, want float64 }{{26, 21, 22, 29, 6}, {25, 20, 21, 27, 7}} {
		got, err := Mixing(c.measured, c.flour, c.room, c.water)
		refused(t, "mixing", err, nil)
		same(t, "mixing", got, c.want)
	}
	_, err = Mixing(20, 21, 22, 29)
	refused(t, "colder than its parts", err, ErrColder)
}

// FR-084: ice in the place of some of the water. The research has the cases in degrees Fahrenheit.
func TestIce(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ water, tap, needed, want float64 }{{60, 75, 48, 60 * 27. / 187}, {650, 70, 50, 650 * 20. / 182}, {100, 80, 60, 100 * 20. / 192}} {
		got, err := Ice(c.water, Celsius(c.tap), Celsius(c.needed))
		refused(t, "ice", err, nil)
		same(t, "ice", got, c.want)
	}
	_, err := Ice(100, 20, 0)
	refused(t, "freezing", err, ErrFrozen)
	_, err = Ice(100, 10, 10)
	refused(t, "a cold tap", err, ErrNoCooling)
}

// FR-080: what is lost in baking, the dough for it and cutting it.
func TestLossAndCutting(t *testing.T) {
	t.Parallel()
	for _, c := range [][3]float64{{150, 132, 12}, {900, 792, 12}, {18, 16, 100. / 9}} {
		got, err := Lost(c[0], c[1])
		refused(t, "a loss", err, nil)
		same(t, "a loss", got, c[2])
	}
	_, err := Lost(0, 0)
	refused(t, "no dough", err, ErrNoDough)
	_, err = Lost(100, 101)
	refused(t, "a heavier loaf", err, ErrHeavier)
	for _, c := range [][4]float64{{600, 1, 12, 7500. / 11}, {2, 800, 15, 32000. / 17}, {12, 60, 10, 800}} {
		same(t, "the dough", Needed(c[0], c[1], c[2]), c[3])
	}
	each, over, err := Cut(860, 3)
	refused(t, "three pieces", err, nil)
	same(t, "a piece", each, 286)
	same(t, "what is over", over, 2)
	_, _, err = Cut(860, 0)
	refused(t, "no pieces", err, ErrNoLoaves)
}

// FR-081: two flours in one bag.
func TestBlend(t *testing.T) {
	t.Parallel()
	for _, c := range [][4]float64{{12, 9, 11, 2. / 3}, {14.2, 11.3, 12.5, 12. / 29}, {11.3, 9.1, 10, 9. / 22}, {9, 12, 11, 1. / 3}} {
		got, err := Blend(c[0], c[1], c[2])
		refused(t, "a blend", err, nil)
		same(t, "a blend", got, c[3])
	}
	for _, c := range [][3]float64{{12, 12, 12}, {12, 9, 8}, {12, 9, 13}} {
		_, err := Blend(c[0], c[1], c[2])
		refused(t, "out of reach", err, ErrNotBetween)
	}
}

// FR-082: grams with ounces and the two scales of warmth.
func TestUnits(t *testing.T) {
	t.Parallel()
	same(t, "eighteen ounces", Grams(18), 510.29141625)
	same(t, "there and back", Ounces(Grams(9)), 9)
	for _, c := range [][2]float64{{450, 2090. / 9}, {212, 100}, {80, 80. / 3}, {-40, -40}} {
		same(t, "Celsius", Celsius(c[0]), c[1])
		same(t, "Fahrenheit", Fahrenheit(c[1]), c[0])
	}
}
