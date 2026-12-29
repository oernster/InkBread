// Package breads is the breads by what raises them, their grain, how they are cooked and their kind: choosing,
// sorting and setting side by side (REQUIREMENTS.md FR-022 to FR-030).
package breads

import (
	"cmp"
	"slices"
)

// Protection is a name the register of the European Union protects or was asked to protect.
type Protection struct{ Kind, Since, Status string }

// Bread is one of them. What no source gives is empty. Lands are the countries it is told of in, by their
// letters; Grains the pages of its grains. Full is a page with all its facts, Beside a neighbour of bread and Shape what our
// own eye saw in its photograph.
type Bread struct {
	ID, Name, Kind, Shape   string
	Full, Beside, Unsettled bool
	Leaven, Cooked, Grain   []string
	Lands, Grains           []string
	Protected               *Protection
}

// Field is what a bread is chosen by.
type Field int

// The fields, in the order of the page that chooses.
const (
	Raised Field = iota
	Grain
	Cooked
	Kind
)

// Fields are all of them.
var Fields = []Field{Raised, Grain, Cooked, Kind}

// Of are a bread's own of a field; nil where no source says.
func (b *Bread) Of(f Field) []string {
	return [][]string{b.Leaven, b.Grain, b.Cooked, {b.Kind}}[f]
}

// Pick is one box that is tapped.
type Pick struct {
	Field Field
	Of    string
}

// List is the breads by name.
type List []*Bread

// One is a bread by its ID; nil for none.
func (l List) One(id string) *Bread {
	if i := slices.IndexFunc(l, func(b *Bread) bool { return b.ID == id }); i >= 0 {
		return l[i]
	}
	return nil
}

// Where are the breads that something holds for.
func (l List) Where(holds func(*Bread) bool) (out List) {
	for _, b := range l {
		if holds(b) {
			out = append(out, b)
		}
	}
	return out
}

// Chosen are the breads that have every pick.
func (l List) Chosen(picks ...Pick) List {
	return l.Where(func(b *Bread) bool {
		return !slices.ContainsFunc(picks, func(p Pick) bool { return !slices.Contains(b.Of(p.Field), p.Of) })
	})
}

// Unknown is of how many breads no source gives a field.
func (l List) Unknown(f Field) int {
	return len(l.Where(func(b *Bread) bool { return len(b.Of(f)) == 0 }))
}

// Told are the breads that are told of in a country.
func (l List) Told(land string) List {
	return l.Where(func(b *Bread) bool { return slices.Contains(b.Lands, land) })
}

// Without is the pick whose taking away leaves the most breads, with how many those are.
func (l List) Without(picks []Pick) (best Pick, left int) {
	for i, p := range picks {
		if n := len(l.Chosen(slices.Delete(slices.Clone(picks), i, i+1)...)); i == 0 || n > left {
			best, left = p, n
		}
	}
	return best, left
}

// By is what a list is sorted by.
type By int

// The ways to sort.
const (
	ByName By = iota
	ByKind
	ByLand
	ByGrain
)

// Sorted is the list sorted; a bread of which no source gives it stands last. named is what a country is called.
func (l List) Sorted(by By, named func(land string) string) List {
	key := func(b *Bread) string { return l.first(b, by, named) }
	return slices.SortedStableFunc(slices.Values(l), func(a, b *Bread) int {
		x, y := key(a), key(b)
		if (x == "") != (y == "") {
			return cmp.Compare(y, x)
		}
		return cmp.Compare(x, y)
	})
}

// first is what a bread is sorted by, the first where it has more; empty where no source says.
func (List) first(b *Bread, by By, named func(string) string) string {
	of := [][]string{nil, {b.Kind}, b.Lands, b.Grain}[by]
	if len(of) == 0 {
		return ""
	}
	if by == ByLand {
		return named(of[0])
	}
	return of[0]
}

// Differ says whether some breads differ in a line.
func Differ(line []string) bool {
	return slices.ContainsFunc(line, func(s string) bool { return s != line[0] })
}
