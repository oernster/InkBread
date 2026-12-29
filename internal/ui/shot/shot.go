// Package shot draws the app's screens as the tablet shows them, one of each in both layouts. They are the
// pictures in the README and on the project site, written by cmd/screenshot; they are also how a change to a
// screen is looked at.
package shot

import (
	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/application/logging"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/surface"
	data "remarkablepro-common/domain/told"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/shots"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/leaf"
	"remarkablepro-common/ui/screens"

	"inkbread/internal/application"
	"inkbread/internal/ui/look"
)

// Screen is a page by the name of its drawing. Set are the dials that are not as at the first start; Taps are what is
// tapped there, one after another.
type Screen struct {
	Name string
	At   leaves.Link
	Set  application.Settings
	Taps []string
}

// Noon is the hour the pictures are drawn at, in minutes of the day: a plan may begin no earlier.
func Noon() int { return 12 * 60 }

// All are the screens that were drawn before the app was written.
func All(b *application.Book) []Screen {
	see := func(name, ref string) Screen { return Screen{Name: name, At: b.Leads(data.Ref(ref))} }
	on := func(name string, s leaves.Subject, view, id string) Screen {
		return Screen{Name: name, At: leaves.At(s, view, id)}
	}
	set := func(s Screen, to application.Settings) Screen { s.Set = to; return s }
	return []Screen{
		{Name: "front"},
		on("breads", application.Breads, "", ""), on("rings", application.Breads, "shape", "Ring"), on("list", application.Breads, "all", ""), on("choose", application.Breads, "choose", ""),
		see("bread", "bread/challah"), see("neighbour", "bread/injera"), see("short", "bread/coppia-ferrarese"), see("unsettled", "bread/borodinsky-bread"), on("compare", application.Breads, "compare", ""),
		on("world", application.World, "", ""), see("country", "land/IN"), see("maize", "page/maize"), see("steamed", "page/steamed"), see("africa", "page/africa"), see("protected", "page/protected"),
		on("customs", application.Customs, "", ""), see("custom", "custom/bread-and-salt"), see("lavash", "page/lavash"),
		on("grains", application.Grain, "", ""), see("grain", "grain/rye"), see("kernel", "page/kernel"), see("wheats", "page/wheats"), see("flours", "page/flours"), see("harvest", "page/harvest"),
		on("mills", application.Mill, "", ""), see("mill", "mill/panemone-windmill"), see("grind", "page/grind"), on("ovens", application.Mill, "ovens", ""), on("tandoor", application.Mill, "tandoor", ""),
		on("dough", application.Dough, "", ""), see("salt", "page/salt"), see("gluten", "page/gluten"), see("yeast", "page/yeast"), see("rise", "page/rise"), see("sourdough", "page/sourdough"), see("strength", "page/strength"), see("law", "page/law"), see("safety", "page/safety"),
		on("oven", application.Oven, "", ""), see("spring", "page/spring"), see("heat", "page/heat"), see("core", "page/core"), see("crust", "page/crust"), see("staling", "page/staling"),
		on("workshop", application.Workshop, "", ""), see("step", "step/mix"), on("tools", application.Workshop, "tools", ""), on("recipes", application.Workshop, "recipes", ""), see("recipe", "recipe/wb-4658422"), see("oldrecipe", "recipe/pg9935-7117"), on("percentages", application.Workshop, "percents of", "wb-4658422"),
		on("faults", application.Faults, "", ""), see("fault", "fault/lack-of-volume"),
		on("history", application.History, "", ""), see("early", "page/early"), see("moment", "moment/bakeries-under-the-ash"), on("people", application.History, compendium.PeopleView, ""), see("person", "person/lee"),
		on("laboratory", application.Laboratory, "", ""), see("percent", "page/percent"), on("scaler", application.Laboratory, "loaves", ""), see("preferment", "page/preferment"), see("starter", "page/starter"), see("water", "page/water"), on("waterpre", application.Laboratory, "water with a preferment", ""),
		see("loss", "page/loss"), on("blend", application.Laboratory, "blend", ""), on("units", application.Laboratory, "units", ""), see("plan", "page/plan"), set(see("refused", "page/preferment"), application.Settings{"lab.preferment": 800}),
		// Kinds of page that had no drawing of their own.
		set(on("chosen", application.Breads, "choose", ""), application.Settings{"choose.raised": 2, "choose.grain": 3}), on("group", application.Breads, "group", "cooked:steam"), on("change", application.Breads, "change", "first"),
		on("where", application.World, "where", "mill/panemone-windmill"), on("nearer", application.World, "nearer", ""), on("names", application.World, "names", ""), on("class", application.Customs, "class", "feast"),
		on("allgrains", application.Grain, "grains", ""), on("harvested", application.Grain, "harvested", ""), on("crops", application.Grain, "crops", ""), on("allmills", application.Mill, "mills", ""), on("byoven", application.Mill, "by oven", ""),
		see("ovenpage", "oven/tandoor"), see("flour", "flour/rice-flour"), on("topics", application.Dough, "topics", ""), see("topic", "topic/preferments"), on("studies", application.Dough, "studies", ""), see("study", "study/PMC5575641"),
		see("tool", "tool/lame"), on("pick", application.Workshop, "pick", ""), on("recipesof", application.Workshop, "recipes of", "bread/focaccia"), see("headed", "recipe/wb-4658399"), on("book", application.Workshop, "book", "pg9935"),
		on("causes", application.Faults, "causes", ""), on("cause", application.Faults, "cause", "0"), on("trades", application.History, "trades", ""), see("patent", "patent/US524042A"),
		on("tin", application.Laboratory, "tin", ""), on("mixing", application.Laboratory, "mixing", ""), on("ice", application.Laboratory, "ice", ""), on("cut", application.Laboratory, "cut", ""), on("how", application.Laboratory, "how", ""), on("planstep", application.Laboratory, "plan step", "2"),
	}
}

