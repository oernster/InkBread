package application

import (
	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dials"
)

// The tools of the laboratory.
const (
	percentView    = "percent"
	scalerView     = "loaves"
	tinView        = "tin"
	prefermentView = "preferment"
	starterView    = "starter"
	waterView      = "water"
	waterPreView   = "water with a preferment"
	mixingView     = "mixing"
	iceView        = "ice"
	lossView       = "loss"
	cutView        = "cut"
	blendView      = "blend"
	unitsView      = "units"
	planView       = "plan"
	planStepView   = "plan step"
	howView        = "how"
)

// byWeight is how far a tap goes with a mass in grams.
var byWeight = [][2]int{{20, 1}, {100, 5}, {500, 10}, {2000, 50}, {5000, 100}, {mostDough, 500}}

const (
	mostDough  = 40_000 // grams
	mostPart   = 20_000
	mostSmall  = 2_000
	mostLoaves = 99
)

func grams(least, first, most int) dials.Dial {
	return dials.Dial{Least: least, First: first, Most: most, Per: 1, Taps: byWeight}
}

func whole(least, first, most int) dials.Dial {
	return dials.Dial{Least: least, First: first, Most: most, Per: 1, Taps: [][2]int{{most, 1}}}
}

// labRack are the dials of every tool with their first settings, which are those of the requirements' worked cases.
func (*Book) labRack(r dials.Rack) {
	const room, scale = 40, 10
	for name, d := range map[string]dials.Dial{
		flourDial: grams(0, 500, mostPart), wetDial: grams(0, 350, mostPart), saltDial: grams(0, 10, mostSmall), yeastDial: grams(0, 5, mostSmall),
		nowDial: whole(1, 2, mostLoaves), wantedDial: whole(1, 3, mostLoaves),
		aheadDial: grams(0, 100, mostPart), aheadWetDial: {Least: 40, First: 100, Most: 200, Per: 1, Taps: [][2]int{{200, 5}}},
		keptDial: grams(1, 20, 5000), keptWetDial: {Least: 40, First: 100, Most: 200, Per: 1, Taps: [][2]int{{200, 5}}},
		feedFlourDial: {Least: 1, First: 4, Most: 40, Per: 2, Taps: [][2]int{{40, 1}}}, feedWaterDial: {Least: 1, First: 4, Most: 40, Per: 2, Taps: [][2]int{{40, 1}}},
		doughDial: whole(20, 26, 32), flourWarmDial: whole(0, 22, room), roomDial: whole(0, 21, room), mixingDial: whole(0, 6, 20), aheadWarmDial: whole(0, 24, room),
		cameDial: whole(0, 26, room), wentDial: whole(0, 29, room), tapDial: whole(0, 18, room), neededDial: whole(0, 8, 35),
		rawDial: grams(1, 900, mostDough), bakedDial: grams(1, 792, mostDough), manyDial: whole(1, 2, mostLoaves), eachDial: grams(1, 800, 5000), lossDial: whole(0, 15, 40),
		cutDial: grams(mostLoaves+1, 860, mostDough), piecesDial: whole(1, 3, mostLoaves),
		firstDial: {First: 120, Most: 200, Per: scale, Taps: [][2]int{{200, 5}}}, secondDial: {First: 90, Most: 200, Per: scale, Taps: [][2]int{{200, 5}}}, aimDial: {First: 110, Most: 200, Per: scale, Taps: [][2]int{{200, 5}}},
		firstBasisDial: upTo(1), secondBasisDial: upTo(1), bagDial: grams(1, 1000, mostPart),
		gramsDial: grams(0, 250, mostPart), ouncesDial: {First: 8, Most: 700, Per: 1, Taps: [][2]int{{32, 1}, {700, 10}}},
		celsiusDial: {First: 230, Most: 300, Per: 1, Taps: [][2]int{{40, 1}, {300, 5}}}, fahrenheitDial: {Least: 32, First: 450, Most: 572, Per: 1, Taps: [][2]int{{100, 1}, {572, 5}}},
	} {
		r[name] = d
	}
	for i, side := range tinSides {
		r[side.dial] = dials.Dial{Least: 5, First: []int{20, 10, 10, 30, 12, 10}[i], Most: 60, Per: 1, Taps: [][2]int{{60, 1}}}
	}
	planRack(r)
}

