// Package packed holds the data built into the app. The files in data are lists written once from the research;
// cmd/packinkbread holds each to the published sources and makes the photographs (REQUIREMENTS.md 6).
package packed

import (
	"embed"
	"errors"
	"fmt"
	"image"
	"io/fs"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/told"
	"remarkablepro-common/infrastructure/compendium"
	"remarkablepro-common/infrastructure/countries"

	"inkbread/internal/application"
	"inkbread/internal/domain/measured"
)

// The lists that are this app's own.
const (
	BreadsFile     = "breads.json"
	CustomsFile    = "customs.json"
	SpotsFile      = "spots.json"
	RegisteredFile = "registered.json"
	MixesFile      = "mixes.json"
	FaultsFile     = "faults.json"
	CropsFile      = "crops.json"
	MeasuredFile   = "measured.json"
	MoleculesFile  = "molecules.json"
)

//go:embed data
var built embed.FS

// Folder is the data's folder within this one.
const Folder = "data"

func files() fs.FS {
	in, err := fs.Sub(built, Folder)
	if err != nil {
		panic(err) // the folder's name is written here and is a valid one
	}
	return in
}

// Load is everything built in, with the outlines of the countries.
func Load() (application.Held, error) { return Read(files()) }

// Read is everything in some files, held to itself: whatever a page leads to is there.
func Read(in fs.FS) (application.Held, error) {
	h := application.Held{Sets: &measured.Sets{}}
	for name, into := range map[string]any{
		BreadsFile: &h.Breads, CustomsFile: &h.Customs, SpotsFile: &h.Spots, RegisteredFile: &h.Names, MixesFile: &h.Mixes, FaultsFile: &h.Faults, CropsFile: &h.Crops, MeasuredFile: h.Sets, MoleculesFile: &h.Molecules,
	} {
		if err := compendium.File(in, name, into); err != nil {
			return h, err
		}
	}
	var err error
	if h.Almanac, err = compendium.Read(in, application.Pages()...); err != nil {
		return h, err
	}
	outlines, err := countries.Load()
	if err != nil {
		return h, err
	}
	h.Outlines = outlines.Apart()
	return h, faults(h)
}

// faults are what the app's own lists name that is nowhere.
func faults(h application.Held) error {
	var wrong []error
	unless := func(right bool, words string, args ...any) {
		if !right {
			wrong = append(wrong, fmt.Errorf("%w: %s", compendium.ErrData, fmt.Sprintf(words, args...)))
		}
	}
	has := func(sort, id, who string) { unless(h.Almanac.Of(sort).One(id) != nil, "%s: no %s %q", who, sort, id) }
	lies := func(code, who string) { unless(h.Outlines.Land(code) != nil, "%s: no outline of %q", who, code) }
	for _, b := range h.Breads {
		has("bread", b.ID, "breads")
		for _, l := range b.Lands {
			has("land", l, b.ID)
		}
		for _, g := range b.Grains {
			has("grain", g, b.ID)
		}
	}
	unless(len(h.Breads) == len(h.Almanac.Of("bread").All()), "a bread has a page and no row or a row and no page")
	for _, c := range h.Customs {
		has("custom", c.ID, "customs")
	}
	for _, s := range h.Spots {
		unless(h.Almanac.Has(told.Ref(s.Of)), "a place of %q, which there is not", s.Of)
	}
	for _, n := range h.Names {
		unless(n.Bread == "" || h.Almanac.Of("bread").One(n.Bread) != nil, "%s: no bread %q", n.Name, n.Bread)
		for _, l := range n.Lands {
			lies(l, n.Name)
		}
	}
	for _, m := range h.Mixes {
		unless(h.Almanac.Recipes.One(m.ID) != nil, "mixes: no recipe %q", m.ID)
		for _, p := range m.Parts {
			unless(p.Grams > 0 && p.Percent > 0, "%s: %s weighs nothing", m.ID, p.Name)
		}
	}
	unless(len(h.Mixes) == len(h.Almanac.Recipes.All()), "%d mixes for %d recipes", len(h.Mixes), len(h.Almanac.Recipes.All()))
	for _, f := range h.Faults {
		has("fault", f.ID, "faults")
		for _, c := range f.Causes {
			unless(len(c.Sorts) > 0, "%s: %q is of no sort", f.ID, c.Words)
			for _, s := range c.Sorts {
				unless(s >= 0 && s < application.Causes(), "%s: no sort %d", f.ID, s)
			}
		}
	}
	for _, c := range h.Crops {
		unless(c.World.Holds(), "%s: a harvest of %d years has %d figures and %d letters", c.Name, len(c.World.Years), len(c.World.Values), len(c.World.Flags))
		unless(c.Grain == "" || h.Almanac.Of("grain").One(c.Grain) != nil, "%s: no grain %q", c.Name, c.Grain)
	}
	for _, e := range h.Sets.Early {
		unless(h.Almanac.Moments.One(e.Moment) != nil, "%s: no moment %q", e.Name, e.Moment)
	}
	return errors.Join(wrong...)
}

// Picture is a photograph by its ID, whole for its page or small for a list.
func Picture(id string, small bool) (image.Image, error) {
	return compendium.Picture(files(), id, small)
}

// Figures are the sources of the drawings that stand outside the almanac.
func Figures(h application.Held) (out []cited.Source) {
	for _, m := range h.Molecules {
		out = append(out, m.From)
	}
	return out
}
