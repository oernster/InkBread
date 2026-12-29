package application

import (
	"slices"
	"strings"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/record"
	"remarkablepro-common/domain/told"
)

// The sorts of what the reader writes down.
const (
	MyBake    = "bake"
	MyFormula = "formula"
	MyStarter = "starter"
	MyFeeding = "feeding"
	MyFlour   = "flour"
)

// The views of My bread beside those that every diary has; one of an entry is named by its sort.
const (
	cameOutView  = "came out"
	hoursView    = "hours"
	phaseView    = "phase"
	thatDayView  = "that day"
	formulasView = "formulas"
	startersView = "starters"
	floursOfMine = "flours"
	countsView   = "counts as flour"
	whichView    = "which formula"
	whoseView    = "whose feeding"
	hourView     = "hour"
	markView     = "mark"
	sideView     = "side"
)

// The fields of a bake; those of its phases are named by the phases.
const (
	bakedOn    = "baked"
	formulaOf  = "formula"
	flourOf    = "flour"
	doughWarm  = "dough"
	roomWarm   = "room"
	weighedIn  = "in"
	weighedOut = "out"
	cameOut    = "came"
	nextTime   = "next"
	inWords    = " words" // after the name of a sense
)

// The fields of a starter, a feeding and a flour.
const (
	begunOn   = "begun"
	fedWith   = "fed with"
	itsWater  = "water"
	keptAt    = "kept at"
	fedOn     = "fed"
	fedAt     = "at"
	keptOf    = "kept"
	addFlour  = "flour"
	addWater  = "wet"
	heights   = "heights"
	grainOf   = "grain"
	typeOf    = "type"
	proteinOf = "protein"
	ashOf     = "ash"
	groundOf  = "ground"
	behaves   = "behaves"
)

// What an entry points to: a feeding to its starter, a bake to the formula it was made by.
const (
	itsStarter = "starter"
	itsFormula = diary.OfRecipe
)

// The limits of what is measured, in °C, grams, percent and minutes.
const (
	mostWarm    = 50
	mostWeight  = 100_000
	mostFed     = 10_000 // of anything in a jar
	mostPercent = 100
	mostWater   = 500 // of a starter: a thin one has more water than flour
	mostPhase   = 7 * day
	mostMarks   = 5 // of a sense
)

func written(id, name string, outcome bool) record.Field {
	return record.Field{ID: id, Name: name, Outcome: outcome}
}

func valued(id, name, unit string, least, most float64, outcome bool) record.Field {
	return record.Field{ID: id, Name: name, Kind: record.Figure, Unit: unit, Least: least, Most: most, Outcome: outcome}
}

func typed(id, name string) record.Field {
	return record.Field{ID: id, Name: name, Kind: record.Short}
}

var (
	itsName = written(diary.Name, "Its name", false)
	loaves  = valued(diary.Pieces, "Loaves", "", 1, mostLoaves, false)
)

// senses are what a loaf is judged by, each with a rating or words or both.
var senses = []record.Field{
	valued("crust", "Crust", "", 1, mostMarks, true), valued("crumb", "Crumb", "", 1, mostMarks, true), valued("flavour", "Flavour", "", 1, mostMarks, true),
}

func bakeFields() []record.Field {
	out := []record.Field{
		itsName, {ID: bakedOn, Name: "Made on", Kind: record.Day}, typed(formulaOf, "Formula"), {ID: flourOf, Name: "Flour", Kind: record.Choice},
		valued(doughWarm, "Dough warmth", " °C", 0, mostWarm, true), valued(roomWarm, "Room warmth", " °C", 0, mostWarm, true), loaves,
	}
	for _, p := range phases {
		out = append(out, valued(p.planned(), "Planned "+strings.ToLower(p.name), " minutes", 1, mostPhase, false), valued(p.took(), p.name, " minutes", 1, mostPhase, true))
	}
	out = append(out, valued(weighedIn, "Into the oven", " g", 1, mostWeight, true), valued(weighedOut, "Out of the oven", " g", 1, mostWeight, true))
	for _, s := range senses {
		out = append(out, s, written(s.ID+inWords, s.Name+" in words", true))
	}
	return append(out, written(cameOut, "How it came out", true), written(nextTime, "Next time", true))
}

