// Package measured is what studies and FAO measured, as they print it (REQUIREMENTS.md FR-040, FR-042, FR-048 and
// FR-051 to FR-059).
package measured

import (
	"slices"

	"remarkablepro-common/domain/harvests"
)

// Gas is what a dough with some salt, in percent of its flour, kept and lost of its gas, in millilitres.
type Gas struct{ Salt, Kept, Lost float64 }

// Made is the gas a dough made: what it kept and what it lost.
func (g Gas) Made() float64 { return g.Kept + g.Lost }

// Loaf is the volume of a loaf with some salt, in millilitres a gram.
type Loaf struct{ Salt, Volume, Spread float64 }

// Sour is one sourdough of a bakery: how sour it is and how many lactic acid bacteria one gram holds, as a power
// of ten.
type Sour struct {
	Bakery, Name string
	PH, Count    float64
}

// Class is a class of flour with its strength and its protein.
type Class struct {
	Name              string
	Strength, Protein float64
}

// Firming is how fast a bread grew firm in one way of keeping.
type Firming struct {
	Name         string
	Rate, Spread float64
}

// Wheat is one of the wheats of a trial, in percent of the dry grain.
type Wheat struct {
	Name                   string
	Protein, Starch, Fibre float64
}

// Core is how long an oven of some warmth took until the middle of a loaf had another.
type Core struct {
	Oven, Middle int
	Minutes      float64
}

// Curve is a line read off a figure.
type Curve struct {
	ID   string
	X, Y []float64
}

// At is a curve's height at a point along it, between the points that were read; the first and the last hold beyond it.
func (c Curve) At(x float64) float64 {
	last := len(c.X) - 1
	switch {
	case x <= c.X[0]:
		return c.Y[0]
	case x >= c.X[last]:
		return c.Y[last]
	}
	i, _ := slices.BinarySearch(c.X, x)
	return c.Y[i-1] + (c.Y[i]-c.Y[i-1])*(x-c.X[i-1])/(c.X[i]-c.X[i-1])
}

// Heat is what happens at a warmth or between two, where and who says so.
type Heat struct {
	Least, Most      float64
	Where, What, Who string
}

// Stop is a mill on the road from stone to roller with the age of its kind.
type Stop struct{ ID, Age, Name string }

// Early is something known from before farming or soon after it, in years, below 0 before Christ.
type Early struct {
	Name, When, Moment string
	From, To           int
}

// Added is what a law has put into flour and how much of it.
type Added struct{ Name, Value string }

// Sets are all of them; NoPH is how many sourdoughs of the trial have no pH in its table.
type Sets struct {
	NoPH    int
	Gas     []Gas
	Loaves  []Loaf
	Sour    []Sour
	Classes []Class
	Firming []Firming
	Wheats  []Wheat
	Core    []Core
	Curves  []Curve
	Heats   []Heat
	Mills   []Stop
	Early   []Early
	Added   []Added
}

// Curve is a line by its ID; one with no points for none.
func (s *Sets) Curve(id string) Curve {
	for _, c := range s.Curves {
		if c.ID == id {
			return c
		}
	}
	return Curve{}
}

// Row is what a country harvested of a crop, in tonnes, in the last year FAO gives. A country with no outline has no code.
type Row struct {
	Code, Name string
	Value      float64
	Flag       string
}

// Official says that a figure is one of the country's own.
func (r Row) Official() bool { return r.Flag == string(rune(harvests.Official)) }

// Crop is one of FAO's: the whole world by year and each country in the last. Grain is the page of the grain; empty
// for none.
type Crop struct {
	ID, Name, Item, Grain string
	World                 harvests.Series
	Lands                 []Row
}

// Last is the last year with a figure and what the world harvested in it.
func (c *Crop) Last() (year int, value float64) {
	n := len(c.World.Years) - 1
	return c.World.Years[n], c.World.Values[n]
}

// Of is a crop by the page of its grain; nil for none.
func Of(crops []*Crop, grain string) *Crop {
	if i := slices.IndexFunc(crops, func(c *Crop) bool { return grain != "" && c.Grain == grain }); i >= 0 {
		return crops[i]
	}
	return nil
}
