package application

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/told"

	"inkbread/internal/domain/workshop"
)

// The views of Faults.
const (
	faultView   = "fault"
	causesView  = "causes"
	mostView    = "most named"
	causeView   = "cause"
	bySeparator = ","
)

// causes are the sorts the manual's causes are put under, in the order the data counts them, each with the page that tells
// more of it (FR-066, FR-067).
var causes = []struct {
	name string
	of   told.Ref
}{
	{"risen too long", "page/rise"}, {"risen too little", "page/rise"}, {"rising too warm", "page/water"}, {"oven too hot", "page/oven"}, {"oven too cool", "page/oven"}, {"baking time", "page/core"},
	{"skin and steam", "step/steam"}, {"mixing", "step/mix"}, {"too stiff or slack", "page/percent"}, {"shaping", "step/shape"}, {"size of the tin", "step/pan"}, {"salt", "page/salt"},
	{"sugar, milk, malt", "topic/malt"}, {"fat", "topic/improvers"}, {"flour", "page/strength"}, {"yeast and formula", "page/yeast"}, {"store and cleaning", "step/cool"},
}

// The causes that other pages lead to, by their places in that list.
const (
	byRising = "0,1,2"
	byBaking = "3,4,5"
	bySteam  = "6"
	byMixing = "7"
	bySalt   = "11"
	byStore  = "16"
)

// Causes is how many sorts there are, for the check of what the data names.
func Causes() int { return len(causes) }

// saltCause is the cause that one of our trials measured.
const saltCause = 11

func causeWay(label, of string) leaves.Button { return way(label, Faults, causeView, of) }

const sortsOurs = "The sorts are ours; the manual's own words stand on the page of each fault."

const faultsBy = "Faults and causes: " + army + "."

func (b *Book) wrong(at leaves.Link) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.crossed(at.From), true
	case faultView:
		return b.aFault(at.ID)
	case causesView:
		return b.byCause("By cause", false), true
	case mostView:
		return b.byCause("The most named causes", true), true
	case causeView:
		return b.cause(at.ID)
	}
	return leaves.Leaf{}, false
}

// crossed is every fault against every sort of cause (FR-066).
func (b *Book) crossed(from int) leaves.Leaf {
	const wide = 7
	told := fmt.Sprintf("%d faults and %d causes, by the manual", len(b.Faults), b.Faults.Causes())
	page := func(each int) []leaves.Block {
		at := leaves.PartOf(len(b.Faults), each, from)
		of := b.Faults[at.From:at.To]
		return []leaves.Block{bar("Fault down, cause across", told), leaves.Draw{What: b.cross(of), Low: headDeep + 90*len(of), Weight: 1}, leaves.Note{Words: "A red mark: the manual names a cause of that sort. The sorts are ours."}}
	}
	return leaves.Leaf{
		Title: "What went wrong", Kind: compendium.Sourced, Credit: faultsBy, Listing: leaves.Listing{Rows: len(b.Faults), Wide: wide, Tall: len(b.Faults)},
		Wide: []leaves.Column{{Share: 1, Blocks: page(wide)}}, Tall: page(len(b.Faults)),
		Foot: []leaves.Button{way("By cause", Faults, causesView, ""), way("The most named causes", Faults, mostView, "")},
	}
}

// headDeep is how much room the names over the columns take.
const headDeep = 330

// cross is a table of some faults: a tap on a row opens its fault.
func (b *Book) cross(of workshop.Faults) leaves.Drawing {
	return func(r leaves.Room) (out []leaves.Mark) {
		const left, px, least, up, drop, round, under = 410, 38, 30, 14, 14, 20, 12
		each, deep := (r.W-left)/float64(len(causes)), (r.H-headDeep)/float64(len(of))
		for n, c := range causes {
			x := left + each*float64(n)
			out = append(out, leaves.Line(x, 4, x, r.H, 3, leaves.Grey), leaves.Text{Words: c.name, X: x + each/2 + under, Y: headDeep - up, Px: px, Least: least, Looks: leaves.Bold, Room: headDeep - up - 4, Up: true})
		}
		for i, f := range of {
			y := headDeep + deep*float64(i)
			t := b.one(fault, f.ID)
			out = append(out, leaves.Line(0, y, r.W, y, 2, ""), text(t.Name, 0, y+deep/2+drop, px, leaves.Start, leaves.Plain, left-under))
			for n := range causes {
				if f.Names(n) {
					out = append(out, leaves.Dot(left+each*(float64(n)+.5), y+deep/2, leaves.Round, leaves.Red, round)...)
				}
			}
			out = append(out, leaves.Tap{Y: y, W: r.W, H: deep, Act: b.pages.Act(told.Ref(fault + "/" + f.ID))})
		}
		return append(out, leaves.Line(0, r.H-1, r.W, r.H-1, 2, ""))
	}
}

// byCause is every sort of cause with how many faults have one of it, in their order or the most named first.
func (b *Book) byCause(title string, most bool) leaves.Leaf {
	order := make([]int, len(causes))
	for i := range order {
		order[i] = i
	}
	other := way("The most named causes", Faults, mostView, "")
	if most {
		order, other = b.Faults.Most(len(causes)), way("By cause", Faults, causesView, "")
	}
	rows := make([]across, len(order))
	for i, n := range order {
		many := len(b.Faults.Of(n))
		rows[i] = across{name: causes[n].name, said: count(many, "fault"), value: float64(many), act: leaves.To(leaves.At(Faults, causeView, figure(n)))}
	}
	bars := barred{left: 400, right: 190, top: float64(len(b.Faults.Of(b.Faults.Most(len(causes))[0]))), fill: crustFill, low: 88, most: 100}
	half := (len(rows) + 1) / 2
	head := bar(fmt.Sprintf("%d sorts of cause", len(causes)), "tap for its faults")
	return leaves.Leaf{
		Title: title, Kind: compendium.Sourced, Credit: faultsBy, Middle: back(Faults), Foot: []leaves.Button{other},
		Wide: []leaves.Column{{Share: 1, Blocks: []leaves.Block{head, pair(1, []leaves.Block{bars.of(rows[:half])}, []leaves.Block{bars.of(rows[half:])}), leaves.Note{Words: sortsOurs}}}},
		Tall: []leaves.Block{head, bars.of(rows), leaves.Note{Words: sortsOurs}},
	}
}

