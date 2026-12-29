package shot

import (
	"fmt"
	"slices"
	"strconv"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/application/logging"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/record"
	"remarkablepro-common/ui/atlas/shots"

	"inkbread/internal/application"
)

// ownNames is what the names of the pictures of My bread begin with.
const ownNames = "mine-"

// Own is a page of My bread with the app as it stands then.
type Own struct {
	Name string
	Book *application.Book
	At   leaves.Link
}

// taps does what stands under a label at the foot of a page; a picture of a label that is not there would be of
// another page, so that it panics.
func (o Own) taps(label string) Own {
	of, _ := o.Book.Leaf(o.At, nil)
	i := slices.IndexFunc(of.Foot, func(b leaves.Button) bool { return b.Label == label })
	if i < 0 {
		panic("no " + label + " on " + of.Title)
	}
	if act := of.Foot[i].Act; act.Do != nil {
		o.At = act.Do()
	} else {
		o.At = act.Link
	}
	return o
}

// Mine are the pages of My bread as they were drawn before they were built.
func Mine(held application.Held, log logging.Logger) []Own {
	with := func(all ...record.Entry) *application.Book {
		keeps := Unwritten(log)
		keeps.Store = &shots.Entries{All: all}
		return application.New(held, application.Clock{Today: func() dates.Date { return Today }, Minute: Noon}, keeps)
	}
	at := func(view string, no int, id string) leaves.Link {
		if no > 0 {
			id = strconv.Itoa(no)
		}
		return leaves.At(application.Mine, view, id)
	}
	page := func(name string, to leaves.Link) Own { return Own{ownNames + name, with(Entries()...), to} }
	chosen := func(to leaves.Link, with string) leaves.Link { to.With = with; return to }
	three := fmt.Sprintf("%d,%d,%d", firstPlain, secondPlain, thirdPlain)
	return []Own{
		page("contents", leaves.Link{}), {ownNames + "empty", with(), at("", 0, "")}, page("all", at("", 0, "")), page("bake", at(application.MyBake, thirdPlain, "")),
		page("outcome", at("came out", thirdPlain, "")), page("day", at("that day", thirdPlain, "")), page("hours", at("hours", thirdPlain, "")), page("phase", chosen(at("phase", thirdPlain, ""), "bulk")),
		page("formulas", at("formulas", 0, "")), page("formula", at(application.MyFormula, plainFormula, "")), page("counts", at("counts as flour", plainFormula, "")),
		page("starters", at("starters", 0, "")), page("starter", at(application.MyStarter, wheatStarter, "")), page("feed", leaves.At(application.Laboratory, "starter", "")),
		page("feeding", at(application.MyFeeding, saturday, "")), page("hour", at("hour", saturday, "")), page("whose", at("whose feeding", sundayRye, "")), page("which", at("which formula", rye, "")), page("mark", chosen(at("mark", saturday, ""), "360")), page("flours", at("flours", 0, "")), page("flour", at(application.MyFlour, strongFlour, "")),
		page("pick", leaves.At(application.Mine, diary.PickView, application.MyBake)), page("side", chosen(at("side", 0, ""), three)), page("cost", at(diary.CostView, thirdPlain, "")), page("copy", at(diary.CopyView, 0, "")).taps("Write a copy"), page("remove", at(diary.RemoveView, thirdPlain, "")),
	}
}
