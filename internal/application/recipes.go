package application

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/told"
)

// The groups of the recipes in the data.
const (
	fromWiki  = "Wikibooks"
	fromBooks = "Old books"
)

const cookbook = "Wikibooks Cookbook, CC BY-SA 4.0. Two cookery books of the United States, public domain there. The source stands on each recipe."

// missing names the breads that a reader may look for and that no free recipe was found for (FR-063).
const missing = "Not here, since no free recipe was found: pizza dough, brioche, panettone, crumpets, lavash, mantou, pumpernickel and bread without gluten."

// picks are what the recipes are chosen by: each a dial that stands at 0 for all of them.
var picks = []struct {
	dial, name string
	across     [2]int
	of         []box
}{
	{"recipes.raised", "Raised by", [2]int{3, 3}, []box{{"yeast", "yeast"}, {"powder or soda", "powder or soda"}, {"yeast and powder", "yeast and powder"}, {"sourdough", "sourdough"}, {"none named", "none named"}}},
	{"recipes.cooked", "Cooked", [2]int{4, 4}, []box{{"oven", "oven"}, {"pan or griddle", "pan or griddle"}, {"steamed", "steamed"}, {"deep fried", "deep fried"}}},
	{"recipes.from", "From", [2]int{2, 2}, []box{{"Wikibooks", fromWiki}, {"old books", fromBooks}}},
}

func (b *Book) recipesRack(r dials.Rack) {
	for _, p := range picks {
		r[p.dial] = upTo(len(p.of))
	}
}

// chosenRecipes are those that are raised, cooked and sourced as the dials say.
func (b *Book) chosenRecipes(d leaves.Reckoner) (of []*almanac.Recipe, names, on []string) {
	want := make([]string, len(picks))
	for i, p := range picks {
		if n := d.At(p.dial); n > 0 {
			want[i] = p.of[n-1].of
			names, on = append(names, p.of[n-1].name), append(on, p.dial)
		}
	}
	return b.Almanac.Recipes.Where(func(r *almanac.Recipe) bool {
		return b.Mixes.One(r.ID).Is(want[0], want[1]) && (want[2] == "" || r.Group == want[2])
	}), names, on
}

// tallied is how many recipes fall under each of a pick's boxes, as bars.
func (b *Book) tallied(n, low, most int, d leaves.Reckoner) leaves.Draw {
	var of []across
	for i, x := range picks[n].of {
		many := len(b.Almanac.Recipes.Where(func(r *almanac.Recipe) bool {
			m := b.Mixes.One(r.ID)
			return []bool{m.Is(x.of, ""), m.Is("", x.of), r.Group == x.of}[n]
		}))
		to := i + 1
		if d.At(picks[n].dial) == to { // a second tap takes it away
			to = 0
		}
		of = append(of, across{name: x.name, said: figure(many), value: float64(many), act: leaves.Put(leaves.Preset{Dial: picks[n].dial, To: to})})
	}
	return barred{left: 330, right: 100, fill: []leaves.Fill{flourFill, crustFill, restFill}[n], low: low, most: most}.of(of)
}

// uncounted says what the bars leave out and what they count twice.
func (b *Book) uncounted() string {
	var both, silent, twice int
	for _, r := range b.Almanac.Recipes.All() {
		m := b.Mixes.One(r.ID)
		if !slices.ContainsFunc(picks[0].of, func(x box) bool { return x.of == m.Raised }) {
			both++
		}
		switch {
		case len(m.Cooked) == 0:
			silent++
		case len(m.Cooked) > 1:
			twice++
		}
	}
	return fmt.Sprintf("In no bar: %d raised by sourdough and yeast, %d that name no heat. In two bars: %d cooked in two ways.", both, silent, twice)
}

// recipeRows are recipes with what raises them and how they are cooked.
func (b *Book) recipeRows(of []*almanac.Recipe) []leaves.Item {
	rows := b.pages.RecipeRows(of)
	for i, r := range of {
		m := b.Mixes.One(r.ID)
		heat := "heat not named"
		if len(m.Cooked) > 0 {
			heat = strings.Join(m.Cooked, ", ")
		}
		rows[i].Under, rows[i].End = "raised by: "+m.Raised+"; "+heat, ""
		if r.Year > 0 {
			rows[i].End = figure(r.Year)
		}
	}
	return rows
}

