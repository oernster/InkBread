package application_test

import (
	"fmt"
	"strings"
	"testing"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/testkit/leafkit"

	"inkbread/internal/application"
	"inkbread/testkit"
)

const (
	lab     = application.Laboratory
	refused = "not worked out"
)

var tools = []string{"percent", "loaves", "tin", "preferment", "starter", "water", "water with a preferment", "mixing", "ice", "loss", "cut", "blend", "units", "plan"}

// FR-072: every tool says what it will not work out and shows the limits of its settings; none gives hours for a dough.
func TestEveryLaboratoryTool(t *testing.T) {
	t.Parallel()
	for _, view := range tools {
		p := page(t, at(lab, view))
		holds(t, p, "What it will not work out", "Worked out", " to ")
		lacks(t, p, refused)
	}
	shows(t, lab, "", "Each tool says what it will not work out and why.")
	shows(t, lab, "how", "this rule is our own", "1 ounce is 28.349523125 g by definition.")
}

// The answers of FR-074 to FR-084 at the settings of their worked examples, which are those each tool starts with.
func TestTheWorkedExamples(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		view string
		puts []leaves.Preset
		want []string
	}{
		{"percent", nil, []string{"flour | 100% | 500 g", "water | 70% | 350 g", "salt | 2% | 10 g", "yeast | 1% | 5 g", "Whole dough | 865 g", "173%"}},
		{"loaves", nil, []string{"now 500 g | wanted 750 g", "1.5"}},
		{"tin", nil, []string{"2,000 and 3,600 cm³", "1.8", "does not say how long"}},
		{"preferment", nil, []string{"450 g still to add", "300 g still to add", "10%"}},
		{"starter", nil, []string{"Starter after feeding | 100 g", "Its water after feeding | 100%"}},
		{"starter", []leaves.Preset{to("lab.starter", 30), to("lab.starter water", 50)}, []string{"Starter after feeding | 150 g", "Its water after feeding | 87.5%"}},
		{"water", nil, []string{"Water, for the dough you want | 29 °C"}},
		{"water with a preferment", nil, []string{"Water, for the dough you want | 31 °C", "This rule is our own."}},
		{"mixing", nil, []string{"Warmed by mixing | 6 °C"}},
		{"ice", []leaves.Preset{to("lab.water", 1000), to("lab.tap", 25), to("lab.needed", 15)}, []string{"Ice to weigh | 95.24 g"}}, // 1000 × 10 ÷ 105
		{"loss", nil, []string{"Lost in the oven and after | 12%", "Dough to make | 1,882 g"}},
		{"cut", nil, []string{"Each piece | 286 g", "Left over | 2 g"}},
		{"cut", []leaves.Preset{to("lab.dough", 900), to("lab.cut", 900), to("lab.pieces", 12)}, []string{"Each piece | 75 g", "Left over | 0 g"}},
		{"blend", nil, []string{"66.67% of the first", "33.33% of the second", "667 g and 333 g"}},
		{"units", nil, []string{"250 g | 8.818 oz", "230 °C | 446 °F"}},
		{"plan", nil, []string{"Begin at | 01:25 tomorrow", "an example and no advice"}},
	} {
		holds(t, page(t, at(lab, c.view), c.puts...), c.want...)
	}
}