// The dials of the tools.
const (
	flourDial, wetDial, saltDial, yeastDial  = "lab.flour", "lab.water", "lab.salt", "lab.yeast"
	nowDial, wantedDial                      = "lab.loaves now", "lab.loaves wanted"
	aheadDial, aheadWetDial                  = "lab.preferment", "lab.preferment water"
	keptDial, keptWetDial                    = "lab.starter", "lab.starter water"
	feedFlourDial, feedWaterDial             = "lab.feed flour", "lab.feed water"
	doughDial, flourWarmDial, roomDial       = "lab.warmth", "lab.flour warmth", "lab.room"
	mixingDial, aheadWarmDial                = "lab.mixing", "lab.preferment warmth"
	cameDial, wentDial, tapDial, neededDial  = "lab.dough came", "lab.water went", "lab.tap", "lab.needed"
	rawDial, bakedDial                       = "lab.dough", "lab.loaf"
	manyDial, eachDial, lossDial             = "lab.many", "lab.each", "lab.loss"
	cutDial, piecesDial                      = "lab.cut", "lab.pieces"
	firstDial, secondDial, aimDial           = "lab.first", "lab.second", "lab.aim"
	firstBasisDial, secondBasisDial, bagDial = "lab.first basis", "lab.second basis", "lab.bag"
	gramsDial, ouncesDial                    = "lab.grams", "lab.ounces"
	celsiusDial, fahrenheitDial              = "lab.celsius", "lab.fahrenheit"
)

func (b *Book) lab(at leaves.Link, d leaves.Reckoner) (leaves.Leaf, bool) {
	tools := map[string]func(leaves.Reckoner) leaves.Leaf{
		"": b.bench, percentView: b.percent, scalerView: b.scaler, tinView: b.fromTin, prefermentView: b.preferment, starterView: b.starter, waterView: b.water, waterPreView: b.waterAhead,
		mixingView: b.mixing, iceView: b.ice, lossView: b.loss, cutView: b.cut, blendView: b.blend, unitsView: b.units, planView: b.plan, howView: b.how,
	}
	if at.View == planStepView {
		return b.planStep(at.ID, d)
	}
	tool, has := tools[at.View]
	if !has {
		return leaves.Leaf{}, false
	}
	return tool(d), true
}

// worked is the page of a tool: its drawing, what comes out, its settings, what it says and what it refuses (FR-072).
type worked struct {
	title, credit string
	head          leaves.Block // over the drawing; nil for none
	draw          leaves.Drawing
	low           int
	bigs          []leaves.Block
	set           [][]leaves.Setting
	says          []leaves.Block
	no            []string
	foot          []leaves.Button
}

const notWorked = "not worked out"

func (w worked) leaf() leaves.Leaf {
	var left []leaves.Block
	if w.head != nil {
		left = append(left, w.head)
	}
	left = append(append(left, leaves.Draw{What: w.draw, Low: w.low, Weight: 1}), w.bigs...)
	right := flat([]leaves.Block{leaves.Settings{Rows: w.set}}, w.says, refuses(w.no...))
	credit := compendium.OnTheTablet
	if w.credit != "" {
		credit += " " + w.credit
	}
	return beside(leaves.Leaf{Title: w.title, Kind: compendium.WorkedOut, Credit: credit, Middle: compendium.Lab(Laboratory), Foot: w.foot}, 1.1, left, right)
}

// refuses is what a tool will not work out, each line behind a red cross.
func refuses(lines ...string) []leaves.Block {
	const head, px, row, apart, broad, in, drop, size, thick = 62, 34, 42, 8, 44, 50, 32, 22, 7
	low := head
	for _, l := range lines {
		low += row*((len(l)+broad-1)/broad) + apart
	}
	return []leaves.Block{leaves.Draw{Low: low, Most: low, What: func(r leaves.Room) (out []leaves.Mark) {
		out = append(out, text("What it will not work out", 0, 40, 38, leaves.Start, leaves.Bold, r.W))
		y := float64(head)
		for _, l := range lines {
			out = append(out, line([][2]float64{{6, y + 8}, {6 + size, y + 8 + size}}, leaves.Red, thick), line([][2]float64{{6 + size, y + 8}, {6, y + 8 + size}}, leaves.Red, thick))
			for _, words := range r.Broken(l, px, leaves.Plain, r.W-in) {
				out = append(out, text(words, in, y+drop, px, leaves.Start, leaves.Plain, 0))
				y += row
			}
			y += apart
		}
		return out
	}}}
}

// big is a result with its name.
func big(label, value string) leaves.Block { return leaves.Big{Label: label, Value: value} }

// failed is a result that cannot be worked out, with why (FR-073).
func failed(label, why string) []leaves.Block {
	return []leaves.Block{leaves.Big{Label: label, Value: notWorked, Fill: leaves.White}, strongly(why)}
}

// mend is a button that puts a dial where a result can be worked out; none where the dial does not go so far.
func mend(d leaves.Reckoner, label, dial string, to int) []leaves.Button {
	if !d.Rack[dial].Has(to) {
		return nil
	}
	return []leaves.Button{chosen(label, dial, to)}
}