// recipes is the list of them, those that are chosen or all (FR-063).
func (b *Book) recipes(from int, d leaves.Reckoner) leaves.Leaf {
	const wide, tall = 8, 8
	of, names, on := b.chosenRecipes(d)
	group := func(name string) int {
		return len(b.Almanac.Recipes.Where(func(r *almanac.Recipe) bool { return r.Group == name }))
	}
	title, right := count(len(of), "recipe"), fmt.Sprintf("%d from Wikibooks, %d from old books", group(fromWiki), group(fromBooks))
	out := leaves.Leaf{Title: "Recipes", Kind: compendium.Sourced, Credit: cookbook, Middle: back(Workshop), Listing: leaves.Listing{Rows: len(of), Wide: wide, Tall: tall}, Foot: []leaves.Button{way("Choose", Workshop, pickView, "")}}
	if len(names) > 0 {
		right = strings.Join(names, ", ")
		out.Foot = append(out.Foot, leaves.Button{Label: "All of them", Act: leaves.Reset(on...)})
	}
	rows := func(each, low int) leaves.Items {
		at := leaves.PartOf(len(of), each, from)
		return leaves.Items{Rows: b.recipeRows(of[at.From:at.To]), Low: low, Most: 126}
	}
	none := func(rows leaves.Items) leaves.Block {
		if len(of) == 0 {
			return says("No recipe here has all of that. Take one of them away: " + strings.Join(names, ", ") + ".")
		}
		return rows
	}
	side := func(low int) []leaves.Block {
		return []leaves.Block{bar("Raised by", "tap to choose"), b.tallied(0, low, 64, d), bar("Cooked", "tap to choose"), b.tallied(1, low, 64, d)}
	}
	out.Wide = []leaves.Column{{Share: 1.1, Blocks: []leaves.Block{bar(title, right), none(rows(wide, 96))}}, {Share: 1, Blocks: append(side(56), leaves.Note{Words: b.uncounted() + " " + missing})}}
	out.Tall = append(append([]leaves.Block{bar(title, right), none(rows(tall, 90))}, side(48)...), leaves.Note{Words: b.uncounted() + " " + missing})
	return out
}

// pick is the page that chooses among them.
func (b *Book) pick(d leaves.Reckoner) leaves.Leaf {
	of, names, on := b.chosenRecipes(d)
	page := func(layout int) (out []leaves.Block) {
		for _, p := range picks {
			choices := leaves.Choices{Title: p.name, Across: p.across[layout], Low: 92, Most: 120}
			for i, x := range p.of {
				to := i + 1
				if d.At(p.dial) == to {
					to = 0
				}
				one := chosen(x.name, p.dial, to)
				one.On = to == 0
				choices.Of = append(choices.Of, one)
			}
			out = append(out, choices)
		}
		said := "Nothing is chosen: all of them stand in the list."
		if len(names) > 0 {
			said = "Chosen: " + strings.Join(names, ", ") + "."
		}
		return append(out, says(said, "Of a recipe that names no heat we do not guess one."), leaves.Big{Label: "Recipes with all of that", Value: figure(len(of))})
	}
	out := leaves.Leaf{Title: "Choose recipes", Kind: compendium.Sourced, Credit: cookbook, Middle: way("Recipes", Workshop, recipesView, ""), Wide: []leaves.Column{{Share: 1, Blocks: page(0)}}, Tall: page(1)}
	if len(of) > 0 {
		out.Foot = append(out.Foot, way("Show them", Workshop, recipesView, ""))
	}
	if len(on) > 0 {
		out.Foot = append(out.Foot, leaves.Button{Label: "Choose none", Act: leaves.Reset(on...)})
	}
	return out
}

// recipesWay leads to the one recipe of a bread or to the list of them.
func (b *Book) recipesWay(ref told.Ref, made []*almanac.Recipe) leaves.Button {
	if len(made) == 1 {
		return leaves.Button{Label: "A recipe for it", Act: b.pages.Act(told.Ref(almanac.RecipeSort + "/" + made[0].ID))}
	}
	return way(fmt.Sprintf("%d recipes for it", len(made)), Workshop, recipesOfView, string(ref))
}

// recipesOf are the recipes of one bread.
func (b *Book) recipesOf(ref told.Ref, from int) (leaves.Leaf, bool) {
	of := b.Almanac.Making(ref)
	if len(of) == 0 {
		return leaves.Leaf{}, false
	}
	name := b.Almanac.One(ref).Name
	return compendium.List{Title: "Recipes: " + name, Credit: cookbook, Rows: b.recipeRows(of), Wide: 14, Tall: 14, Middle: leaves.Button{Label: "The bread", Act: b.pages.Act(ref)}}.Leaf(from), true
}

// What is said under the words of a recipe (FR-064, FR-065).
const (
	ownTimes  = "The times and the heat are the recipe's own. Your dough goes by its own warmth: judge it by eye."
	noWeights = "It states no weights for its flour, so no percentages are worked out here."
	noCake    = "The book does not say how heavy its cake of yeast is, so no percentages are worked out here."
	oldShorts = "Tb.: tablespoon; tsp.: teaspoon; c.: cup; pt.: pint; qt.: quart, all of the United States."
	otherSums = "The percentages are worked out here from its weights; the page of the source prints others."
)

func (b *Book) asides(r *almanac.Recipe) []string {
	m := b.Mixes.One(r.ID)
	all := strings.Join(r.Amounts, " ")
	out := ownTimes
	switch {
	case len(m.Parts) > 0 && m.Differs:
		out += " " + otherSums
	case len(m.Parts) > 0:
	case r.Old && strings.Contains(all, "cake"):
		out += " " + noCake
	default:
		out += " " + noWeights
	}
	if slices.ContainsFunc([]string{"Tb.", "tsp.", "c.", "pt.", "qt."}, func(s string) bool { return strings.Contains(all, " "+s) }) {
		out += " " + oldShorts
	}
	return []string{out}
}