// flourSaid is what the parts are called that the reader said to be flour or none, against what their names say.
const flourSaid = "Flour or not, as you said"

// mySorts are all of them (FR-085, FR-086). One of an entry's lists is where it goes back to.
var mySorts = []diary.Sort{
	{ID: MyBake, One: "bake", Many: "bakes", Title: "My bake", View: MyBake, Rated: true, Marks: flourSaid, File: "bakes.csv", Fields: bakeFields()},
	{ID: MyFormula, One: "formula", Many: "formulas", Title: "My formula", View: MyFormula, List: leaves.Place{View: formulasView}, Marks: flourSaid, File: "formulas.csv", Fields: []record.Field{itsName, loaves, written(diary.How, "How it is made", false)}},
	{ID: MyStarter, One: "starter", Many: "starters", Title: "My starter", View: MyStarter, List: leaves.Place{View: startersView}, File: "starters.csv", Fields: []record.Field{
		itsName, {ID: begunOn, Name: "Begun on", Kind: record.Day}, typed(fedWith, "Fed with"), valued(itsWater, "Its water", "%", 1, mostWater, false), typed(keptAt, "Where it stands"),
	}},
	{ID: MyFeeding, One: "feeding", Many: "feedings", Title: "A feeding", View: MyFeeding, List: leaves.Place{View: startersView}, File: "feedings.csv", Fields: []record.Field{
		{ID: fedOn, Name: "Fed on", Kind: record.Day}, typed(fedAt, "At"), valued(keptOf, "Starter kept", " g", 0, mostFed, false), valued(itsWater, "Its water before", "%", 1, mostWater, false),
		valued(addFlour, "Flour", " g", 0, mostFed, false), valued(addWater, "Water", " g", 0, mostFed, false), valued(roomWarm, "Room warmth", " °C", 0, mostWarm, false), typed(heights, "Its heights"),
	}},
	{ID: MyFlour, One: "flour", Many: "flours", Title: "My flour", View: MyFlour, List: leaves.Place{View: floursOfMine}, File: "flours.csv", Fields: []record.Field{
		itsName, {ID: grainOf, Name: "Grain", Kind: record.Choice, Names: []string{"wheat", "spelt", "rye", "einkorn", "emmer", "barley", "oats", "maize", "rice", "buckwheat", "a mixture", "another"}},
		typed(typeOf, "Type on the bag"), valued(proteinOf, "Protein", "%", 0, mostPercent, false), valued(ashOf, "Ash", "%", 0, mostPercent, false),
		{ID: groundOf, Name: "How it is ground", Kind: record.Choice, Names: []string{"stones", "rollers", "at home", "not said"}}, written(behaves, "How it behaves", false),
	}},
}

// opensMine is the diary over what the reader wrote before.
func (b *Book) opensMine(keeps diary.Deps) *diary.Diary {
	const low, most = 110, 170
	return diary.Open(diary.App{
		Name: Name, Called: subjects[Mine-1], Subject: Mine, Sorts: mySorts, Place: standsAt, Covers: func(record.Entry) string { return "" },
		Choosing: map[string]diary.Choosing{
			grainOf:  {Title: "Its grain", Wide: 4, Tall: 3, Low: low, Most: most},
			groundOf: {Title: "How it is ground", Wide: 2, Tall: 2, Low: low, Most: most, Under: []leaves.Block{says("As the bag says it. How stones and rollers differ is under Mill and oven.")}},
		},
		Recipes: diary.Recipes{
			Sort: MyFormula, Batch: MyBake, Held: b.toCopy(), Credit: cookbook,
			Piece: "loaf", Many: "loaves", Fixed: "Times and temperatures",
		},
	}, keeps)
}

// standsAt is the page that a slot of an entry stands on.
func standsAt(e record.Entry, slot string) leaves.Place {
	at := leaves.Place{View: e.Sort, ID: figure(e.No)}
	switch {
	case e.Sort != MyBake:
	case slot == diary.RatingSlot || slices.ContainsFunc(senses, func(s record.Field) bool { return slot == s.ID || slot == s.ID+inWords }):
		at.View = cameOutView
	case slot == diary.Pieces && len(e.Lines) > 0:
		at.View = diary.CostView
	}
	return at
}