func again(of ...string) leaves.Button {
	return leaves.Button{Label: compendium.StartAgain, Act: leaves.Reset(of...)}
}

func percentSaid(v float64) string { return leaves.Num(v) + "%" }
func gramsSaid(v float64) string   { return leaves.Num(v) + " g" }
func warmSaid(v float64) string    { return leaves.Num(v) + " °C" }

// benches are the tools on the bench.
var benches = []struct{ name, what, view string }{
	{"Baker's percentages", "each weight against the flour", percentView}, {"More or fewer loaves", "every weight by one number", scalerView}, {"Preferment", "what is left to add", prefermentView}, {"Feed a starter", "by its ratio", starterView},
	{"Water's temperature", "for the dough you want", waterView}, {"Weight and loss", "dough to loaf", lossView}, {"Mix two flours", "to a wanted protein", blendView}, {"Units of the kitchen", "grams, ounces, degrees", unitsView},
}

// bench is the page of the tools (FR-072).
func (b *Book) bench(leaves.Reckoner) leaves.Leaf {
	page := func(across int) []leaves.Block {
		return []leaves.Block{bar("Tools for the dough", "tap one"), leaves.Draw{What: benched(across), Low: 900, Weight: 1}, says("Each tool says what it will not work out and why. None gives a rising time, a price or advice on health.")}
	}
	return leaves.Leaf{
		Title: subjects[Laboratory-1], Kind: compendium.WorkedOut, Credit: compendium.OnTheTablet, Wide: []leaves.Column{{Share: 1, Blocks: page(4)}}, Tall: page(2),
		Foot: []leaves.Button{way("Plan backwards", Laboratory, planView, ""), way("Ice", Laboratory, iceView, ""), way("How we work it out", Laboratory, howView, "")},
	}
}

func benched(across int) leaves.Drawing {
	const gap, inside, under, nameUp, whatUp, namePx, whatPx = 7, 30, 160, 76, 32, 46, 36
	return func(r leaves.Room) (out []leaves.Mark) {
		each, deep := r.W/float64(across), r.H/float64((len(benches)+across-1)/across)
		for i, t := range benches {
			x, y := each*float64(i%across), deep*float64(i/across)
			out = append(out, leaves.Box(x+gap, y+gap, each-2*gap, deep-2*gap-2, white, 4))
			out = append(out, sign(i, x+inside, y+inside-4, each-2*inside, deep-under)...)
			out = append(out, text(t.name, x+each/2, y+deep-nameUp, namePx, leaves.Middle, leaves.Bold, each-inside), text(t.what, x+each/2, y+deep-whatUp, whatPx, leaves.Middle, leaves.Plain, each-inside),
				leaves.Tap{X: x, Y: y, W: each, H: deep, Act: leaves.To(leaves.At(Laboratory, t.view, ""))})
		}
		return out
	}
}

// how is the rule of every tool in words.
func (b *Book) how(leaves.Reckoner) leaves.Leaf {
	first := leaves.Told{Parts: [][2]string{
		{"Baker's percentages", "A part ÷ the flour × 100."},
		{"More or fewer loaves", "Every weight × loaves wanted ÷ loaves now. By tins: × what the new tin holds ÷ what the old one holds."},
		{"Preferment", "Its flour is its weight ÷ (1 + its water in percent ÷ 100); the rest is water. Both come off the whole dough."},
		{"Feeding a starter", "Flour and water are the starter's weight × their parts. Its water after is all the water ÷ all the flour."},
		{"Water's temperature", "3 × the dough wanted − flour − room − mixing. With a preferment 4 × the dough, less that too: this rule is our own."},
		{"What mixing adds", "3 × the dough as measured − flour − room − water."},
	}}
	second := leaves.Told{Parts: [][2]string{
		{"Ice", "The water × (tap − wanted) ÷ (80 + tap), in degrees Celsius: the heat that melts ice would warm as much water by 80 degrees."},
		{"Weight and loss", "(Dough − loaf) ÷ dough × 100. The dough to make is the loaves' weight ÷ (1 − loss ÷ 100)."},
		{"Two flours", "The first flour's share is (wanted − second) ÷ (first − second)."},
		{"Units", "1 ounce is 28.349523125 g by definition. °F is °C × 9 ÷ 5 + 32."},
		{"Planning", "Each step begins its own length before the first step that waits for it."},
	}}
	return beside(leaves.Leaf{Title: "How we work it out", Kind: compendium.WorkedOut, Credit: "Rules for water and ice: " + army + ".", Middle: compendium.Lab(Laboratory), Foot: []leaves.Button{{Label: "The manual's steps", Act: leaves.To(opened(Workshop))}}}, 1, []leaves.Block{first}, []leaves.Block{second})
}