// FR-073 and what each tool refuses: the words stand where the result would and the buttons under them mend it.
func TestRefusals(t *testing.T) {
	t.Parallel()
	step := func(i int, what string) string { return fmt.Sprintf("lab.step %d %s", i, what) }
	var none []leaves.Preset
	for i := range 8 {
		none = append(none, to(step(i, "in"), 0))
	}
	for _, c := range []struct {
		name, view string
		puts       []leaves.Preset
		why, mend  string // mend is empty where only the settings themselves can
	}{
		{"no flour", "percent", []leaves.Preset{to("lab.flour", 0)}, "There is no flour for the parts to be a share of.", "500 g of flour"},
		{"400 g of water in 350 g", "preferment", []leaves.Preset{to("lab.preferment", 800)}, "The preferment holds 400 g of water. The whole dough is to hold 350 g, so 50 g too much is already in it.", "Less preferment"},
		{"the same, mended by water", "preferment", []leaves.Preset{to("lab.preferment", 800)}, "50 g too much", "More water in all"},
		{"flour over", "preferment", []leaves.Preset{to("lab.preferment", 800), to("lab.preferment water", 40)}, "too much is already in it", "More flour in all"},
		{"no flour in the whole", "preferment", []leaves.Preset{to("lab.flour", 0)}, "There is no flour in the whole dough.", "500 g of flour"},
		{"too warm", "water", []leaves.Preset{to("lab.flour warmth", 10), to("lab.room", 20)}, "warmer than 35 °C", "A cooler dough"},
		{"too warm with a preferment", "water with a preferment", []leaves.Preset{to("lab.flour warmth", 10), to("lab.room", 20)}, "warmer than 35 °C", "A cooler dough"},
		{"frozen", "water", []leaves.Preset{to("lab.flour warmth", 38), to("lab.room", 38)}, "at freezing or below it", "A warmer dough"},
		{"cooled by mixing", "mixing", []leaves.Preset{to("lab.dough came", 10)}, "mixing would have cooled the dough", ""},
		{"ice for nothing", "ice", []leaves.Preset{to("lab.tap", 8)}, "no warmer than the water you want", "Cooler water"},
		{"ice at freezing", "ice", []leaves.Preset{to("lab.needed", 0)}, "Water at freezing or below it cannot be mixed in.", "Water at 1 °C"},
		{"a loaf that gained", "loss", []leaves.Preset{to("lab.loaf", 950)}, "cannot weigh more than the dough", "A loaf of 900 g"},
		{"a protein beyond both", "blend", []leaves.Preset{to("lab.aim", 130)}, "is not between 9% and 12%", "Want 12%"},
		{"two flours alike", "blend", []leaves.Preset{to("lab.second", 120), to("lab.aim", 130)}, "Both flours hold the same protein", ""},
		{"two bases", "blend", []leaves.Preset{to("lab.first basis", 1)}, "They cannot be mixed.", "Both as sold"},
		{"nothing to do", "plan", none, "Every step is left out", "The first steps"},
		{"passed", "plan", []leaves.Preset{to("lab.ready day", 0)}, "which has passed", "Ready a day later"},
		{"a circle", "plan", []leaves.Preset{to(step(1, "after"), 3)}, "a circle", "Put them in order"},
		{"no length", "plan", []leaves.Preset{to(step(2, "length"), 0)}, "has no length. We do not fill it in.", "Leave it out"},
		{"no length, set", "plan", []leaves.Preset{to(step(2, "length"), 0)}, "has no length", "Set its length"},
	} {
		p := page(t, at(lab, c.view), c.puts...)
		holds(t, p, refused, c.why)
		if c.mend == "" {
			continue
		}
		act, has := p.Ways[c.mend]
		if !has {
			t.Errorf("%s: no button %q", c.name, c.mend)
			continue
		}
		if act.Kind == leaves.Goes { // to the page on which it is mended
			continue
		}
		b := testkit.Book()
		set := dials.Set{}
		for _, put := range c.puts {
			set = b.Rack().With(set, put.Dial, put.To)
		}
		for _, put := range act.Sets {
			set = b.Rack().With(set, put.Dial, put.To)
		}
		for _, dial := range act.Dials {
			set = b.Rack().With(set, dial, b.Rack()[dial].First)
		}
		now, _ := b.Leaf(at(lab, c.view), set)
		if said := leafkit.Of(now).Says(); strings.Contains(said, c.why) {
			t.Errorf("%s: %q does not mend it", c.name, c.mend)
		}
	}
}

// FR-083: a beginning on a day before today says how many days ago it was; one of today and of a day to come name theirs.
func TestThePlansDays(t *testing.T) {
	t.Parallel()
	const twoDays = 2 * 24 * 60
	length := func(i, to int) leaves.Preset {
		return leaves.Preset{Dial: fmt.Sprintf("lab.step %d length", i), To: to}
	}
	early := page(t, at(lab, "plan"), to("lab.ready day", 0), length(1, twoDays), length(2, twoDays))
	holds(t, early, " days ago", refused)
	holds(t, page(t, at(lab, "plan"), to("lab.ready day", 0), to("lab.ready at", 4)), "18:55 yesterday", refused)
	holds(t, page(t, at(lab, "plan"), to("lab.ready day", 3)), "in 3 days")
	one := page(t, leaves.At(lab, "plan step", "1"))
	holds(t, one, "Step: mix", "in the plan", "Its length", "It comes after")
	holds(t, page(t, leaves.At(lab, "plan step", "0")), "left out of the plan", "Take it in", "nothing")
}

// FR-009, FR-073: a setting stays from one tool to the next, stays within its limits and goes back to its first by one tap.
func TestSettingsStay(t *testing.T) {
	t.Parallel()
	const beyond, most = 999999, "20,000 g"
	flour := to("lab.flour", 600)
	for _, view := range []string{"percent", "loaves", "preferment"} {
		holds(t, page(t, at(lab, view), flour), "600 g")
	}
	holds(t, page(t, at(lab, "percent"), to("lab.flour", beyond)), "flour | 100% | "+most)
	again, has := page(t, at(lab, "water"), to("lab.warmth", 30)).Ways["Start again"]
	if !has || again.Kind != leaves.Resets || len(again.Dials) == 0 {
		t.Errorf("Start again is %+v", again)
	}
	jar := page(t, at(lab, "starter")).Ways["As a preferment"]
	if jar.Link != at(lab, "preferment") || len(jar.Sets) == 0 {
		t.Errorf("a fed starter goes on as %+v", jar)
	}
}

// Drawings where names stand together: a protein at each end of the line and three on one place.
func TestCrowdedDrawings(t *testing.T) {
	t.Parallel()
	for _, c := range [][3]int{{200, 0, 100}, {0, 200, 100}, {100, 100, 100}, {5, 0, 5}} {
		holds(t, page(t, at(lab, "blend"), to("lab.first", c[0]), to("lab.second", c[1]), to("lab.aim", c[2])), "first", "second", "wanted")
	}
}
