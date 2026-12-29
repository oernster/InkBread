// Package application is what InkBread tells: a book of eleven subjects over what is built in and one of what
// the reader writes, each subject in files of its own.
package application

import (
	"slices"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/countries"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/molecules"
	"remarkablepro-common/domain/told"

	"inkbread/internal/domain/breads"
	"inkbread/internal/domain/measured"
	"inkbread/internal/domain/workshop"
	"inkbread/internal/domain/world"
)

// Name and Motto are what the app is called and what stands under it.
const (
	Name  = "InkBread"
	Motto = "From grain to golden crust"
)

// The subjects, in the order of the front page (FR-001).
const (
	Breads leaves.Subject = iota + 1
	World
	Customs
	Grain
	Mill
	Dough
	Oven
	Workshop
	Faults
	History
	Laboratory
	Mine // what the reader writes down
)

// The sorts of the things.
const (
	bread  = "bread"
	land   = "land"
	custom = "custom"
	grain  = "grain"
	flour  = "flour"
	mill   = "mill"
	oven   = "oven"
	topic  = "topic"
	study  = "study"
	step   = "step"
	tool   = "tool"
	fault  = "fault"
	words  = "words" // what the app's own pages quote
)

// Whose the words, the outlines and the figures are.
const (
	wiki     = "Wikipedia, CC BY-SA 4.0"
	unspoken = "Words: " + wiki + ", pronunciation left out."
	outlines = "Outlines: Natural Earth, public domain."
	eachOwn  = "Each photograph is credited on its own page."
	drawn    = "Drawn for InkBread."
	army     = "US War Department, TM 10-410, 1941, public domain"
	fao      = "FAO, FAOSTAT, CC BY 4.0"
	register = "eAmbrosia, the EU's register, CC BY 4.0."
)

// Settings are the dials as the reader left them, which the tablet keeps.
type Settings = dials.Set

// Held is what is built in.
type Held struct {
	Almanac   *almanac.Almanac
	Outlines  *countries.Outlines
	Breads    breads.List
	Customs   world.Customs
	Spots     []world.Spot
	Names     world.Names
	Mixes     workshop.Mixes
	Faults    workshop.Faults
	Crops     []*measured.Crop
	Sets      *measured.Sets
	Molecules []*molecules.Molecule
}

// Clock tells the day and how many minutes of it are past.
type Clock struct {
	Today  func() dates.Date
	Minute func() int
}

// Book is the app. It answers leaves.Book.
type Book struct {
	Held
	pages   compendium.Pages
	history *compendium.History
	clock   Clock
	mine    *diary.Diary
	sheet   sheet // what the figures of My bread are entered on
}

// New is the app over what is built in and what the reader wrote before.
func New(held Held, clock Clock, keeps diary.Deps) *Book {
	b := &Book{Held: held, clock: clock}
	b.pages = compendium.Pages{Of: held.Almanac, Rooms: rooms, Asides: b.asides}
	h := b.told()
	b.pages.Homes = h.Stands()
	for sort, home := range homes {
		b.pages.Homes[sort] = home
	}
	h.Pages = b.pages
	b.history = h.Opened()
	keeps.Today = clock.Today
	b.mine = b.opensMine(keeps)
	b.offersFlours()
	return b
}

// home is where the pages of a sort are and what one of them is called, with the way back to the page that lists them.
func home(one string, subject leaves.Subject, view, back string, to leaves.Link) compendium.Home {
	return compendium.Home{One: one, Subject: subject, View: view, Back: leaves.Button{Label: back, Act: leaves.To(to)}}
}

// opened is the page a subject opens on.
func opened(s leaves.Subject) leaves.Link { return leaves.At(s, "", "") }

// back is the way back to the page a subject opens on.
func back(s leaves.Subject) leaves.Button {
	return leaves.Button{Label: subjects[s-1], Act: leaves.To(opened(s))}
}

// way is a button that leads to a page.
func way(label string, s leaves.Subject, view, id string) leaves.Button {
	return leaves.Button{Label: label, Act: leaves.To(leaves.At(s, view, id))}
}

var homes = map[string]compendium.Home{
	bread:              home("the bread", Breads, breadView, subjects[Breads-1], opened(Breads)),
	land:               home("the country", World, countryView, subjects[World-1], opened(World)),
	custom:             home("the custom", Customs, customView, subjects[Customs-1], opened(Customs)),
	grain:              home("the grain", Grain, grainView, "Grains", opened(Grain)),
	flour:              home("the flour", Grain, flourView, "Flours", leaves.At(Grain, floursView, "")),
	mill:               home("the mill", Mill, millView, "Mills", opened(Mill)),
	oven:               home("the oven", Mill, ovenView, "Ovens", leaves.At(Mill, ovensView, "")),
	topic:              home("the subject", Dough, topicView, subjects[Dough-1], opened(Dough)),
	study:              home("the study", Dough, studyView, "Studies", leaves.At(Dough, studiesView, "")),
	step:               home("the step", Workshop, stepView, "Steps", opened(Workshop)),
	tool:               home("the tool", Workshop, toolView, "Tools", leaves.At(Workshop, toolsView, "")),
	almanac.RecipeSort: home("the recipe", Workshop, recipeView, "Recipes", leaves.At(Workshop, recipesView, "")),
	fault:              home("the fault", Faults, faultView, subjects[Faults-1], opened(Faults)),
}

var subjects = []string{"Breads", "The world", "Customs", "Grain and flour", "Mill and oven", "Dough", "In the oven", "Workshop", "Faults", "History", "Laboratory", "My bread"}

