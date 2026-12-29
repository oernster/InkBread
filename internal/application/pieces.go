package application

import (
	"slices"
	"strconv"
	"strings"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/told"
)

// both are the blocks of a page that has the same in one column of the landscape layout as in the portrait
// one.
func both(of leaves.Leaf, blocks ...leaves.Block) leaves.Leaf {
	of.Wide, of.Tall = []leaves.Column{{Share: 1, Blocks: blocks}}, blocks
	return of
}

// beside is a page of two columns, which the portrait layout has one over the other.
func beside(of leaves.Leaf, share float64, left, right []leaves.Block) leaves.Leaf {
	of.Wide = []leaves.Column{{Share: share, Blocks: left}, {Share: 1, Blocks: right}}
	of.Tall = flat(left, right)
	return of
}

func flat(of ...[]leaves.Block) (out []leaves.Block) {
	for _, b := range of {
		out = append(out, b...)
	}
	return out
}

// pair is two columns within a page.
func pair(share float64, left, right []leaves.Block) leaves.Split {
	return leaves.Split{Parts: []leaves.Column{{Share: share, Blocks: left}, {Share: 1, Blocks: right}}}
}

// says is some words of the app's own, whole; strongly is them in bold.
func says(words ...string) leaves.Say { return leaves.Say{Words: words, Whole: true} }

func strongly(words ...string) leaves.Say {
	return leaves.Say{Words: words, Whole: true, Looks: leaves.Bold}
}

func bar(title, right string) leaves.Bar { return leaves.Bar{Title: title, Right: right} }

func figure(n int) string { return strconv.Itoa(n) }

// count is how many there are of something, in words that fit one of them as well.
func count(n int, one string) string {
	if n == 1 {
		return "1 " + one
	}
	return figure(n) + " " + one + "s"
}

func capital(s string) string {
	of := []rune(s)
	return strings.ToUpper(string(of[:1])) + string(of[1:])
}

// orUnknown is some things in a row; where no source gives any it says so (FR-005).
func orUnknown(of []string) string {
	if len(of) == 0 {
		return notKnown
	}
	return strings.Join(of, ", ")
}

const notKnown = "not known"

// chosen is a button that puts a dial.
func chosen(label, dial string, to int) leaves.Button {
	return leaves.Button{Label: label, Act: leaves.Put(leaves.Preset{Dial: dial, To: to})}
}

// upTo is a dial from 0 to a last one, by steps of one.
func upTo(last int) dials.Dial {
	return dials.Dial{Most: last, Per: 1, Taps: [][2]int{{max(last, 1), 1}}}
}

// said are the sentences of one of the app's own pages, by their places; all of them where none is given.
func (b *Book) said(id string, at ...int) (out []string) {
	all := b.one(words, id).Says()
	if len(at) == 0 {
		return all
	}
	for _, i := range at {
		out = append(out, all[i])
	}
	return out
}

// about makes a page one about a thing: its article can be read, it can be written about and found again (FR-012, FR-016).
func about(out leaves.Leaf, ref told.Ref, name string, t *almanac.Thing) leaves.Leaf {
	out.Called, out.Article, out.Matter = name, t.Article(), worded.Thing{Key: string(ref), Name: name}
	out.Foot = append([]leaves.Button{{Label: compendium.ReadAbout, Act: leaves.Read()}}, out.Foot...)
	return out
}

// opening are the sentences of a thing that open with some words, in the order they are asked for.
func (b *Book) opening(ref told.Ref, starts ...string) (out []string) {
	all := b.Almanac.One(ref).Says()
	for _, start := range starts {
		if i := slices.IndexFunc(all, func(s string) bool { return strings.HasPrefix(s, start) }); i >= 0 {
			out = append(out, all[i])
		}
	}
	return out
}

// shot is a photograph of one of the app's own pages, by its place.
func (b *Book) shot(id string, at int) string { return b.one(words, id).Photographs[at] }

// arranged has what is told of a thing stand before its facts and its ways on under its photograph, as every page of
// one thing is drawn here.
func arranged(of leaves.Leaf) leaves.Leaf {
	wide := slices.Clone(of.Wide)
	for i := range wide {
		wide[i].Blocks = factsLast(wide[i].Blocks)
	}
	if len(wide) > 1 && !named(wide[0].Blocks) {
		last := len(wide) - 1
		if n := len(wide[last].Blocks); n > 0 {
			if see, is := wide[last].Blocks[n-1].(leaves.See); is {
				wide[last].Blocks = wide[last].Blocks[:n-1]
				wide[0].Blocks = append(slices.Clone(wide[0].Blocks), see)
			}
		}
	}
	of.Wide, of.Tall = wide, factsLast(of.Tall)
	return of
}

func named(of []leaves.Block) bool {
	return slices.ContainsFunc(of, func(b leaves.Block) bool { _, is := b.(leaves.Name); return is })
}

// factsLast has the facts after the last of the words, if there are any words after them.
func factsLast(of []leaves.Block) []leaves.Block {
	facts, last := -1, -1
	for i, b := range of {
		switch b.(type) {
		case leaves.Facts:
			if facts < 0 {
				facts = i
			}
		case leaves.Say, leaves.Told:
			last = i
		}
	}
	if facts < 0 || last < facts {
		return of
	}
	out := slices.Insert(slices.Clone(of), last+1, of[facts])
	return slices.Delete(out, facts, facts+1)
}
