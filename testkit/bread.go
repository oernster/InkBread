// Package testkit holds what the app's tests share: what is built in, read once, with the day of every test.
// Only test files may import it; the structural guard refuses it anywhere else.
package testkit

import (
	"sync"
	"time"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/record"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/testkit/leafkit/ledger"

	"inkbread/internal/application"
	"inkbread/internal/infrastructure/packed"
	"inkbread/internal/ui/shot"
)

// Held is what is built in, read once.
var Held = sync.OnceValue(Fresh)

// Fresh is what is built in, read again, for a test that changes it.
func Fresh() application.Held {
	h, err := packed.Load()
	if err != nil {
		panic(err) // a build defect, which packed's own test names
	}
	return h
}

// Today is the day of every test.
var Today = dates.Date{Year: 2026, Month: time.December, Day: 26}

// Now is Today, as the pictures ask for it.
func Now() dates.Date { return Today }

// Book is the app over what is built in, at the hour the pictures are drawn at.
var Book = sync.OnceValue(func() *application.Book { return Over(Held()) })

// Over is the app over some data on that day.
func Over(held application.Held) *application.Book {
	return application.New(held, application.Clock{Today: Now, Minute: shot.Noon}, shot.Unwritten(&commonkit.Log{}))
}

// Fronts are the front pages of every day until the first of them comes again: one turn of all that has one.
func Fronts() (out []leaves.Front) {
	day := Today
	b := application.New(Held(), application.Clock{Today: func() dates.Date { return day }, Minute: shot.Noon}, shot.Unwritten(&commonkit.Log{}))
	for {
		f := b.Front()
		if len(out) > 0 && f.Link == out[0].Link {
			return out
		}
		out = append(out, f)
		day = day.AddDays(1)
	}
}

// Mine is the app with all that the reader may write in it at hand.
type Mine struct {
	*application.Book
	Store  *ledger.Store
	Copies *ledger.Copies
	Notes  *commonkit.Notebooks[string]
	Log    *commonkit.Log
}

// Wrote is the app over what the reader wrote before.
func Wrote(all ...record.Entry) *Mine { return Opened(&ledger.Store{All: all}) }

// Opened is the app over a store of its own.
func Opened(store *ledger.Store) *Mine {
	m := &Mine{Store: store, Copies: &ledger.Copies{}, Notes: &commonkit.Notebooks[string]{}, Log: &commonkit.Log{}}
	m.Book = application.New(Held(), application.Clock{Today: Now, Minute: shot.Noon}, diary.Deps{Store: store, Books: m.Notes, Copies: m.Copies, Log: m.Log})
	return m
}

// SomeWeeks are the entries of a reader who has kept My bread for some weeks: those of the pictures.
func SomeWeeks() []record.Entry { return shot.Entries() }

// Typed is words that were entered with the keys.
func Typed(s string) ink.Words { return ink.Words{Typed: s} }
