package packed

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"

	"remarkablepro-common/infrastructure/compendium"
)

// What is built in reads and holds together, as many of each as the research has; every photograph is there in
// both sizes and every source of a figure has its terms.
func TestWhatIsBuiltIn(t *testing.T) {
	t.Parallel()
	h, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	a := h.Almanac
	sorts := map[string]int{}
	for _, one := range a.Things {
		sorts[one.Sort]++
	}
	for what, want := range map[string]int{
		"bread": 262, "land": 93, "custom": 45, "grain": 38, "mill": 33, "flour": 29, "words": 26, "topic": 18, "oven": 17, "step": 17, "fault": 13, "tool": 11, "study": 8,
	} {
		if sorts[what] != want {
			t.Errorf("%d of the sort %s, not %d", sorts[what], what, want)
		}
	}
	for what, c := range map[string]struct{ got, want int }{
		"moments": {len(a.Moments.All()), 90}, "people": {len(a.People.All()), 25}, "recipes": {len(a.Recipes.All()), 211}, "patents": {len(a.Patents.All()), 10}, "photographs": {len(a.Gallery.All()), 378},
		"breads": {len(h.Breads), 262}, "customs": {len(h.Customs), 45}, "places on the map": {len(h.Spots), 135}, "protected names": {len(h.Names), 61}, "faults": {len(h.Faults), 13}, "crops": {len(h.Crops), 12}, "molecules": {len(h.Molecules), 1},
	} {
		if c.got != c.want {
			t.Errorf("%d %s, not %d", c.got, what, c.want)
		}
	}
	label := regexp.MustCompile(`(?i)creator|user:|user_talk|benutzer|file:|https?:|\.(jpe?g|png|svg)\b|\(talk\)|author provided|uploader|photographed by|flickr user|wat aten zij|at \w+\.wikipedia|^(myself|own work|me)$`)
	for _, p := range a.Gallery.All() {
		if m := p.Picture.Maker; m == "" || label.MatchString(m) {
			t.Errorf("%s is credited to %q", p.ID, m)
		}
		for _, small := range []bool{true, false} {
			if _, err := Picture(p.ID, small); err != nil {
				t.Errorf("%s: %v", p.ID, err)
			}
		}
	}
	if _, err := Picture("none", true); err == nil {
		t.Error("a photograph of nothing")
	}
	for _, s := range Figures(h) {
		if s.Name == "" || s.Address == "" || s.Licence == "" {
			t.Errorf("a source of a figure is %+v", s)
		}
	}
}

// folder is a whole set of lists with nothing in them and some files in the place of their own.
func folder(files map[string]string) fstest.MapFS {
	in := fstest.MapFS{}
	put := func(name, body string) { in[name] = &fstest.MapFile{Data: []byte(body)} }
	for _, f := range append([]string{BreadsFile, CustomsFile, SpotsFile, RegisteredFile, MixesFile, FaultsFile, CropsFile, MoleculesFile}, compendium.Lists...) {
		put(f, "[]")
	}
	put(MeasuredFile, "{}")
	for name, body := range files {
		put(name, body)
	}
	return in
}

// of is the pages of some things, each by its sort and its ID.
func of(refs ...string) string {
	var rows []string
	for _, ref := range refs {
		sort, id, _ := strings.Cut(ref, "/")
		rows = append(rows, fmt.Sprintf(`{"ID": %q, "Name": %q, "Sort": %q}`, id, id, sort))
	}
	return "[" + strings.Join(rows, ", ") + "]"
}

// Files that are missing, are no data or name what is not there are refused.
func TestBadDataIsRefused(t *testing.T) {
	t.Parallel()
	if _, err := Read(folder(nil)); err != nil {
		t.Errorf("good data: %v", err)
	}
	for what, files := range map[string]map[string]string{
		"no data":                       {BreadsFile: "{"},
		"a misspelt field":              {CustomsFile: `[{"Nmae": "a"}]`},
		"a thing with no name":          {compendium.ThingsFile: `[{"ID": "a", "Sort": "tool"}]`},
		"a bread with no page":          {BreadsFile: `[{"ID": "a"}]`},
		"a page with no bread":          {compendium.ThingsFile: of("bread/a")},
		"a bread of no country":         {compendium.ThingsFile: of("bread/a"), BreadsFile: `[{"ID": "a", "Lands": ["QQ"]}]`},
		"a bread of no grain":           {compendium.ThingsFile: of("bread/a"), BreadsFile: `[{"ID": "a", "Grains": ["b"]}]`},
		"a custom there is not":         {CustomsFile: `[{"ID": "a"}]`},
		"a place of nothing":            {SpotsFile: `[{"Of": "mill/none"}]`},
		"a protected name of no bread":  {RegisteredFile: `[{"Name": "a", "Bread": "b"}]`},
		"a protected name of no land":   {RegisteredFile: `[{"Name": "a", "Lands": ["QQ"]}]`},
		"a mix of no recipe":            {MixesFile: `[{"ID": "a"}]`},
		"a part that weighs nothing":    {MixesFile: `[{"ID": "a", "Parts": [{"Name": "b"}]}]`},
		"a fault there is not":          {FaultsFile: `[{"ID": "a"}]`},
		"a cause of no sort":            {compendium.ThingsFile: of("fault/a"), FaultsFile: `[{"ID": "a", "Causes": [{"Words": "b"}]}]`},
		"a cause of a sort beyond them": {compendium.ThingsFile: of("fault/a"), FaultsFile: `[{"ID": "a", "Causes": [{"Words": "b", "Sorts": [99]}]}]`},
		"a year without its flag":       {CropsFile: `[{"ID": "a", "World": {"Years": [2000], "Values": [1]}}]`},
		"a crop of no grain":            {CropsFile: `[{"ID": "a", "Grain": "b", "World": {"Years": [2000], "Values": [1], "Flags": "A"}}]`},
		"a find of no moment":           {MeasuredFile: `{"Early": [{"Name": "a", "Moment": "b"}]}`},
	} {
		_, err := Read(folder(files))
		if !errors.Is(err, compendium.ErrData) {
			t.Errorf("%s: answered %v", what, err)
		}
		t.Logf("%s: %v", what, err)
	}
	if _, err := Read(fstest.MapFS{}); err == nil {
		t.Error("nothing at all is read")
	}
}
