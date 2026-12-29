package application

import (
	"fmt"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
)

// The views of Dough.
const (
	saltView      = "salt"
	glutenView    = "gluten"
	yeastView     = "yeast"
	riseView      = "rise"
	sourdoughView = "sourdough"
	strengthView  = "strength"
	lawView       = "law"
	safetyView    = "safety"
	topicView     = "topic"
	topicsView    = "topics"
	studyView     = "study"
	studiesView   = "studies"
)

// judged stands wherever a dough rises (FR-047): no page gives one rising time for everyone.
const judged = "No page here gives one rising time for everyone: time goes with temperature. A dough is judged by eye."

func (b *Book) dough(at leaves.Link) (leaves.Leaf, bool) {
	pages := map[string]func() leaves.Leaf{"": b.doughs, saltView: b.salt, glutenView: b.gluten, yeastView: b.yeast, riseView: b.rise, sourdoughView: b.sourdough, strengthView: b.strength, lawView: b.law}
	if page, has := pages[at.View]; has {
		return page(), true
	}
	switch at.View {
	case safetyView:
		return b.safety(at.From), true
	case topicView:
		return b.thing(topic, at.ID, b.all(topic), nil)
	case topicsView:
		return b.topics(at.From), true
	case studyView:
		return b.thing(study, at.ID, b.all(study), func(_ *almanac.Thing, p *compendium.Page) { p.Title = "A study" })
	case studiesView:
		return compendium.List{Title: "Studies", Kind: compendium.Measured, Credit: "Each study is credited on its own page.", Rows: b.pages.Rows(study, b.all(study)), Middle: back(Dough)}.Leaf(at.From), true
	}
	return leaves.Leaf{}, false
}

// topics are the subjects with words of their own.
func (b *Book) topics(from int) leaves.Leaf {
	return b.listing(topic, "More on dough and flour", from, back(Dough))
}

// two are two photographs side by side, each with what it shows.
func (b *Book) two(id string, first, second string) leaves.Drawing {
	left, right := b.pages.Picture(b.shot(id, 0)), b.pages.Picture(b.shot(id, 1))
	return func(r leaves.Room) (out []leaves.Mark) {
		const gap, under, up, px = 30, 54, 10, 38
		each := (r.W - gap) / 2
		for i, p := range []leaves.Picture{left, right} {
			x := (each + gap) * float64(i)
			out = append(out, leaves.Photo{Picture: p, X: x, W: each, H: r.H - under}, text([]string{first, second}[i], x+each/2, r.H-up, px, leaves.Middle, leaves.Plain, each))
		}
		return out
	}
}

// doughs is the page Dough opens on (FR-047).
func (b *Book) doughs() leaves.Leaf {
	ways := []struct{ name, what, view, shot string }{
		{"Salt and dough", "one trial, six doses", saltView, "sci-18"}, {"Gluten", "how kneading joins it", glutenView, "sci-14"}, {"Yeast", "a living thing", yeastView, "sci-05"},
		{"The rise", "two doughs, one clock", riseView, "sci-17"}, {"Sourdough", "four bakeries of rye", sourdoughView, "sci-09"}, {"Strong and weak flour", "four classes", strengthView, "sci-25"},
	}
	cards := make([]leaves.Card, len(ways))
	for i, w := range ways {
		cards[i] = leaves.Card{Name: w.name, Under: []string{w.what}, Picture: b.pages.Picture(w.shot), Act: leaves.To(leaves.At(Dough, w.view, ""))}
	}
	left := []leaves.Block{bar("One dough, forty minutes apart", ""), leaves.Draw{What: b.two("dough", "set aside", "after 40 minutes"), Low: 480, Most: 620, Weight: 1}, says(b.said("dough")...), strongly(judged)}
	grid := func(across int) leaves.Grid { return leaves.Grid{Cards: cards, Across: across, Low: 330} }
	return leaves.Leaf{
		Title: subjects[Dough-1], Kind: compendium.Sourced, Credit: b.pages.Credit(b.one(words, "dough").Words, b.shot("dough", 0)) + " The others are credited on their own pages.",
		Wide: []leaves.Column{{Share: 1, Blocks: left}, {Share: 1, Blocks: []leaves.Block{grid(2)}}}, Tall: append(left[:len(left):len(left)], grid(3)),
		Foot: []leaves.Button{way("Baker's percentages", Laboratory, percentView, ""), way("Preferments", Dough, topicView, "preferments"), way("Improvers", Dough, topicView, "improvers"), way("More subjects", Dough, topicsView, "")},
	}
}