// toCopy are the recipes held here, to begin a formula from.
func (b *Book) toCopy() (out []diary.Held) {
	for _, r := range b.Almanac.Recipes.All() {
		if len(r.Amounts) > 0 {
			out = append(out, diary.Held{ID: r.ID, Name: r.Name, Under: r.Book, Lines: r.Amounts, Link: b.Leads(told.Ref(almanac.RecipeSort + "/" + r.ID))})
		}
	}
	return out
}

// Unwrites, Penned, Put and Keep are what the desk asks of an app that is written on.
func (b *Book) Unwrites(by func(key string) error) { b.mine.Unwrites(by) }
func (b *Book) Penned(of leaves.Subject) bool      { return b.mine.Penned(of) }
func (b *Book) Put(slot string, w ink.Words)       { b.mine.Put(slot, w) }
func (b *Book) Keep() (says bool)                  { return b.mine.Keep() }

// goes is a button to a page of My bread; with is of what is chosen there.
func (b *Book) goes(label, view string, no int, with string) leaves.Button {
	return leaves.Button{Label: label, Act: leaves.To(b.mine.Link(view, no, with))}
}

// begins is a button that begins an entry of a sort.
func (b *Book) begins(label, sort string) leaves.Button {
	return leaves.Button{Label: label, Act: b.mine.Beginning(sort)}
}

// ours is a page of the reader's own (FR-085 to FR-088).
func (b *Book) ours(at leaves.Link, d leaves.Reckoner) (leaves.Leaf, bool) {
	b.offersFlours()
	if of, shared := b.mine.Shared(at); shared {
		return of, true
	}
	switch at.View {
	case "":
		return b.bakes(at), true
	case formulasView:
		return b.formulas(at.From), true
	case startersView:
		return b.starters(at.From), true
	case floursOfMine:
		return b.myFlours(at.From), true
	case diary.PickView:
		return b.mine.Pick(b.mine.All(MyBake), MyBake, at, cameOut, func(with string) leaves.Link { return b.mine.Link(sideView, 0, with) }), true
	case sideView:
		return b.sideBySide(b.mine.Chosen(MyBake, at.With))
	}
	e, has := b.mine.One(at.ID)
	if !has {
		return leaves.Leaf{}, false
	}
	return b.ofEntry(e, at, d)
}

// ofEntry is a page of one of them.
func (b *Book) ofEntry(e record.Entry, at leaves.Link, d leaves.Reckoner) (leaves.Leaf, bool) {
	pages := map[string]map[string]func() leaves.Leaf{
		MyBake: {
			MyBake: func() leaves.Leaf { return b.bake(e) }, cameOutView: func() leaves.Leaf { return b.outcome(e) }, hoursView: func() leaves.Leaf { return b.hours(e, d) },
			thatDayView: func() leaves.Leaf { return b.thatDay(e, at.From) }, whichView: func() leaves.Leaf { return b.whichFormula(e, at.From) },
		},
		MyFormula: {MyFormula: func() leaves.Leaf { return b.formula(e) }, countsView: func() leaves.Leaf { return b.countsAs(e, at.From) }},
		MyStarter: {MyStarter: func() leaves.Leaf { return b.starterOf(e, at.From) }},
		MyFeeding: {
			MyFeeding: func() leaves.Leaf { return b.feeding(e) }, hourView: func() leaves.Leaf { return b.hourOf(e, at) },
			markView: func() leaves.Leaf { return b.marking(e, at) }, whoseView: func() leaves.Leaf { return b.whose(e, at.From) },
		},
		MyFlour: {MyFlour: func() leaves.Leaf { return b.flourOfMine(e) }},
	}
	if at.View == phaseView && e.Sort == MyBake {
		return b.phaseOf(e, at)
	}
	page, has := pages[e.Sort][at.View]
	if !has {
		return leaves.Leaf{}, false
	}
	return page(), true
}
