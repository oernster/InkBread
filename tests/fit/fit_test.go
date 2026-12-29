// Package fit goes everywhere in the app that a tap leads and holds what stands there to its place.
package fit

import (
	"fmt"
	"testing"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/domain/told"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/testkit/leafkit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/leaf"
	"remarkablepro-common/ui/reader"
	"remarkablepro-common/ui/screens"

	"inkbread"
	"inkbread/internal/application"
	"inkbread/internal/ui/look"
	"inkbread/testkit"
)

// leastPages is how many pages there are at the least, so that a way that was lost is seen.
const leastPages = 1000

// boxes says that a page is the one of boxes to choose breads by: every mixture of its boxes would be a page. The
// application's own tests tap them.
func boxes(at leaves.Link) bool { return at.Subject == application.Breads && at.View == "choose" }

// FR-002, FR-003, FR-019, FR-021, NFR-LEGIBLE-001, NFR-TOUCH-001: every page in both layouts holds its words, none is a
// dead end and nothing leads to nowhere.
func TestEveryPageFits(t *testing.T) {
	leafkit.Crawl{Book: testkit.Book(), Name: application.Name, Motto: application.Motto, Kinds: []string{"Sources", "Measured", "Worked out", "Schematic", diary.Yours}, Least: leastPages, Fronts: testkit.Fronts(), Leaves: boxes}.Everywhere(t)
}

// FR-004: what About says of the app and its sources ends above Back, with a blank strip between them.
func TestAboutEndsAboveBack(t *testing.T) {
	info, err := screens.NewInfo(screens.Files{
		Manifest: inkbread.Manifest, Logo: inkbread.Logo, Subtitle: application.Motto, Version: inkbread.Version,
		Licence: inkbread.Licence, Address: inkbread.LicenceAddress, Credits: look.Credits,
	})
	if err != nil {
		t.Fatal(err)
	}
	atlaskit.Over(t, 1, func(f atlaskit.Fit, l surface.Layout, _ int) {
		f.About(leaf.New(l, f.Fonts, info.About, application.Motto, leafkit.Grey).Painter, info.About)
	})
}

// chosenBy are the dials of the page of boxes.
var chosenBy = []string{"choose.raised", "choose.grain", "choose.cooked", "choose.kind"}

// FR-024, FR-025: the page of boxes with each box alone and with each two of what raises a bread and its grain.
func TestChoosingFits(t *testing.T) {
	rack := testkit.Book().Rack()
	var states []dials.Set
	for _, dial := range chosenBy {
		for to := 1; to <= rack[dial].Most; to++ {
			states = append(states, dials.Set{dial: to})
		}
	}
	for raised := 1; raised <= rack[chosenBy[0]].Most; raised++ {
		for of := 1; of <= rack[chosenBy[1]].Most; of++ {
			states = append(states, dials.Set{chosenBy[0]: raised, chosenBy[1]: of})
		}
	}
	atlaskit.Over(t, 1, func(f atlaskit.Fit, l surface.Layout, _ int) {
		p := leaf.New(l, f.Fonts, screens.About{Title: application.Name}, application.Motto, leafkit.Grey)
		for _, set := range states {
			d := leafkit.Desk(testkit.Book(), &commonkit.Kept[dials.Set]{State: set})
			d.Do(leaves.To(leaves.At(application.Breads, "choose", "")))
			drawn := leaf.Shown(d, p, "")
			f.Boxes(fmt.Sprint(set), drawn.Drawn)
			f.Fits(fmt.Sprint(set), drawn.Drawn)
		}
	})
}

// NFR-LEGIBLE-001: the title of a page lies clear of the word for its kind and of the edge, at the least size it is drawn in.
func TestTitlesLieClear(t *testing.T) {
	const air = 20 // between the title and that word
	b := testkit.Book()
	var all []leaves.Link
	for i := range b.Subjects() {
		of := leaves.Subject(i + 1)
		all = append(all, leaves.At(of, "", ""))
		for _, e := range b.Entries(of) {
			all = append(all, e.Link)
		}
	}
	for _, s := range testkit.Held().Spots {
		all = append(all, leaves.At(application.World, "where", s.Of))
	}
	for _, one := range testkit.Held().Almanac.Of("study").All() {
		all = append(all, b.Leads(told.Ref("study/"+one.ID)))
	}
	atlaskit.Over(t, 1, func(f atlaskit.Fit, l surface.Layout, _ int) {
		p := leaf.New(l, f.Fonts, screens.About{Title: application.Name}, application.Motto, leafkit.Grey)
		s := p.Blank()
		for _, at := range all {
			of, has := b.Leaf(at, nil)
			if !has {
				continue
			}
			beside, wide := atlas.KindLeft+s.WidthOf(of.Kind, atlas.KindPx, canvas.Sans), s.Img.Bounds().Dx()
			if l == surface.Portrait {
				beside = atlas.KindRight + s.WidthOf(of.Kind, atlas.SmallPx, canvas.Sans)
			}
			if s.WidthOf(of.Title, atlas.SmallPx, canvas.SerifBold) > wide-2*(beside+air) {
				t.Errorf("%v: the title %q lies over its neighbour", at, of.Title)
			}
		}
	})
}

// FR-014, FR-015: the search says each thing whole with its sort; for a name it does not find it says what may be asked.
func TestFindFits(t *testing.T) {
	b := testkit.Book()
	var typed []string
	for i := range b.Subjects() {
		for _, e := range b.Entries(leaves.Subject(i + 1)) {
			typed = append(typed, e.Name)
		}
	}
	atlaskit.Over(t, 1, func(f atlaskit.Fit, l surface.Layout, _ int) {
		p := leaf.New(l, f.Fonts, screens.About{Title: application.Name}, application.Motto, leafkit.Grey)
		d := leafkit.Desk(testkit.Book(), &commonkit.Kept[dials.Set]{})
		for _, name := range typed {
			f.Fits(name, p.Find(d.Find(name), 0))
		}
		for _, says := range []string{"", reader.SaysFetching, reader.SaysOffline, reader.SaysRefused, reader.SaysNone} {
			f.Fits(says, p.Find(d.Find("zzz").Asking(func(string) string { return says }), 0))
		}
	})
}