var lostFill = leaves.Fill{Hue: leaves.Red, Pattern: "up"}

// salt is what salt did in one trial (FR-048).
func (b *Book) salt() leaves.Leaf {
	gas := leaves.Charted(leaves.Axes{X: [2]float64{-.25, 3.75}, Y: [2]float64{0, 2700}, XTicks: []float64{0, 1, 2, 3}, YTicks: []float64{0, 500, 1000, 1500, 2000, 2500}, XName: "salt, % of the flour", YName: "mL of gas in 3 hours", Left: 130},
		func(c leaves.Chart, _ leaves.Room) (out []leaves.Mark) {
			const half, least = .1, 3
			for _, g := range b.Sets.Gas {
				foot, kept, made := c.At(g.Salt-half, 0), c.At(g.Salt+half, g.Kept), c.At(g.Salt, g.Made())
				out = append(out, leaves.Box(foot[0], kept[1], kept[0]-foot[0], foot[1]-kept[1], gasFill, 3), leaves.Box(foot[0], made[1], kept[0]-foot[0], max(least, kept[1]-made[1]), lostFill, 3))
			}
			return out
		})
	loaves := leaves.Charted(leaves.Axes{X: [2]float64{-.25, 4.25}, Y: [2]float64{0, 5.5}, XTicks: []float64{0, 1, 2, 3, 4}, YTicks: []float64{0, 1, 2, 3, 4, 5}, XName: "salt, % of the flour", YName: "mL of loaf to a gram", Left: 100},
		func(c leaves.Chart, _ leaves.Room) (out []leaves.Mark) {
			var at [][2]float64
			for _, l := range b.Sets.Loaves {
				at = append(at, c.At(l.Salt, l.Volume))
			}
			out = append(out, line(at, leaves.Blue, 6))
			for _, p := range at {
				out = append(out, leaves.Dot(p[0], p[1], leaves.Round, leaves.Blue, 13)...)
			}
			return out
		})
	left := []leaves.Block{bar("Gas made in three hours", ""), leaves.Draw{What: gas, Low: 480, Weight: 1.3}, leaves.Key{Across: 2, Rows: []leaves.Keyed{{Fill: gasFill, Words: "kept in the dough"}, {Fill: lostFill, Words: "lost to the air"}}},
		says("One trial, one flour, 1.2% yeast. With more salt the yeast makes less gas and the loaf is smaller; the dough also loses less of the gas it makes.")}
	right := []leaves.Block{bar("The loaf from the oven", ""), leaves.Draw{What: loaves, Low: 400, Weight: 1}, leaves.Note{Words: "The spread of the trial's loaves is smaller than a mark."}, says(b.said(saltView)...)}
	return beside(leaves.Leaf{
		Title: "Salt and dough", Kind: compendium.Measured, Credit: b.studied("PMC5575641", "Tables 2 and 3") + " Words: " + wiki + ".", Middle: back(Dough),
		Foot: []leaves.Button{way("Baker's percentages", Laboratory, percentView, ""), way("Yeast", Dough, yeastView, ""), causeWay("Faults of salt", bySalt), b.theStudy("PMC5575641")},
	}, 1.15, left, right)
}

// gluten is how kneading joins it (FR-049).
func (b *Book) gluten() leaves.Leaf {
	key := marked(3, keyed{leaves.Square, leaves.Blue, "glutenin, springy", true}, keyed{leaves.Square, leaves.Yellow, "a bond between two", false}, keyed{leaves.Round, leaves.Red, "gliadin, yielding", false})
	drawing := []leaves.Block{leaves.Draw{What: glutenDrawn, Low: 560, Weight: 1}, key}
	last := says(b.said(glutenView, 2)...)
	shot, first := leaves.Shot{Picture: b.pages.Picture(b.shot(glutenView, 0)), Says: "Kneading by hand", Low: 460}, says(b.said(glutenView, 0, 1)...)
	return leaves.Leaf{
		Title: "Gluten", Kind: compendium.Schematic, Credit: b.pages.Credit(b.one(words, glutenView).Words, b.shot(glutenView, 0)) + notScaled, Middle: back(Dough),
		Wide: []leaves.Column{{Share: 1.45, Blocks: append(drawing[:2:2], last)}, {Share: 1, Blocks: []leaves.Block{shot, first}}},
		Tall: append(drawing[:2:2], pair(.7, []leaves.Block{shot}, []leaves.Block{first}), last),
		Foot: []leaves.Button{way("Four classes of flour", Dough, strengthView, ""), way("How to knead", Workshop, stepView, "mix"), way("Who names gluten", Dough, topicView, "gluten-named")},
	}
}