// cause is every fault with a cause of a sort (or of one of some sorts), in the manual's words.
func (b *Book) cause(id string) (leaves.Leaf, bool) {
	var sorts []int
	var names []string
	var see []told.Ref
	for _, s := range strings.Split(id, bySeparator) {
		n, err := strconv.Atoi(s)
		if err != nil || n < 0 || n >= len(causes) {
			return leaves.Leaf{}, false
		}
		sorts, names = append(sorts, n), append(names, causes[n].name)
		if !slices.Contains(see, causes[n].of) {
			see = append(see, causes[n].of)
		}
	}
	list := compendium.List{Title: "Cause: " + strings.Join(names, ", "), Credit: faultsBy, Wide: 12, Tall: 14, Middle: way("By cause", Faults, causesView, ""), Over: b.pages.See("More on it", see...)}
	for _, f := range b.Faults {
		for _, c := range f.Causes {
			if slices.ContainsFunc(sorts, func(n int) bool { return slices.Contains(c.Sorts, n) }) {
				list.Rows = append(list.Rows, leaves.Item{Name: strings.TrimSuffix(c.Words, "."), Under: b.one(fault, f.ID).Name, Act: b.pages.Act(told.Ref(fault + "/" + f.ID))})
			}
		}
	}
	return list.Leaf(0), true
}

// aFault is every cause of one in the manual's words, each leading to its subject (FR-067).
func (b *Book) aFault(id string) (leaves.Leaf, bool) {
	f := b.Faults.One(id)
	if f == nil {
		return leaves.Leaf{}, false
	}
	out, _ := b.thing(fault, id, b.all(fault), nil)
	named := leaves.Items{Low: 90, Most: 130, Lines: 2}
	for _, c := range f.Causes {
		names := make([]string, len(c.Sorts))
		for i, n := range c.Sorts {
			names[i] = causes[n].name
		}
		named.Rows = append(named.Rows, leaves.Item{Name: strings.TrimSuffix(c.Words, "."), Under: strings.Join(names, ", "), Act: b.pages.Act(causes[c.Sorts[0]].of)})
	}
	of := "paragraph " + f.Paragraph + " of the manual"
	left := []leaves.Block{bar(count(len(f.Causes), "cause"), of), named}
	var right []leaves.Block
	out.Title, out.Credit, out.Middle = b.one(fault, id).Name, faultsBy, back(Faults)
	if f.Names(saltCause) {
		right = []leaves.Block{bar("One cause, measured", ""), leaves.Draw{What: b.salted, Low: 300, Weight: 1}, leaves.Note{Words: "Salt, as one trial measured it: the heights are drawn to the volumes. The shape is ours."}}
		out.Credit += " Trial: " + b.studied("PMC5575641", "Table 3")
	} else {
		right = []leaves.Block{leaves.Note{Words: "The words are the manual's; the sort under each is ours and leads to more on it."}}
	}
	right = append(right, b.pages.See("See also", b.one(fault, id).See...)...)
	out.Wide, out.Tall = []leaves.Column{{Share: 1.15, Blocks: left}, {Share: 1, Blocks: right}}, flat(left, right)
	return out, true
}

// salted are the loaves of the trial with the least salt it had and with the most, their heights to their volumes.
func (b *Book) salted(r leaves.Room) (out []leaves.Mark) {
	const under, side, shoulder, over = 110, 40, .72, 1.02
	of := b.Sets.Loaves
	two := []int{1, len(of) - 1} // the first has no salt at all
	each, scale := r.W/float64(len(two)), (r.H-under)/(of[two[0]].Volume*over)
	for i, n := range two {
		x, l := each*float64(i), of[n]
		out = append(out, loaf(x+side, r.H-under+10, each-2*side, l.Volume*scale, l.Volume*shoulder*scale, leaves.Fill{Hue: leaves.Yellow}, .8-.5*float64(i))...)
		out = append(out, text(leaves.Num(l.Salt)+"% salt", x+each/2, r.H-52, 40, leaves.Middle, leaves.Bold, each), text(leaves.Num(l.Volume)+" mL to a gram", x+each/2, r.H-8, 36, leaves.Middle, leaves.Plain, each))
	}
	return out
}

// faultMark is a small table of that kind for the front page.
func (b *Book) faultMark(r leaves.Room) (out []leaves.Mark) {
	const rows, wide, edge, round = 5, 46, 6, 14
	columns := min(max(rows, int(r.W/wide)), len(causes))
	each, deep := r.W/float64(columns), (r.H-2*edge)/rows
	for i := range rows + 1 {
		y := edge + deep*float64(i)
		out = append(out, leaves.Line(0, y, r.W, y, 3, leaves.Grey))
	}
	for n := range columns + 1 {
		x := each * float64(n)
		out = append(out, leaves.Line(x, edge, x, r.H-edge, 3, leaves.Grey))
	}
	for i, f := range b.Faults[:rows] {
		for n := range columns {
			if f.Names(n) {
				out = append(out, leaves.Dot(each*(float64(n)+.5), edge+deep*(float64(i)+.5), leaves.Round, leaves.Red, round)...)
			}
		}
	}
	return out
}
