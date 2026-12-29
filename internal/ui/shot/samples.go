package shot

import (
	"time"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/logging"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/record"
	"remarkablepro-common/ui/atlas/shots"
	"remarkablepro-common/ui/scrawl"

	"inkbread/internal/application"
)

// Today is the day of the pictures of My bread.
var Today = dates.Date{Year: 2026, Month: time.December, Day: 28}

const journal = "/home/root/inkbread-journal"

// The numbers of what the pictures show, the earliest first.
const (
	country = iota + 1
	rye
	firstPlain
	secondPlain
	thirdPlain
	plainFormula
	ryeFormula
	focaccia
	wheatStarter
	ryeStarter
	strongFlour
	wholeRye
	plainFlour
	speltFlour
	wednesday
	friday
	saturday
	sunday
	sundayRye
)

// Unwritten is a diary with nothing in it yet.
func Unwritten(log logging.Logger) diary.Deps {
	return diary.Deps{Store: &shots.Entries{}, Books: &shots.Notebooks{}, Copies: &shots.Copies{In: journal}, Log: log}
}

func typed(s string) ink.Words { return ink.Words{Typed: s} }

// byHand is a line or two of a pen on the lines of a box: one for a name, two for more.
func byHand(lines ...string) ink.Words {
	const left, width = 34, 5
	size, first, step := 3.6, 114., 120.
	if len(lines) > 1 {
		size, first = 3.4, 97
	}
	var out []ink.Stroke
	for i, words := range lines {
		of, _ := scrawl.Lines(words)
		for _, line := range of {
			at := make([]ink.Point, len(line))
			for k, p := range line {
				at[k] = ink.Point{X: left + p[0]*size, Y: first + float64(i)*step + p[1]*size, W: width}
			}
			out = append(out, ink.Drawn(ink.Ballpoint, ink.Black, at))
		}
	}
	return ink.Words{Strokes: ink.Settled(out)}
}

// facts are pairs of a field and what it says.
func facts(e record.Entry, of ...string) record.Entry {
	for i := 0; i < len(of); i += 2 {
		e = e.With(of[i], of[i+1])
	}
	return e
}

func on(no int, sort string, day int, name ink.Words) record.Entry {
	return record.Entry{No: no, Sort: sort, Day: dates.Date{Year: 2026, Month: time.December, Day: day}}.Writing(diary.Name, name)
}

// bakes are those of the pictures.
func bakes() []record.Entry {
	was := []record.Ingredient{{Name: "Strong white flour", Grams: "450", Price: "1.6"}, {Name: "Whole rye flour", Grams: "50", Price: "2.4"}, {Name: "Water", Grams: "350"}, {Name: "Starter", Grams: "100"}, {Name: "Salt", Grams: "10", Price: "1.2"}}
	loaf := func(no, day, rating int, name string) record.Entry {
		e := facts(on(no, application.MyBake, day, typed(name)).Rated(rating).Linked("recipe", plainFormula), "formula", "Plain sourdough", "flour", "Strong white", diary.Pieces, "1")
		e.Lines = was
		return e
	}
	third := loaf(thirdPlain, 27, 4, "").Writing(diary.Name, byHand("third Sunday"))
	third.Lines = append([]record.Ingredient{}, was...)
	third.Lines[2] = record.Ingredient{Name: "Water", Grams: "360"}
	third.Lines[3].Price = ".8"
	second := append([]record.Ingredient{}, was...)
	second[2].Price, second[3].Price = ".01", ".8"
	priced := loaf(secondPlain, 20, 3, "Second Sunday")
	priced.Lines = second
	return []record.Entry{
		facts(on(country, application.MyBake, 5, byHand("flat one for nine")).Rated(4), "plan bake", "25", "bake", "25").Writing("came", byHand("crisp at the edge")),
		facts(on(rye, application.MyBake, 12, typed("Dark rye tin loaf")).Rated(3), "flour", "Whole rye").Writing("came", byHand("dense but good")),
		facts(loaf(firstPlain, 13, 2, "First Sunday"), "dough", "22", "room", "19", "mix", "20", "bulk", "240", "shape", "15", "proof", "60", "bake", "40", "in", "950", "out", "830", "crust", "3", "crumb", "2").Writing("came", byHand("flat and pale")),
		facts(priced, "dough", "24", "room", "20", "mix", "20", "bulk", "300", "shape", "15", "proof", "90", "bake", "45", "in", "955", "out", "825", "crust", "4", "crumb", "3", "flavour", "4").Writing("came", byHand("closer at the foot")),
		facts(third, "dough", "25", "room", "21", "plan mix", "20", "plan bulk", "300", "plan shape", "15", "plan proof", "90", "plan bake", "45", "plan cool", "120",
			"mix", "25", "bulk", "345", "shape", "15", "proof", "105", "bake", "45", "in", "965", "out", "825", "crust", "5", "crumb", "4", "flavour", "4").
			Writing("came", byHand("open, with ears", "")).Writing("next", byHand("a touch less proof", "and note the cooling")).
			Writing("crust words", byHand("thin and crisp", "dark at the ears")).Writing("crumb words", byHand("open at the top", "tighter below")).Writing("flavour words", byHand("mild, then sour", "better a day later")),
	}
}

