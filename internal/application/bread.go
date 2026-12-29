package application

import (
	"fmt"
	"slices"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/told"

	"inkbread/internal/domain/breads"
	"inkbread/internal/domain/world"
)

// factsOf are what is known of a bread, each named; "not known" where no source says (FR-005, FR-026).
func (b *Book) factsOf(x *breads.Bread) [][2]string {
	out := [][2]string{{"Kind", x.Kind}, {"Raised by", orUnknown(x.Leaven)}, {"Cooked", orUnknown(x.Cooked)}, {"Grain", orUnknown(x.Grain)}, {"Told of in", orUnknown(b.lands(x.Lands))}}
	if x.Protected != nil {
		out = append(out, [2]string{"Name protected", protectedSaid(x.Protected)})
	}
	return out
}

func protectedSaid(p *breads.Protection) string {
	if p.Status != world.Registered {
		return p.Kind + ", applied for"
	}
	return p.Kind + ", since " + p.Since
}

// spotted is the place on the map of a thing; nil for none.
func (b *Book) spotted(ref told.Ref) *world.Spot {
	if i := slices.IndexFunc(b.Spots, func(s world.Spot) bool { return s.Of == string(ref) }); i >= 0 {
		return &b.Spots[i]
	}
	return nil
}

// bread is the page of one (FR-026 to FR-029).
func (b *Book) bread(id string, d leaves.Reckoner) (leaves.Leaf, bool) {
	x := b.Breads.One(id)
	if x == nil {
		return leaves.Leaf{}, false
	}
	ref := told.Ref(bread + "/" + id)
	out, has := b.thing(bread, id, b.all(bread), func(_ *almanac.Thing, p *compendium.Page) {
		p.Facts = b.factsOf(x)
		if x.Beside {
			p.More = append(p.More, strongly("Next to bread: "+x.Kind+", marked as a neighbour."))
		}
		if !x.Full {
			short := len(b.Breads.Where(func(x *breads.Bread) bool { return !x.Full }))
			p.More = append(p.More, leaves.Note{Words: fmt.Sprintf("A shorter page: our sources give fewer facts of this one. %d of the %d are like it.", short, len(b.Breads))})
		}
		p.Credit = "Pronunciation is left out."
		p.Foot = []leaves.Button{{Label: "Compare", Act: b.setBeside(id, d)}}
		if b.spotted(ref) != nil || b.outlined(x.Lands) {
			p.Foot = append(p.Foot, way("On the map", World, whereView, string(ref)))
		}
	})
	if made := b.Almanac.Making(ref); len(made) > 0 {
		out = seeing(out, b.recipesWay(ref, made))
	}
	return out, has
}

// seeing is a page with one way more after those under "See also", which every bread has.
func seeing(of leaves.Leaf, way leaves.Button) leaves.Leaf {
	more := func(blocks []leaves.Block) []leaves.Block {
		blocks = slices.Clone(blocks)
		for i, one := range blocks {
			if see, is := one.(leaves.See); is {
				see.Ways = append(slices.Clone(see.Ways), way)
				blocks[i] = see
			}
		}
		return blocks
	}
	of.Tall = more(of.Tall)
	for i := range of.Wide {
		of.Wide[i].Blocks = more(of.Wide[i].Blocks)
	}
	return of
}

// trio are the breads that stand side by side at the first start, sideDials where the three are chosen.
var (
	trio      = []string{"bagel", "obwarzanek-krakowski", "simit"}
	sideDials = []string{"side.first", "side.second", "side.third"}
	placed    = []string{"first", "second", "third"}
)

// setBeside puts a bread first of the three; one that already stands there changes places with the first.
func (b *Book) setBeside(id string, d leaves.Reckoner) leaves.Act {
	return leaves.To(leaves.At(Breads, compareView, ""), b.putBeside(0, slices.IndexFunc(b.Breads, func(x *breads.Bread) bool { return x.ID == id }), d)...)
}

func (b *Book) putBeside(slot, to int, d leaves.Reckoner) []leaves.Preset {
	out := []leaves.Preset{{Dial: sideDials[slot], To: to}}
	for i, dial := range sideDials {
		if i != slot && d.At(dial) == to {
			out = append(out, leaves.Preset{Dial: dial, To: d.At(sideDials[slot])})
		}
	}
	return out
}

// compare is three breads side by side; each line on which they differ is marked (FR-030).
func (b *Book) compare(d leaves.Reckoner) leaves.Leaf {
	some := make([]*breads.Bread, len(sideDials))
	out := leaves.Leaf{Title: "Breads side by side", Kind: compendium.Sourced, Middle: back(Breads)}
	for i, dial := range sideDials {
		some[i] = b.Breads[d.At(dial)]
		out.Foot = append(out.Foot, way("Change the "+placed[i], Breads, changeView, placed[i]))
	}
	out.Credit = "Words: " + wiki + ". Protected names: " + register + " " + eachOwn
	return both(out, leaves.Draw{What: b.beside(some), Low: 900, Weight: 1}, leaves.Note{Words: "A red diamond marks a line where they differ. Not known: our sources do not say."})
}

