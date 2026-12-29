// Package world is what the app knows of customs, places and protected names (REQUIREMENTS.md FR-031 to FR-036).
package world

import (
	"cmp"
	"slices"
)

// Custom is one with what it is for. Day is where it stands in the year, the month times 100 with the day; 0 for one that is not of a day.
// Own is its name in its own Tongue.
type Custom struct {
	ID, Class, Occasion, Own, Tongue string
	Day                              int
	Lands                            []string
}

// Customs are all of them.
type Customs []*Custom

// One is a custom by its ID; nil for none.
func (c Customs) One(id string) *Custom {
	if i := slices.IndexFunc(c, func(x *Custom) bool { return x.ID == id }); i >= 0 {
		return c[i]
	}
	return nil
}

// Of are those of a class.
func (c Customs) Of(class string) Customs {
	return c.where(func(x *Custom) bool { return x.Class == class })
}

// In are those of a country, by the name the source gives it.
func (c Customs) In(land string) Customs {
	return c.where(func(x *Custom) bool { return slices.Contains(x.Lands, land) })
}

// Through are those of a day, through the year.
func (c Customs) Through() Customs {
	of := c.where(func(x *Custom) bool { return x.Day > 0 })
	slices.SortStableFunc(of, func(a, b *Custom) int { return cmp.Compare(a.Day, b.Day) })
	return of
}

// Lands are the countries that a custom is told of in, by name.
func (c Customs) Lands() (out []string) {
	for _, x := range c {
		out = append(out, x.Lands...)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

func (c Customs) where(holds func(*Custom) bool) (out Customs) {
	for _, x := range c {
		if holds(x) {
			out = append(out, x)
		}
	}
	return out
}

// Spot is a place on the map and what it is the place of, such as "bread/sangak".
type Spot struct {
	Of, Name string
	Lat, Lon float64
}

// Name is one in the register of the European Union. Own is it in its own letters where those are not ours, Bread
// the page of the bread; empty for none.
type Name struct {
	Name, Own, Kind, Status, Bread string
	Lands                          []string
	Year                           int
}

// Registered is the status of a name that is protected; any other was asked for.
const Registered = "registered"

// Names are all of them.
type Names []Name

// Of are those of a status.
func (n Names) Of(status string) (out Names) {
	for _, x := range n {
		if x.Status == status {
			out = append(out, x)
		}
	}
	return out
}

// Lands is how many countries have one.
func (n Names) Lands() int {
	seen := map[string]bool{}
	for _, x := range n {
		for _, l := range x.Lands {
			seen[l] = true
		}
	}
	return len(seen)
}
