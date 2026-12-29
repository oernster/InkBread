package application

import (
	"fmt"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/told"
)

// The views of Workshop.
const (
	stepView       = "step"
	toolView       = "tool"
	toolsView      = "tools"
	recipesView    = "recipes"
	recipeView     = "recipe"
	recipesOfView  = "recipes of"
	pickView       = "pick"
	percentsOfView = "percents of"
	aboutBookView  = "book"
)

func (b *Book) workshop(at leaves.Link, d leaves.Reckoner) (leaves.Leaf, bool) {
	switch at.View {
	case "":
		return b.steps(), true
	case stepView:
		return b.aStep(at.ID)
	case toolsView:
		return b.tools(at.From), true
	case toolView:
		return b.thing(tool, at.ID, b.all(tool), nil)
	case recipesView:
		return b.recipes(at.From, d), true
	case pickView:
		return b.pick(d), true
	case recipesOfView:
		return b.recipesOf(told.Ref(at.ID), at.From)
	case recipeView:
		return b.recipe(at.ID, at.From)
	case percentsOfView:
		return b.percentsOf(at.ID)
	case aboutBookView:
		return b.aboutBook(at.ID, at.From)
	}
	return leaves.Leaf{}, false
}

// steps is the way from scales to rack (FR-060).
func (b *Book) steps() leaves.Leaf {
	page := func(across int) []leaves.Block {
		return []leaves.Block{bar(fmt.Sprintf("From scales to rack in %d steps", len(b.all(step))), "an army bakery's of 1941; tap one"), leaves.Draw{What: b.stairs(across), Low: 900, Weight: 1}}
	}
	return leaves.Leaf{
		Title: subjects[Workshop-1], Kind: compendium.Sourced, Credit: "Steps: " + army + ". " + eachOwn,
		Wide: []leaves.Column{{Share: 1, Blocks: page(6)}}, Tall: page(3),
		Foot: []leaves.Button{way(count(len(b.Almanac.Recipes.All()), "recipe"), Workshop, recipesView, ""), way("Tools", Workshop, toolsView, ""), way("Faults", Faults, "", ""), way("Raw flour", Dough, safetyView, "")},
	}
}

// stairs are the steps in order; one that has a photograph shows it, another its number.
func (b *Book) stairs(across int) leaves.Drawing {
	const gap, inside, under, big, low, up, px, least = 6, 20, 104, 120, 60, 34, 42, 30
	return func(r leaves.Room) (out []leaves.Mark) {
		of := b.all(step)
		each, deep := r.W/float64(across), r.H/float64((len(of)+across-1)/across)
		for i, t := range of {
			x, y := each*float64(i%across), deep*float64(i/across)
			name := t.Name
			out = append(out, leaves.Box(x+gap, y+gap, each-2*gap, deep-2*gap-2, white, 4))
			if face := b.pages.Face(t); face.Has() {
				name = figure(i+1) + " " + name
				out = append(out, leaves.Photo{Picture: face, X: x + inside, Y: y + inside, W: each - 2*inside, H: deep - under})
			} else {
				out = append(out, text(figure(i+1), x+each/2, y+(deep-low)/2+px, big, leaves.Middle, leaves.Titled, 0))
			}
			said := text(name, x+each/2, y+deep-up, px, leaves.Middle, leaves.Bold, each-2*inside)
			said.Least = least
			out = append(out, said, leaves.Tap{X: x, Y: y, W: each, H: deep, Act: b.pages.Act(told.Ref(step + "/" + t.ID))})
		}
		return out
	}
}

// baked is the step after which the dough is bread.
const baked = "bake"

// rawFlour are the authorities' words that stand wherever dough is handled (FR-061).
func (b *Book) rawFlour() []leaves.Block { return b.pages.Warned("raw-flour", "raw-taste") }

// aStep is the page of one, by the army's manual, with the words on raw flour on each before the oven.
func (b *Book) aStep(id string) (leaves.Leaf, bool) {
	return b.thing(step, id, b.all(step), func(_ *almanac.Thing, p *compendium.Page) {
		p.Shots = 1
		for _, t := range b.all(step) {
			if t.ID == baked {
				return
			}
			if t.ID == id {
				p.More = b.rawFlour()
				return
			}
		}
	})
}

// tools is the page of them (FR-062).
func (b *Book) tools(from int) leaves.Leaf {
	out := carded{
		Leaf: leaves.Leaf{Title: "Tools", Kind: compendium.Sourced, Credit: "Words: " + wiki + ". " + eachOwn, Middle: back(Workshop),
			Foot: []leaves.Button{way("Ovens", Mill, ovensView, ""), way("The laboratory's tests", Dough, strengthView, "")}},
		cards: b.cards(tool, b.all(tool), func(t *almanac.Thing) string { return t.Under }), wide: 12, tall: 12, across: 4, down: 3, lowWide: 290, lowTall: 345,
		over: []leaves.Block{bar(count(len(b.all(tool)), "tool")+" of the bread maker", "")}, under: []leaves.Block{says(b.said(toolsView)...)},
	}
	return out.from(from)
}