// notListed is what the line of protected names says of a bread that the register does not have; toldHead names the
// line of the countries, of which at most landsBeside have room.
const (
	notListed   = "not in the EU register"
	toldHead    = "Told of in"
	landsBeside = 4
)

// lines are the facts of some breads side by side, each under its name.
func (b *Book) lines(three []*breads.Bread) (heads []string, of [][]string) {
	heads = []string{"Kind", "Raised by", "Cooked", "Grain", toldHead, "Protected"}
	of = make([][]string, len(heads))
	for _, x := range three {
		facts := b.factsOf(x)
		for i := range heads {
			said := notListed
			switch {
			case heads[i] == toldHead:
				said = some(b.lands(x.Lands), landsBeside)
			case i < len(facts):
				said = facts[i][1]
			}
			of[i] = append(of[i], said)
		}
	}
	return heads, of
}

// headed is how large the name of a bread stands over its column and in which rows: one if it has room there, else two.
func headed(r leaves.Room, name string, room float64) (px int, rows []string) {
	for _, one := range []struct{ px, rows int }{{50, 1}, {44, 1}, {38, 1}, {36, 2}, {32, 2}} {
		px, rows = one.px, r.Broken(name, one.px, leaves.Bold, room)
		if len(rows) <= one.rows {
			break
		}
	}
	return px, rows
}

func (b *Book) beside(some []*breads.Bread) leaves.Drawing {
	return func(r leaves.Room) (out []leaves.Mark) {
		const wideFrom, side, name, nameBy, px, least, most, by, rule = 1800, 10, 84, 38, 38, 30, 3, 5, 2
		left, line := 230.0, 156.0
		if r.W > wideFrom {
			left, line = 290, 92
		}
		heads, of := b.lines(some)
		each, top := (r.W-left)/float64(len(some)), r.H-line*float64(len(heads))-name
		for i, x := range some {
			a, t := left+each*float64(i), b.one(bread, x.ID)
			if face := b.pages.Face(t); face.Has() {
				out = append(out, leaves.Photo{Picture: face, X: a + side, W: each - side - side, H: top})
			}
			size, rows := headed(r, x.Name, each-side-side)
			for i, row := range rows {
				out = append(out, text(row, a+each/2, top+name/2+float64(size)/3+nameBy*(float64(i)-float64(len(rows)-1)/2), size, leaves.Middle, leaves.Bold, each-side-side))
			}
			out = append(out, leaves.Tap{X: a, W: each, H: top + name, Act: b.pages.Act(told.Ref(bread + "/" + x.ID))})
		}
		y := top + name
		for i, head := range heads {
			out = append(out, leaves.Line(0, y, r.W, y, rule, ""))
			if breads.Differ(of[i]) {
				out = append(out, leaves.Dot(18, y+line/2, leaves.Diamond, leaves.Red, 12)...)
			}
			out = append(out, text(head, 44, y+line/2+13, 36, leaves.Start, leaves.Plain, left-50))
			for n, said := range of[i] {
				size, rows := fitted(r, said, px, least, most, leaves.Plain, each-26)
				for k, row := range rows {
					out = append(out, text(row, left+each*(float64(n)+.5), y+line/2+13+(float64(k)-float64(len(rows)-1)/2)*float64(size+by), size, leaves.Middle, leaves.Plain, each-side))
				}
			}
			y += line
		}
		return append(out, leaves.Line(0, y, r.W, y, rule, ""))
	}
}

// fitted is words in at most so many lines, made smaller down to the least size until they are.
func fitted(r leaves.Room, words string, px, least, most int, looks leaves.Looks, room float64) (int, []string) {
	lines := r.Broken(words, px, looks, room)
	for len(lines) > most && px > least {
		px--
		lines = r.Broken(words, px, looks, room)
	}
	return px, lines
}

// change is the list a bread that stands side by side with others is changed from.
func (b *Book) change(id string, from int, d leaves.Reckoner) (leaves.Leaf, bool) {
	slot := slices.Index(placed, id)
	if slot < 0 {
		return leaves.Leaf{}, false
	}
	list := compendium.List{
		Title: "Change the " + id, Credit: "Words: " + wiki + ".", Wide: 24, Tall: 17, Middle: way("Side by side", Breads, compareView, ""),
		Over: []leaves.Block{bar("Now "+b.Breads[d.At(sideDials[slot])].Name, "tap another")},
	}
	for i, x := range b.Breads {
		list.Rows = append(list.Rows, leaves.Item{Name: x.Name, End: x.Kind, Act: leaves.To(leaves.At(Breads, compareView, ""), b.putBeside(slot, i, d)...)})
	}
	return list.Leaf(from), true
}
