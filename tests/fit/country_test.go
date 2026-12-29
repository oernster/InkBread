package fit

import (
	"fmt"
	"math"
	"testing"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dials"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/testkit/leafkit"
	"remarkablepro-common/ui/leaf"
	"remarkablepro-common/ui/screens"

	"inkbread/internal/application"
	"inkbread/testkit"
)

// watched is some blocks whose drawings hand on their marks as they are drawn.
func watched(of []leaves.Block, seen func([]leaves.Mark)) []leaves.Block {
	out := make([]leaves.Block, len(of))
	for i, b := range of {
		switch b := b.(type) {
		case leaves.Draw:
			what := b.What
			b.What = func(r leaves.Room) []leaves.Mark {
				marks := what(r)
				seen(marks)
				return marks
			}
			out[i] = b
		case leaves.Split:
			b.Parts = parts(b.Parts, seen)
			out[i] = b
		default:
			out[i] = b
		}
	}
	return out
}

func parts(of []leaves.Column, seen func([]leaves.Mark)) []leaves.Column {
	out := make([]leaves.Column, len(of))
	for i, c := range of {
		c.Blocks = watched(c.Blocks, seen)
		out[i] = c
	}
	return out
}

// numbers are the discs of a map that hold a number.
func numbers(marks []leaves.Mark) (out []leaves.Disc) {
	for _, m := range marks {
		if d, is := m.(leaves.Disc); is && d.Fill.Hue == leaves.Red {
			out = append(out, d)
		}
	}
	return out
}

// FR-032, NFR-LEGIBLE-001: on every page of every country, in either order and in both layouts, no two numbers on the map
// touch, at the size the map is really drawn in.
func TestNumbersLieApart(t *testing.T) {
	const air = 6 // pixels between the edges of two of them
	b := testkit.Book()
	atlaskit.Over(t, 1, func(f atlaskit.Fit, l surface.Layout, _ int) {
		p := leaf.New(l, f.Fonts, screens.About{Title: application.Name}, application.Motto, leafkit.Grey)
		drawn := 0
		for _, one := range testkit.Held().Almanac.Of("land").All() {
			for order := range 2 {
				at := leaves.At(application.World, "country", one.ID)
				for {
					of, has := b.Leaf(at, dials.Set{"world.sort": order})
					if !has {
						t.Fatalf("%s has no page", one.Name)
					}
					who := fmt.Sprintf("%s from %d in the order %d", one.Name, at.From, order)
					seen := func(marks []leaves.Mark) {
						all := numbers(marks)
						drawn += len(all)
						for i, d := range all {
							for j, o := range all[:i] {
								if gap := math.Hypot(d.X-o.X, d.Y-o.Y) - d.R - o.R - float64(d.Edge); gap < air {
									t.Errorf("%s: %d and %d lie %.0f apart", who, j+1, i+1, gap)
								}
							}
						}
					}
					of.Wide, of.Tall = parts(of.Wide, seen), watched(of.Tall, seen)
					p.Leaf(of, atlas.Head{Title: of.Title}, 0, "")
					if at.From += of.Listing.Tall; at.From >= of.Listing.Rows {
						break
					}
				}
			}
		}
		if drawn == 0 {
			t.Error("no map has a number")
		}
	})
}