// yeast is what it is and what it stands (FR-050).
func (b *Book) yeast() leaves.Leaf {
	first := leaves.Shot{Picture: b.pages.Picture(b.shot(yeastView, 0)), Says: "Yeast cells under the electron microscope", Low: 520, Tall: 700}
	both := []leaves.Block{leaves.Draw{What: leaves.Beside(b.pages.Picture(b.shot(yeastView, 1)), b.pages.Picture(b.shot(yeastView, 2))), Low: 220, Most: 300}, leaves.Note{Words: "Cells with buds at the left; dried yeast at the right."}}
	rest := []leaves.Block{leaves.Name{Name: "Yeast", Under: "Saccharomyces cerevisiae"}, says(b.said(yeastView)...), leaves.Facts{Rows: [][2]string{{"Works best at", "26 to 28 °C, 78 to 82 °F"}, {"Killed by water over", "49 °C, 120 °F"}, {"Lives on", "sugar"}, {"Gives", "carbon dioxide, alcohol"}}}, leaves.Note{Words: "Degrees: " + army + "."}}
	see := b.pages.See("", "page/sourdough", "topic/preferments", "page/rise")
	return about(leaves.Leaf{
		Title: "Yeast", Kind: compendium.Sourced, Credit: b.pages.Credit(b.one(words, yeastView).Words, b.one(words, yeastView).Photographs...), Middle: back(Dough),
		Wide: []leaves.Column{{Share: 1.2, Blocks: append([]leaves.Block{first}, both...)}, {Share: 1, Blocks: append(rest[:4:4], see...)}},
		Tall: flat([]leaves.Block{first}, rest, both, see),
		Foot: []leaves.Button{way("The Vienna process", History, compendium.MomentView, "the-vienna-process-for-yeast"), way("The water's temperature", Laboratory, waterView, "")},
	}, "page/"+yeastView, "Yeast", b.one(words, yeastView))
}

// risen are the two doughs of a trial.
var risen = []struct {
	id    string
	of    keyed
	words string
	by    [2]float64 // where the words stand from the highest point
	right bool       // the words end there
}{
	{"rise-S", keyed{leaves.Round, leaves.Black, "yeast alone", true}, "highest at 7.1 hours", [2]float64{-1.4, 4}, true},
	{"rise-Ss", keyed{leaves.Square, leaves.Red, "yeast with 2.5% sugar", true}, "highest at 7.5 hours", [2]float64{1.2, 5}, false},
}

// rise is how two doughs rose and fell (FR-051).
func (b *Book) rise() leaves.Leaf {
	const hours, every = 18, 4
	chart := leaves.Charted(leaves.Axes{X: [2]float64{0, hours}, Y: [2]float64{0, 65}, XTicks: []float64{0, 3, 6, 9, 12, 15, 18}, YTicks: []float64{0, 10, 20, 30, 40, 50, 60}, XName: "hours at 26 °C", YName: "mm of rise", Left: 100},
		func(c leaves.Chart, _ leaves.Room) (out []leaves.Mark) {
			for _, l := range risen {
				curve := b.Sets.Curve(l.id)
				var at [][2]float64
				top := 0
				for i, x := range curve.X {
					if x > hours {
						break
					}
					at = append(at, c.At(x, curve.Y[i]))
					if curve.Y[i] > curve.Y[top] {
						top = i
					}
				}
				out = append(out, line(at, l.of.hue, 6))
				for i := 0; i < len(at); i += every {
					out = append(out, leaves.Dot(at[i][0], at[i][1], l.of.shape, l.of.hue, 10)...)
				}
				to, anchor := c.At(curve.X[top]+l.by[0], curve.Y[top]+l.by[1]), leaves.Start
				if l.right {
					anchor = leaves.End
				}
				out = append(out, leaves.Line(at[top][0], at[top][1], to[0], to[1]-12, 3, ""), text(l.words, to[0], to[1], 34, anchor, leaves.Plain, 0))
			}
			return out
		})
	left := []leaves.Block{leaves.Draw{What: chart, Low: 600, Weight: 1.4}, marked(1, risen[0].of, risen[1].of)}
	times := says("Two doughs of one trial, left far past the point where a baker would bake. Both rise, stand and fall.")
	shots := leaves.Draw{What: b.two(riseView, "in the tin", "risen"), Low: 330, Most: 420}
	finger := []leaves.Block{bar("Test it with a finger", ""), says(b.said(riseView)...), strongly("This is no timetable: a warmer kitchen is quicker, a cooler one slower.")}
	return leaves.Leaf{
		Title: "The rise", Kind: compendium.Measured, Credit: b.studied("PMC7022699", "Figure 3, read off the figure") + " Test: " + army + ". " + b.pages.Credit(nil, b.one(words, riseView).Photographs...), Middle: back(Dough),
		Wide: []leaves.Column{{Share: 1.5, Blocks: left}, {Share: 1, Blocks: append([]leaves.Block{shots, times}, finger...)}},
		Tall: append(append(left[:2:2], times, shots), finger...),
		Foot: []leaves.Button{way("The water's temperature", Laboratory, waterView, ""), way("Yeast", Dough, yeastView, ""), causeWay("Faults of rising", byRising), b.theStudy("PMC7022699")},
	}
}