// recipe is the page of one, whole in the words of its source; where it states its weights each stands with its share of
// the flour (FR-064).
func (b *Book) recipe(id string, from int) (leaves.Leaf, bool) {
	r := b.Almanac.Recipes.One(id)
	if r == nil {
		return leaves.Leaf{}, false
	}
	var foot []leaves.Button
	if len(b.Mixes.One(id).Parts) > 0 {
		foot = append(foot, way("Its percentages", Workshop, percentsOfView, id))
	}
	foot = append(foot, way("More or fewer loaves", Laboratory, scalerView, ""))
	if r.Old {
		foot = append(foot, way("About the book", Workshop, aboutBookView, volume(id)))
	}
	return b.pages.Recipe(id, from, foot...)
}

// partFill is how a part of a dough is filled, by what it is called.
func partFill(name string) leaves.Fill {
	name = strings.ToLower(name)
	for _, p := range []struct {
		of   []string
		fill leaves.Fill
	}{
		{[]string{"yeast", "starter", "baking"}, yeastFill}, {[]string{"flour", "meal", "semolina", "bulgur", "oats"}, flourFill}, {[]string{"water", "milk", "buttermilk", "beer"}, waterFill},
		{[]string{"salt"}, saltFill}, {[]string{"oil", "butter", "fat", "shortening", "margarine"}, crustFill},
	} {
		if slices.ContainsFunc(p.of, func(w string) bool { return strings.Contains(name, w) }) {
			return p.fill
		}
	}
	return restFill
}

// plainly is the name of a part without what the recipe adds to it, which stands on the recipe's own page.
func plainly(name string) string {
	for _, more := range []string{" (", ",", " or "} {
		name, _, _ = strings.Cut(name, more)
	}
	return name
}

// percentsOf is the weights of a recipe as bars beside the flour (FR-064).
func (b *Book) percentsOf(id string) (leaves.Leaf, bool) {
	m, r := b.Mixes.One(id), b.Almanac.Recipes.One(id)
	if r == nil || len(m.Parts) == 0 {
		return leaves.Leaf{}, false
	}
	parts := make([]weighing, len(m.Parts))
	sum := 0.0
	for i, p := range m.Parts {
		parts[i] = weighing{plainly(p.Name), p.Grams, p.Percent, partFill(p.Name)}
		sum += p.Grams
	}
	slices.SortStableFunc(parts, func(x, y weighing) int { return int(math.Copysign(1, y.percent-x.percent)) })
	left := []leaves.Block{bar("Weights and baker's percentages", "the flour is 100%"), leaves.Draw{What: percents(parts, 470, largest(parts)), Low: 58 * len(parts), Most: 130 * len(parts), Weight: 1}}
	right := []leaves.Block{leaves.Name{Name: r.Name, Under: r.Book}, leaves.Facts{Rows: [][2]string{{"All that is weighed", leaves.Num(math.Round(sum)) + " g"}, {"Raised by", m.Raised}}}}
	if m.Differs {
		right = append(right, leaves.Note{Words: otherSums})
	}
	if m.Bath {
		right = append(right, leaves.Note{Words: "What it is boiled or fried in is no part of the dough and has no bar."})
	}
	right = append(right, says(b.said(percentView)...), leaves.Note{Words: "Parts that the recipe gives by measure alone have no bar."})
	return beside(leaves.Leaf{
		Title: "Its percentages", Kind: compendium.WorkedOut, Credit: "Recipe: " + r.From.Name + ", " + r.From.Licence + ". " + b.pages.Credit(b.one(words, percentView).Words), Middle: leaves.Button{Label: "The recipe", Act: b.pages.Act(told.Ref(almanac.RecipeSort + "/" + id))},
		Foot: []leaves.Button{way("Work out your own", Laboratory, percentView, ""), way("More or fewer loaves", Laboratory, scalerView, "")},
	}, 1.6, left, right), true
}

// volume is the book of an old recipe, which its ID opens with.
func volume(id string) string {
	of, _, _ := strings.Cut(id, "-")
	return of
}

// aboutBook is what an old book is and which of its recipes are here.
func (b *Book) aboutBook(id string, from int) (leaves.Leaf, bool) {
	of := b.Almanac.Recipes.Where(func(x *almanac.Recipe) bool { return x.Old && volume(x.ID) == id })
	if len(of) == 0 {
		return leaves.Leaf{}, false
	}
	r := of[0]
	return compendium.List{
		Title: "About the book", Credit: r.From.Name + ", " + r.From.Licence + ", by way of Project Gutenberg.", Rows: b.recipeRows(of), Wide: 10, Tall: 12, Middle: way("Recipes", Workshop, recipesView, ""),
		Over: []leaves.Block{leaves.Name{Name: r.Book, Under: fmt.Sprintf("%d, the United States; %s here", r.Year, count(len(of), "recipe"))}, says(oldShorts, compendium.AsHistory)},
	}.Leaf(from), true
}