// Subjects are the names of the subjects.
func (*Book) Subjects() []string { return subjects }

// NotFor is why there is nothing to write on a page (FR-016).
func (*Book) NotFor() string { return "Notes are for a page about one thing." }

// Rack is the dials of the whole app.
func (b *Book) Rack() dials.Rack {
	r := dials.Rack{}
	b.breadsRack(r)
	b.worldRack(r)
	b.grainRack(r)
	b.recipesRack(r)
	b.labRack(r)
	return r
}

// Settled puts right what the dial turned has upset; no dial here upsets another.
func (*Book) Settled(set dials.Set, _ string) dials.Set { return set }

// Leaf is a page, whose ways on can be told apart (FR-001 to FR-088).
func (b *Book) Leaf(at leaves.Link, set dials.Set) (leaves.Leaf, bool) {
	of, has := b.leaf(at, leaves.Reckoner{Rack: b.Rack(), Set: set})
	if !has {
		return leaves.Leaf{}, false
	}
	return b.pages.Apart(at, of), true
}

func (b *Book) leaf(at leaves.Link, d leaves.Reckoner) (leaves.Leaf, bool) {
	switch at.Subject {
	case Breads:
		return b.breads(at, d)
	case World:
		return b.world(at, d)
	case Customs:
		return b.customs(at)
	case Grain:
		return b.grain(at, d)
	case Mill:
		return b.mill(at)
	case Dough:
		return b.dough(at)
	case Oven:
		return b.oven(at)
	case Workshop:
		return b.workshop(at, d)
	case Faults:
		return b.wrong(at)
	case History:
		return b.past(at)
	case Laboratory:
		return b.lab(at, d)
	case Mine:
		return b.ours(at, d)
	}
	return leaves.Leaf{}, false
}

// one is a thing by its sort and ID; nil for none.
func (b *Book) one(sort, id string) *almanac.Thing { return b.Almanac.Of(sort).One(id) }

// all are the things of a sort.
func (b *Book) all(sort string) []*almanac.Thing {
	return b.Almanac.Of(sort).Where(func(*almanac.Thing) bool { return true })
}

// some are the things of a sort by their IDs.
func (b *Book) some(sort string, ids ...string) (out []*almanac.Thing) {
	for _, id := range ids {
		out = append(out, b.one(sort, id))
	}
	return out
}

func (b *Book) many(sort, what string) string { return count(len(b.all(sort)), what) }

// thing is the page of one of a sort, with what stands beside it in the list it is from.
func (b *Book) thing(sort, id string, beside []*almanac.Thing, more func(*almanac.Thing, *compendium.Page)) (leaves.Leaf, bool) {
	t := b.one(sort, id)
	if t == nil {
		return leaves.Leaf{}, false
	}
	p := compendium.Page{Ref: told.Ref(sort + "/" + id), Thing: t, Beside: compendium.Refs(sort, beside)}
	if more != nil {
		more(t, &p)
	}
	out := arranged(b.pages.Leaf(p))
	for _, s := range b.all(study) { // the title of a study stands on its own page
		out.Credit = strings.ReplaceAll(out.Credit, s.Facts[0].From.Name, b.byWhom(s.ID))
	}
	return out, true
}

// cardWords is how many letters a card without a photograph has room for.
const cardWords = 112

// shortly are the sentences of a thing that a card may show alone: the short ones, the first and those that name the thing before the others.
func shortly(t *almanac.Thing) (out []string) {
	name, _, _ := strings.Cut(t.Name, " ")
	var others []string
	for i, s := range t.Says() {
		switch {
		case len(s) > cardWords:
		case i == 0 || strings.HasPrefix(s, name):
			out = append(out, s)
		default:
			others = append(others, s)
		}
	}
	return append(out, others...)
}

// card is a thing as a card, with its photograph where there is one and else with some of its words (FR-020).
func (b *Book) card(sort string, t *almanac.Thing, under ...string) leaves.Card {
	c := leaves.Card{Name: t.Name, Under: under, Picture: b.pages.Face(t), Act: b.pages.Act(told.Ref(sort + "/" + t.ID))}
	if !c.Picture.Has() {
		c.Says = shortly(t)
		if len(c.Says) == 0 { // no sentence is short enough: what stands under its name does
			c.Says, c.Under = c.Under, nil
		}
	}
	return c
}

// cards are some things as cards with what under says of each.
func (b *Book) cards(sort string, of []*almanac.Thing, under func(*almanac.Thing) string) (out []leaves.Card) {
	for _, t := range of {
		out = append(out, b.card(sort, t, under(t)))
	}
	return out
}

// carded is a page of cards that may take more than one, so many of them on a page of each layout.
type carded struct {
	leaves.Leaf
	cards                 []leaves.Card
	wide, tall            int // on a page
	across, down          int // how many stand beside one another in each layout
	lowWide, lowTall      int
	over, under, tallOnly []leaves.Block
}

func (c carded) from(from int) leaves.Leaf {
	page := func(each, across, low int, under []leaves.Block) []leaves.Block {
		of := leaves.PartOf(len(c.cards), each, from)
		return flat(c.over, []leaves.Block{leaves.Grid{Cards: c.cards[of.From:of.To], Across: across, Low: low}}, under)
	}
	out := c.Leaf
	out.Listing = leaves.Listing{Rows: len(c.cards), Wide: c.wide, Tall: c.tall}
	out.Wide = []leaves.Column{{Share: 1, Blocks: page(c.wide, c.across, c.lowWide, c.under)}}
	out.Tall = page(c.tall, c.down, c.lowTall, slices.Concat(c.under, c.tallOnly))
	return out
}
