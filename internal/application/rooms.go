package application

import (
	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/told"
)

func room(name string, s leaves.Subject, view string) compendium.Room {
	return compendium.Room{Name: name, Link: leaves.At(s, view, "")}
}

// rooms are the pages that are of no one thing, by the names that the data gives them.
var rooms = map[string]compendium.Room{
	"maize":      room("Maize and cassava", World, maizeView),
	"steamed":    room("Steamed breads", World, steamedView),
	"africa":     room("Breads of Africa", World, africaView),
	"protected":  room("Protected names", World, protectedView),
	"lavash":     room("Lavash and its two entries", Customs, lavashView),
	"kernel":     room("A kernel, cut open", Grain, kernelView),
	"wheats":     room("The wheats", Grain, wheatsView),
	"flours":     room("Flours", Grain, floursView),
	"harvest":    room("The harvest", Grain, harvestView),
	"grind":      room("How a mill grinds", Mill, grindView),
	"salt":       room("Salt", Dough, saltView),
	"gluten":     room("Gluten", Dough, glutenView),
	"yeast":      room("Yeast", Dough, yeastView),
	"rise":       room("The rise", Dough, riseView),
	"sourdough":  room("Sourdough", Dough, sourdoughView),
	"strength":   room("Strong and weak flour", Dough, strengthView),
	"law":        room("What the law says", Dough, lawView),
	"safety":     room("Raw flour and mould", Dough, safetyView),
	"oven":       room("In the oven", Oven, ""),
	"spring":     room("Oven spring", Oven, springView),
	"heat":       room("Heat for a loaf", Oven, heatView),
	"core":       room("The middle of a loaf", Oven, coreView),
	"crust":      room("The crust", Oven, crustView),
	"staling":    room("Going stale", Oven, stalingView),
	"early":      room("Bread before farming", History, earlyView),
	"patents":    room("Patents", History, compendium.PatentsView),
	"percent":    room("Baker's percentages", Laboratory, percentView),
	"preferment": room("Preferment", Laboratory, prefermentView),
	"starter":    room("Feed a starter", Laboratory, starterView),
	"water":      room("Water's temperature", Laboratory, waterView),
	"loss":       room("Weight and loss", Laboratory, lossView),
	"plan":       room("Plan backwards", Laboratory, planView),
}

// Pages are the names of the app's own pages, for the check of what the data leads to.
func Pages() (out []string) {
	for name := range rooms {
		out = append(out, name)
	}
	return out
}

// Leads is the way to a page by what the data calls it; the front page for what there is not.
func (b *Book) Leads(ref told.Ref) leaves.Link {
	to, _ := b.pages.Link(ref)
	return to.Link
}
