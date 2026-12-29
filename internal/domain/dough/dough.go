// Package dough works out the sums of a bakery: shares of the flour, preferments, feedings, warmth, losses and two
// flours in one bag (REQUIREMENTS.md FR-073 to FR-084). What cannot be worked out is refused with its reason.
package dough

import (
	"errors"
	"math"
)

// Why a sum is refused.
var (
	ErrNoFlour    = errors.New("there is no flour")
	ErrFlourOver  = errors.New("the preferment holds more flour than the whole dough")
	ErrWaterOver  = errors.New("the preferment holds more water than the whole dough")
	ErrTooWarm    = errors.New("the water would be too warm for the yeast")
	ErrFrozen     = errors.New("the water would be at or below freezing")
	ErrNoDough    = errors.New("there is no dough")
	ErrNoLoaves   = errors.New("there are no loaves")
	ErrHeavier    = errors.New("the loaf is heavier than its dough")
	ErrNotBetween = errors.New("the protein is not between the two")
	ErrColder     = errors.New("the readings give mixing less than nothing")
	ErrNoCooling  = errors.New("the tap is no warmer than the water that is needed")
)

const (
	all = 100 // in percent

	// Yeast is wetted at 35 °C at the most, by the army manual's 95 °F.
	warmest  = 35.0
	freezing = 0.0

	// melting is how many degrees Celsius the heat that melts ice would warm as much water: 144 Fahrenheit
	// degrees, by the army manual.
	melting = 144 * 5.0 / 9

	ounce = 28.349523125 // grams, by definition
)

// Mix is a dough by its parts, in grams.
type Mix struct{ Flour, Water, Salt, Yeast float64 }

// All is what the parts weigh together.
func (m Mix) All() float64 { return m.Flour + m.Water + m.Salt + m.Yeast }

// Share is a part in percent of the flour.
func Share(part, flour float64) (float64, error) {
	if flour <= 0 {
		return 0, ErrNoFlour
	}
	return part / flour * all, nil
}

// Times is what every weight is multiplied by to go from some loaves to others.
func Times(now, wanted float64) (float64, error) {
	if now <= 0 || wanted <= 0 {
		return 0, ErrNoLoaves
	}
	return wanted / now, nil
}

// Tin is a tin by its sides within, in centimetres.
type Tin struct{ Long, Wide, High float64 }

// Holds is how much a tin holds, in cubic centimetres.
func (t Tin) Holds() float64 { return t.Long * t.Wide * t.High }

// Parted is a dough of which some is made ahead. FlourLeft and WaterLeft are what is still to add; one below
// nothing is by how much there is too much.
type Parted struct{ Flour, Water, FlourLeft, WaterLeft, Share float64 }

// Part takes a preferment out of a dough; hydration is its water in percent of its flour.
func Part(flour, water, preferment, hydration float64) (Parted, error) {
	if flour <= 0 {
		return Parted{}, ErrNoFlour
	}
	p := Parted{Flour: preferment / (1 + hydration/all)}
	p.Water = preferment - p.Flour
	p.FlourLeft, p.WaterLeft, p.Share = flour-p.Flour, water-p.Water, p.Flour/flour*all
	switch {
	case p.FlourLeft < 0:
		return p, ErrFlourOver
	case p.WaterLeft < 0:
		return p, ErrWaterOver
	}
	return p, nil
}

// Fed is a starter after a feeding: what was put in, what it weighs and its water in percent of its flour.
type Fed struct{ Flour, Water, All, Hydration float64 }

// Feed feeds a starter by parts of its own weight.
func Feed(kept, hydration, flourParts, waterParts float64) Fed {
	f := Fed{Flour: kept * flourParts, Water: kept * waterParts}
	flour := kept / (1 + hydration/all)
	f.All = kept + f.Flour + f.Water
	f.Hydration = (kept - flour + f.Water) / (flour + f.Flour) * all
	return f
}

// Water is how warm the water has to be, in degrees Celsius, for a dough of a wanted warmth: the wanted warmth as
// many times over as there are others, less the others. With the flour, the room and the mixing it is the army
// manual's rule; with a preferment beside them it is that rule carried one part further.
func Water(wanted float64, others ...float64) (float64, error) {
	t := wanted * float64(len(others))
	for _, o := range others {
		t -= o
	}
	switch {
	case t > warmest:
		return t, ErrTooWarm
	case t <= freezing:
		return t, ErrFrozen
	}
	return t, nil
}

// Mixing is how much mixing warmed a dough that was measured.
func Mixing(measured, flour, room, water float64) (float64, error) {
	const others = 3
	added := others*measured - flour - room - water
	if added < 0 {
		return 0, ErrColder
	}
	return added, nil
}

// Ice is how much of some water has to be ice, so that the rest from the tap comes to the warmth that is needed:
// the ice takes heat to melt and to warm, the tap's water gives it.
func Ice(water, tap, needed float64) (float64, error) {
	switch {
	case needed <= freezing:
		return 0, ErrFrozen
	case tap <= needed:
		return 0, ErrNoCooling
	}
	return water * (tap - needed) / (melting + tap - freezing), nil
}

// Lost is what a dough lost on its way to a loaf that has cooled, in percent.
func Lost(dough, loaf float64) (float64, error) {
	switch {
	case dough <= 0:
		return 0, ErrNoDough
	case loaf > dough:
		return 0, ErrHeavier
	}
	return (dough - loaf) / dough * all, nil
}

// Needed is the dough for some loaves of a weight once baked, by what is lost in percent.
func Needed(loaves, each, loss float64) float64 { return loaves * each / (1 - loss/all) }

// Cut cuts a dough into pieces of whole grams: how much each is and what is over.
func Cut(dough float64, pieces int) (each, over float64, err error) {
	if pieces <= 0 {
		return 0, 0, ErrNoLoaves
	}
	each = math.Floor(dough / float64(pieces))
	return each, dough - each*float64(pieces), nil
}

// Blend is the share of the first of two flours, from 0 to 1, in a mixture of a wanted protein.
func Blend(first, second, wanted float64) (float64, error) {
	if first == second || wanted < min(first, second) || wanted > max(first, second) {
		return 0, ErrNotBetween
	}
	return (wanted - second) / (first - second), nil
}

// Ounces are some grams in ounces and Grams the other way round.
func Ounces(grams float64) float64 { return grams / ounce }

// Grams are some ounces in grams.
func Grams(ounces float64) float64 { return ounces * ounce }

const (
	scale = 9.0 / 5
	zero  = 32
)

// Fahrenheit is a warmth in degrees Celsius on the other scale and Celsius the other way round.
func Fahrenheit(celsius float64) float64 { return celsius*scale + zero }

// Celsius is a warmth in degrees Fahrenheit on the other scale.
func Celsius(fahrenheit float64) float64 { return (fahrenheit - zero) / scale }