// Fresh are the experiments as they first start.
type Fresh struct{ Set application.Settings }

func (f Fresh) Read() (application.Settings, error) { return f.Set, nil }
func (Fresh) Write(application.Settings) error      { return nil }

// Draw draws the screens that are wanted over what is built in, all of them where wants is nil. What a picture had
// no room for is logged.
func Draw(held application.Held, today func() dates.Date, about screens.About, pictures atlas.Pictures, log logging.Logger, wants func(name string) bool) ([]shots.Shot, error) {
	fonts, err := canvas.NewFonts()
	if err != nil {
		return nil, err
	}
	b := application.New(held, application.Clock{Today: today, Minute: Noon}, Unwritten(log))
	var out []shots.Shot
	draw := func(name string, l surface.Layout, p *leaf.Painter, desk func() *leaves.Desk) {
		if wants != nil && !wants(name) {
			return
		}
		of := leaf.Shown(desk(), p, "")
		if len(of.Cut) > 0 {
			log.Printf("%s, %s: no room for %q", name, l, of.Cut)
		}
		out = append(out, shots.Of("inkbread", name, l, of.Frame))
	}
	painters := look.Painters(fonts, about, pictures)
	for l, p := range map[surface.Layout]*leaf.Painter{surface.Landscape: painters.Landscape, surface.Portrait: painters.Portrait} {
		for _, s := range All(b) {
			draw(s.Name, l, p, func() *leaves.Desk { return s.Desk(b, log) })
		}
		for _, s := range Mine(held, log) {
			draw(s.Name, l, p, func() *leaves.Desk { return Screen{At: s.At}.Desk(s.Book, log) })
		}
	}
	return out, nil
}

// Desk is the screen's own with its page open.
func (s Screen) Desk(b *application.Book, log logging.Logger) *leaves.Desk {
	d := leaves.Open(b, Fresh{Set: s.Set}, shots.Nowhere[leaves.Page]{}, &shots.Notebooks{}, log)
	if s.At.Subject != 0 {
		d.Do(leaves.To(s.At))
	}
	for _, label := range s.Taps {
		of, _ := d.Leaf()
		for _, button := range of.Foot {
			if button.Label == label {
				d.Do(button.Act)
				break
			}
		}
	}
	return d
}
