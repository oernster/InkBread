// Package workshop is what the app knows of its recipes and of what goes wrong (REQUIREMENTS.md FR-063 to FR-067).
package workshop

import "slices"

// Part is one of a recipe that states its weights, in grams and in percent of the flour.
type Part struct {
	Name           string
	Grams, Percent float64
}

// Mix is what a recipe is chosen by, by its ID: what raises it and how it is cooked; empty where it names nothing. Parts are its weights,
// where it states those of its flour. Differs says that the recipe prints other percentages than its weights give, Frying that
// its fat is hot, Egg that it has an egg and Bath that it weighs what the bread is boiled or fried in, which is no part.
type Mix struct {
	ID, Raised                    string
	Cooked                        []string
	Parts                         []Part
	Weighed, Differs, Frying, Egg bool
	Bath                          bool
}

// Mixes are those of all the recipes.
type Mixes []*Mix

// One is that of a recipe; an empty one where there is none.
func (m Mixes) One(id string) *Mix {
	if i := slices.IndexFunc(m, func(x *Mix) bool { return x.ID == id }); i >= 0 {
		return m[i]
	}
	return &Mix{ID: id}
}

// Is says whether a recipe is raised and cooked so; an empty word is any.
func (m *Mix) Is(raised, cooked string) bool {
	return (raised == "" || m.Raised == raised) && (cooked == "" || slices.Contains(m.Cooked, cooked))
}

// Cause is one in the manual's words, with the sorts of cause it is put under, by their places in the app's list.
type Cause struct {
	Words string
	Sorts []int
}

// Fault is one with its causes and the paragraph of the manual that has them.
type Fault struct {
	ID, Paragraph string
	Causes        []Cause
}

// Names says whether the manual names a cause of a sort for a fault.
func (f *Fault) Names(sort int) bool {
	return slices.ContainsFunc(f.Causes, func(c Cause) bool { return slices.Contains(c.Sorts, sort) })
}

// Faults are all of them.
type Faults []*Fault

// One is a fault by its ID; nil for none.
func (f Faults) One(id string) *Fault {
	if i := slices.IndexFunc(f, func(x *Fault) bool { return x.ID == id }); i >= 0 {
		return f[i]
	}
	return nil
}

// Causes is how many causes there are in all.
func (f Faults) Causes() (n int) {
	for _, x := range f {
		n += len(x.Causes)
	}
	return n
}

// Of are the faults that have a cause of a sort.
func (f Faults) Of(sort int) (out Faults) {
	for _, x := range f {
		if x.Names(sort) {
			out = append(out, x)
		}
	}
	return out
}

// Most are the sorts, from 0 up to many, from the one that most faults have to the one that fewest have.
func (f Faults) Most(many int) []int {
	out := make([]int, many)
	for i := range out {
		out[i] = i
	}
	slices.SortStableFunc(out, func(a, b int) int { return len(f.Of(b)) - len(f.Of(a)) })
	return out
}