// kept are the formulas, the starters and the flours of the pictures.
func kept() []record.Entry {
	plain := on(plainFormula, application.MyFormula, 13, typed("Plain sourdough")).With(diary.Pieces, "1").Writing(diary.How, byHand("rest it, fold it twice", "shape, proof, bake"))
	plain.Lines = []record.Ingredient{{Name: "Strong white flour", Grams: "450", Price: "1.6"}, {Name: "Whole rye flour", Grams: "50", Price: "2.4"}, {Name: "Water", Grams: "365"}, {Name: "Starter", Grams: "100"}, {Name: "Salt", Grams: "10", Price: "1.2"}}
	dark := on(ryeFormula, application.MyFormula, 12, typed("Dark rye tin loaf")).With(diary.Pieces, "2")
	dark.Lines = []record.Ingredient{{Name: "Whole rye flour", Grams: "800"}, {Name: "Water", Grams: "640"}, {Name: "Starter", Grams: "300"}, {Name: "Salt"}}
	flat := on(focaccia, application.MyFormula, 5, typed("Focaccia")).With(diary.FromHeld, "wb-4658422")
	flat.Lines = []record.Ingredient{{Name: "Flour", Grams: "500"}, {Name: "Water", Grams: "375"}, {Name: "Olive oil", Grams: "40"}, {Name: "Salt", Grams: "10"}, {Name: "Dried yeast", Grams: "5"}}
	flour := func(no int, name, grain, kind, protein, ash, ground string) record.Entry {
		return facts(on(no, application.MyFlour, 1, typed(name)), "grain", grain, "type", kind, "protein", protein, "ash", ash, "ground", ground)
	}
	return []record.Entry{
		plain, dark, flat,
		facts(on(wheatStarter, application.MyStarter, 1, byHand("bubbles")), "fed with", "strong white flour", "water", "100", "kept at", "a shelf by the oven"),
		facts(on(ryeStarter, application.MyStarter, 6, typed("The rye one")), "fed with", "whole rye flour", "water", "80"),
		flour(strongFlour, "Strong white", "wheat", "strong bread flour", "12.6", "", "rollers").Writing("behaves", byHand("takes more water", "slow to come together")),
		flour(wholeRye, "Whole rye", "rye", "wholemeal", "8.4", "1.6", "stones"), flour(plainFlour, "Plain white", "wheat", "plain", "10.1", "", ""), flour(speltFlour, "White spelt", "spelt", "630", "12.2", "0.63", ""),
	}
}

// rose are the heights of the feeding that the pictures show, with nothing written down through a night.
const rose = "0 min 4 cm, 60 min 4.2 cm, 120 min 5.1 cm, 180 min 6.4 cm, 240 min 7.9 cm, 300 min 9 cm, 360 min 9.6 cm, 420 min 9.4 cm, 720 min 6.2 cm"

func feedings() []record.Entry {
	fed := func(no, starter, day int, at, kept, flour, water, room, heights string) record.Entry {
		return facts(record.Entry{No: no, Sort: application.MyFeeding, Day: dates.Date{Year: 2026, Month: time.December, Day: day}}.Linked("starter", starter), "at", at, "kept", kept, "water", "100", "flour", flour, "wet", water, "room", room, "heights", heights)
	}
	return []record.Entry{
		fed(wednesday, wheatStarter, 23, "20:30", "20", "40", "40", "19", ""),
		fed(friday, wheatStarter, 25, "09:00", "25", "50", "50", "", "0 min 4.5 cm, 240 min 7 cm, 390 min 8.8 cm"),
		fed(saturday, wheatStarter, 26, "08:10", "20", "80", "80", "21", rose),
		fed(sunday, wheatStarter, 27, "21:15", "20", "40", "40", "20", "0 min 3.6 cm"),
		fed(sundayRye, ryeStarter, 20, "10:00", "30", "60", "48", "20", "0 min 4 cm, 300 min 6.1 cm"),
	}
}

// Entries are all of them.
func Entries() []record.Entry { return append(append(bakes(), kept()...), feedings()...) }
