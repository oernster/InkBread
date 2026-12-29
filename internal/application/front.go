package application

import (
	"fmt"

	"remarkablepro-common/application/leaves"
)

// Front is the bread of the day over the twelve subjects (FR-001, FR-019).
func (b *Book) Front() leaves.Front {
	ref, of := b.pages.Daily(b.clock.Today(), bread)
	face := func(sort, id string) leaves.Drawing { return b.pages.Beside(b.one(sort, id).Photographs[0]) }
	moment := b.Almanac.Moments.One("bakeries-under-the-ash")
	f := leaves.Front{Heading: "Bread of the day", Note: "What is built in needs no network. " + eachOwn}
	if of != nil {
		to, _ := b.pages.Link(ref)
		f.Name, f.Under, f.Words, f.Picture, f.Link = of.Name, of.Under, of.Says(), b.pages.Face(of), to.Link
	}
	for i, t := range []struct {
		count string
		draw  leaves.Drawing
	}{
		{b.many(bread, "bread"), face(bread, "challah")}, {figure(len(b.all(land))) + " lands or peoples", face(bread, "lavash")}, {b.many(custom, "custom"), face(bread, "kolach-bread")},
		{fmt.Sprintf("%s, %s", b.many(grain, "grain"), b.many(flour, "flour")), face(grain, "rye")}, {fmt.Sprintf("%s, %s", b.many(mill, "mill"), b.many(oven, "oven")), face(mill, "post-mill")},
		{"salt, yeast, gluten", b.pages.Beside(b.shot("dough", 1))}, {"degree by degree", face(oven, "masonry-oven")}, {count(len(b.Almanac.Recipes.All()), "recipe"), face(step, "mix")},
		{fmt.Sprintf("%d and their causes", len(b.Faults)), b.faultMark}, {count(len(b.Almanac.Moments.All()), "moment"), b.pages.Beside(moment.Photographs[0])}, {count(len(benches), "tool"), toolsMark},
		{"yours to write", leaves.Slip("Sunday loaf", "open crumb", "more salt")},
	} {
		f.Tiles = append(f.Tiles, leaves.Tile{Name: subjects[i], Count: t.count, Draw: t.draw})
	}
	return f
}