// bakeries are the four of the trial, each with a mark of its own.
var bakeries = []struct {
	of string
	keyed
}{
	{"A", keyed{leaves.Round, leaves.Red, "bakery A", false}}, {"B", keyed{leaves.Square, leaves.Blue, "bakery B", false}}, {"C", keyed{leaves.Up, leaves.Green, "bakery C", false}}, {"D", keyed{leaves.Diamond, leaves.Orange, "bakery D", false}},
}

// sourdough is how sour those of four bakeries were (FR-052).
func (b *Book) sourdough() leaves.Leaf {
	tenth := func(v float64) string { return fmt.Sprintf("%.1f", v) }
	key := make([]keyed, len(bakeries))
	for i, k := range bakeries {
		key[i] = k.keyed
	}
	chart := leaves.Charted(leaves.Axes{X: [2]float64{3.2, 4.4}, Y: [2]float64{6, 9.5}, XTicks: []float64{3.2, 3.4, 3.6, 3.8, 4, 4.2, 4.4}, YTicks: []float64{6, 7, 8, 9}, XName: "pH: further left is more sour", YName: "lactic bacteria, log of count in a gram", Left: 100, SayX: tenth, SayY: tenth},
		func(c leaves.Chart, _ leaves.Room) (out []leaves.Mark) {
			for _, s := range b.Sets.Sour {
				for _, k := range bakeries {
					if k.of == s.Bakery {
						at := c.At(s.PH, s.Count)
						out = append(out, leaves.Dot(at[0], at[1], k.shape, k.hue, 17)...)
					}
				}
			}
			return out
		})
	left := []leaves.Block{bar("Rye sourdoughs of four Estonian bakeries", count(len(b.Sets.Sour), "sample")), leaves.Draw{What: chart, Low: 600, Weight: 1}, marked(4, key...), leaves.Note{Words: "Left out as not measured: " + count(b.Sets.NoPH, "sample") + " whose pH the table does not give."}}
	shot := []leaves.Block{leaves.Shot{Picture: b.pages.Picture(b.shot(sourdoughView, 0)), Says: "A starter in its jar", Low: 380}}
	told := []leaves.Block{says(b.said(sourdoughView)...)}
	return leaves.Leaf{
		Title: "Sourdough", Kind: compendium.Measured, Credit: b.studied("PMC4743960", "Table 2") + " " + b.pages.Credit(b.one(words, sourdoughView).Words, b.shot(sourdoughView, 0)), Middle: back(Dough),
		Wide: []leaves.Column{{Share: 1.4, Blocks: left}, {Share: 1, Blocks: append(shot[:1:1], told...)}}, Tall: append(left[:len(left):len(left)], pair(.6, shot, told)),
		Foot: []leaves.Button{way("Feed a starter", Laboratory, starterView, ""), {Label: "Breads of sourdough", Act: leaves.To(grouped(byRaising + fermented))}, way("Preferments", Dough, topicView, "preferments"), b.theStudy("PMC4743960")},
	}
}

