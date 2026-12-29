package application

import (
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/application/compendium"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/harvests"

	"inkbread/internal/domain/measured"
)

// weighed is what FAO's harvests are and what it has no row for (FR-042).
const weighed = "Harvests are weighed as grain, for bread and for all else. FAO keeps no line of its own for teff, spelt, emmer or einkorn."

// units are what a chart of a harvest counts in, the greatest first.
var units = []struct {
	name string
	of   float64
}{{"million t", 1e6}, {"thousand t", 1e3}, {"t", 1}}

// yearly is the world's harvest of a crop as a bar for each year, in the greatest unit that suits it.
func yearly(s harvests.Series) (string, leaves.Drawing) {
	unit := units[len(units)-1]
	for _, u := range units {
		if slices.Max(s.Values) >= u.of {
			unit = u
			break
		}
	}
	years := make([]leaves.Year, len(s.Years))
	for i, y := range s.Years {
		years[i] = leaves.Year{Year: y, Value: s.Values[i] / unit.of, Estimate: strings.IndexByte("AI", s.Flags[i]) < 0}
	}
	return unit.name, leaves.Years(years, leaves.Yellow, s.Years[0], s.Years[len(s.Years)-1], 1980, 2000)
}

// bestCrops are the cereals set beside one another, the largest harvest first.
func (b *Book) bestCrops(most int, d leaves.Reckoner) (out []across) {
	of := slices.SortedStableFunc(slices.Values(b.Crops), func(x, y *measured.Crop) int {
		_, v := x.Last()
		_, w := y.Last()
		return int(min(max(w-v, -1), 1))
	})
	for _, c := range of[:most] {
		_, v := c.Last()
		one := across{name: c.Name, said: millions(v), value: v}
		if to := slices.Index(b.Crops, c); to != d.At(cropDial) {
			one.act = leaves.Put(leaves.Preset{Dial: cropDial, To: to})
		}
		out = append(out, one)
	}
	return out
}

// harvest is the world's harvest of a crop by year beside the greatest harvests of the last (FR-042).
func (b *Book) harvest(d leaves.Reckoner) leaves.Leaf {
	const compared = 9
	c := b.Crops[d.At(cropDial)]
	year, _ := c.Last()
	unit, drawing := yearly(c.World)
	said := says(weighed)
	bars := func(low, most int) leaves.Draw {
		return barred{left: 190, right: 130, fill: flourFill, low: low, most: most, weight: 1}.of(b.bestCrops(compared, d))
	}
	left := []leaves.Block{bar(c.Name+" of the world, "+unit+" a year", ""), leaves.Draw{What: drawing, Low: 580, Weight: 1.4}, leaves.Note{Words: "The world's figure is FAO's own sum. A hatched bar is one it calls an estimate."}}
	right := bar(fmt.Sprintf("Largest %d of %d, million t, %d", compared, len(b.Crops), year), "tap for its years")
	return leaves.Leaf{
		Title: "The harvest", Kind: compendium.Measured, Credit: fmt.Sprintf("%s, %d to %d.", fao, c.World.Years[0], year), Middle: back(Grain),
		Wide: []leaves.Column{{Share: 1.3, Blocks: append(left[:3:3], said)}, {Share: 1, Blocks: []leaves.Block{right, bars(58, 96)}}},
		Tall: append(left[:3:3], right, bars(50, 80), said),
		Foot: []leaves.Button{way("Another crop", Grain, cropsView, ""), way("By country", Grain, harvestedView, "")},
	}
}

// crops is a page to choose the crop from.
func (b *Book) crops(d leaves.Reckoner) leaves.Leaf {
	of := leaves.Choices{Across: 3, Low: 96, Most: 130}
	for i, c := range b.Crops {
		x := leaves.Button{Label: c.Name, Act: leaves.To(leaves.At(Grain, harvestView, ""), leaves.Preset{Dial: cropDial, To: i}), On: i == d.At(cropDial)}
		of.Of = append(of.Of, x)
	}
	return both(leaves.Leaf{Title: "Choose a crop", Kind: compendium.Measured, Credit: fao + ".", Middle: way("The harvest", Grain, harvestView, "")}, bar("Crops that FAO counts", count(len(b.Crops), "crop")), of, says(weighed))
}

// harvested is what each country harvested of a crop in the last year FAO gives.
func (b *Book) harvested(from int, d leaves.Reckoner) leaves.Leaf {
	const wide, tall = 13, 20
	c := b.Crops[d.At(cropDial)]
	year, _ := c.Last()
	official := 0
	for _, l := range c.Lands {
		if l.Official() {
			official++
		}
	}
	page := func(each int) []leaves.Block {
		of := leaves.PartOf(len(c.Lands), each, from)
		table := leaves.Table{Heads: []string{"Country", "Tonnes", "Where it comes from"}, Shares: []float64{1.3, 1, 1}, Low: 58, Most: 84}
		for _, l := range c.Lands[of.From:of.To] {
			act := leaves.Act{}
			if b.one(land, l.Code) != nil {
				act = b.landAct(l.Code)
			}
			table.Rows, table.Acts = append(table.Rows, []string{l.Name, leaves.Exact(l.Value), harvests.Flag(l.Flag[0]).Said()}), append(table.Acts, act)
		}
		return []leaves.Block{bar(fmt.Sprintf("%s of %d, the largest first", c.Name, year), fmt.Sprintf("%d countries", len(c.Lands))), table,
			says(fmt.Sprintf("%d of the %d are official figures. A row with an arrow opens the breads told of in the country.", official, len(c.Lands)))}
	}
	return leaves.Leaf{
		Title: c.Name + " by country", Kind: compendium.Measured, Credit: fao + ".", Middle: way("The harvest", Grain, harvestView, ""), Listing: leaves.Listing{Rows: len(c.Lands), Wide: wide, Tall: tall},
		Wide: []leaves.Column{{Share: 1, Blocks: page(wide)}}, Tall: page(tall), Foot: []leaves.Button{way("Another crop", Grain, cropsView, "")},
	}
}
