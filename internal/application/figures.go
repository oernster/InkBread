package application

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/countries"

	"inkbread/internal/domain/world"
)

// What more than one subject is told by.
const (
	papers    = "The papers that Studies names"
	oneStudy  = "Each chart is of one study: its flour, its oven, its loaves. None foretells yours."
	bodies    = "Food Standards Agency, Open Government Licence v3.0; U.S. Food and Drug Administration and CDC, public domain"
	leftAlone = "Left out everywhere: advice on health, prices, one rising time for everyone, which bread is best."
)

// behind is, for each subject, whose words and figures it is told by.
var behind = [][]string{
	{wiki, "Where a bread is told of is what its article says; no figure of its age or its first place is ours."},
	{wiki, register, countries.Told},
	{wiki},
	{wiki, fao, papers},
	{wiki, papers},
	{wiki, papers, "The Bread and Flour Regulations 1998 and 21 CFR 136 and 137", bodies},
	{wiki, papers + "; curves are read off their figures"},
	{army, cookbook, bodies},
	{faultsBy + " The sorts of cause are ours."},
	{wiki, "Patents of the United States, read on Google Patents"},
	{"Rules for water and ice: " + army, wiki},
	{"Whatever is written there is yours. A formula begun from a recipe held here has its words: " + cookbook},
}

// covered says for a subject what its numbers cover and what they leave out (FR-004).
func (b *Book) covered(of leaves.Subject) string {
	n := func(sort string) int { return len(b.all(sort)) }
	switch of {
	case Breads:
		return b.howMany() + " They are those that our sources describe, not all there are. Crumb, density and keeping stand only where a source gives them."
	case World:
		asked := len(b.Names) - len(b.Names.Of(world.Registered))
		return fmt.Sprintf("%d countries and peoples where a bread is told of, none a proof of where it began. Of %d protected names, %d are applied for and not registered.", n(land), len(b.Names), asked)
	case Customs:
		return fmt.Sprintf("%d customs that our sources tell of, not all there are.", n(custom))
	case Grain:
		return fmt.Sprintf("%d grains and what stands in for grain; %d flours and meals. ", n(grain), n(flour)) + weighed
	case Mill:
		return fmt.Sprintf("%d mills and machines; %d ovens, griddles and other ways to bake.", n(mill), n(oven))
	case Dough, Oven:
		return oneStudy
	case Workshop:
		return fmt.Sprintf("%d steps, %d tools and %d recipes, whole. None was baked for this app.", n(step), n(tool), len(b.Almanac.Recipes.All()))
	case Faults:
		return fmt.Sprintf("%d faults, as one manual tells them.", n(fault))
	case Mine:
		return "Your own bakes, formulas, starters and flours. The shares, sums and losses are worked out here from your figures; what you did not write down is never filled in."
	case History:
		return fmt.Sprintf("%d people and %s. ", len(b.Almanac.People.All()), count(len(b.Almanac.Patents.All()), "patent")) + b.leaning()
	}
	return "The rules are the army manual's or plain sums. The rule for water with a preferment is our own. " + leftAlone
}

// Behind is a subject's part of About these figures: what its numbers cover, then its sources (FR-004).
func (b *Book) Behind(of leaves.Subject) []string {
	return append([]string{b.covered(of)}, behind[of-1]...)
}

// FindTitle heads the search (FR-014).
func (*Book) FindTitle() string { return "Find a bread and all about it" }

// finds are the sorts that Find finds under each subject.
var finds = map[leaves.Subject][]string{
	Breads: {bread}, World: {land}, Customs: {custom}, Grain: {grain, flour}, Mill: {mill, oven}, Dough: {topic, study},
	Workshop: {step, tool, almanac.RecipeSort}, Faults: {fault}, History: {almanac.MomentSort, almanac.PersonSort, almanac.PatentSort},
}

// sorted are what the search calls a sort where that is not its own name.
var sorted = map[string]string{land: "country", topic: "subject of dough"}

// alone are the pages under each subject that are of no one thing, which Find finds by their titles.
var alone = map[leaves.Subject][]string{
	World: {maizeView, steamedView, africaView, protectedView}, Customs: {lavashView}, Grain: {kernelView, wheatsView, harvestView}, Mill: {grindView, tandoorView},
	Dough: {saltView, glutenView, yeastView, riseView, sourdoughView, strengthView, lawView, safetyView}, Oven: {"", springView, heatView, coreView, crustView, stalingView},
	History: {earlyView}, Laboratory: {percentView, scalerView, prefermentView, starterView, waterView, lossView, blendView, unitsView, planView, iceView},
}

// Entries are what Find finds under a subject, each with its sort (FR-014).
func (b *Book) Entries(of leaves.Subject) []leaves.Entry {
	if of == Mine {
		return b.mine.Entries()
	}
	out := leaves.PagesOf(b, of, alone[of]...)
	if of == World {
		out = append(out, b.nameEntries()...)
	}
	for _, sort := range finds[of] {
		some := b.pages.Entries(sort)
		for i := range some {
			b.sortedAs(sort, &some[i])
		}
		out = append(out, some...)
	}
	return out
}

// sortedAs has a thing found say its sort. A paper goes by the page it is charted on, since its title has no room.
func (b *Book) sortedAs(sort string, e *leaves.Entry) {
	const long = 60                 // letters that have room under a name
	if sort == almanac.RecipeSort { // it says so already
		return
	}
	if sort == study {
		e.Also = append(slices.Clone(e.Also), e.Name)
		charted, _ := b.pages.Link(b.one(study, strings.TrimPrefix(e.Key, study+"/")).See[0])
		e.Name = "The study behind: " + charted.Name
	}
	under := e.Under
	if e.Under = sort; sorted[sort] != "" {
		e.Under = sorted[sort]
	}
	if whole := e.Under + ": " + under; under != "" && utf8.RuneCountInString(whole) <= long {
		e.Under = whole
	}
}