// strength is four classes of flour (FR-053).
func (b *Book) strength() leaves.Leaf {
	strong, protein := crustFill, wheatParts[0].fill
	classes := func(r leaves.Room) (out []leaves.Mark) {
		const head, room, gap = 76, 290, 8
		most := b.Sets.Classes[0]
		each := r.H / float64(len(b.Sets.Classes))
		for i, c := range b.Sets.Classes {
			y := each * float64(i)
			out = append(out, text(c.Name, 0, y+40, 42, leaves.Start, leaves.Bold, r.W))
			deep := (each - head) / 2
			for k, v := range []struct {
				of   float64
				fill leaves.Fill
				said string
			}{{c.Strength / most.Strength, strong, "W " + leaves.Num(c.Strength)}, {c.Protein / most.Protein, protein, leaves.Num(c.Protein) + "% protein"}} {
				at, wide := y+head-22+deep*float64(k), (r.W-room)*v.of
				out = append(out, leaves.Box(0, at, wide, deep-gap, v.fill, 4), text(v.said, wide+16, at+deep/2+9, 36, leaves.Start, leaves.Plain, room-16))
			}
		}
		return out
	}
	left := []leaves.Block{bar("Four classes of Italian soft wheat flour", ""), leaves.Draw{What: classes, Low: 640, Weight: 1}, leaves.Key{Rows: []leaves.Keyed{{Fill: strong, Words: "strength W, by the alveograph"}, {Fill: protein, Words: "protein, by weight"}}},
		leaves.Note{Words: "Each kind of bar has its own scale: the longest is the strong flour's."}}
	curve, tubes := leaves.Shot{Picture: b.pages.Picture(b.shot(strengthView, 0)), Says: "A curve drawn by an alveograph", Low: 330}, leaves.Shot{Picture: b.pages.Picture(b.shot(strengthView, 1)), Says: "Tubes of the falling number test", Low: 230}
	told := says(b.said(strengthView)...)
	return leaves.Leaf{
		Title: "Strong and weak flour", Kind: compendium.Measured, Credit: b.studied("PMC7404662", "Table 2") + " " + b.pages.Credit(b.one(words, strengthView).Words, b.one(words, strengthView).Photographs...), Middle: back(Dough),
		Wide: []leaves.Column{{Share: 1.25, Blocks: left}, {Share: 1, Blocks: []leaves.Block{curve, told, tubes}}}, Tall: append(left[:len(left):len(left)], pair(1.4, []leaves.Block{curve}, []leaves.Block{tubes}), told),
		Foot: []leaves.Button{way("Mix two flours", Laboratory, blendView, ""), way("Gluten", Dough, glutenView, ""), way("Flours", Grain, floursView, ""), b.theStudy("PMC7404662")},
	}
}

// lawBy is whose the words on that page are and when they were read, for a law can change.
const lawBy = "The Bread and Flour Regulations 1998 and their amendment of 2024; 21 CFR Part 136, public domain; read on 29 December 2026."

// law is what the law has put into flour and what a bread weighs by it.
func (b *Book) law() leaves.Leaf {
	table := leaves.Table{Heads: []string{"What is added", "Milligrams in 100 g of flour"}, Shares: []float64{1, 1.6}, Low: 70, Most: 90}
	for _, a := range b.Sets.Added {
		table.Rows = append(table.Rows, []string{a.Name, a.Value})
	}
	left := []leaves.Block{bar("Common wheat flour in England", "from 13 December 2026"), table, says(b.said(lawView, 0)...)}
	right := flat([]leaves.Block{bar("What the law leaves out and forbids", ""), says(b.said(lawView, 1, 2)...), bar("Bread and rolls by weight", "United States"), says(b.said("weight")...), leaves.Note{Words: openLaw}}, b.pages.See("", "topic/law-wholemeal", "page/flours"))
	return beside(leaves.Leaf{
		Title: "What the law adds", Kind: compendium.Sourced, Credit: lawBy, Middle: back(Dough),
		Foot: []leaves.Button{way("Raw flour", Dough, safetyView, "")},
	}, 1.2, left, right)
}

// safety is what the public authorities say of flour, dough and bread, in their words alone (FR-061).
func (b *Book) safety(from int) leaves.Leaf {
	const each = 4
	all := b.pages.Warned("raw-flour", "raw-taste", "raw-why", "heat-treating", "mould", "acrylamide", "allergens", "flour-dust")
	at := leaves.PartOf(len(all), each, from)
	middle := (at.From + at.To) / 2
	return beside(leaves.Leaf{
		Listing: leaves.Listing{Rows: len(all), Wide: each, Tall: each},
		Title:   "In the authorities' words", Kind: compendium.Sourced, Credit: "Food Standards Agency and Health and Safety Executive, OGL v3.0; FDA and CDC, US federal works.", Middle: back(Dough),
		Foot: []leaves.Button{way("Who names gluten", Dough, topicView, "gluten-named"), way("Flour dust", Dough, topicView, "dust")},
	}, 1, all[at.From:middle], all[middle:at.To])
}
