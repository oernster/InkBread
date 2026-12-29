// Command inkbread is the composition root: it builds every adapter, hands them to the run loop and owns nothing
// else.
package main

import (
	"context"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	worded "remarkablepro-common/application/atlas"
	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/infrastructure/awake"
	"remarkablepro-common/infrastructure/clock"
	"remarkablepro-common/infrastructure/launch"
	"remarkablepro-common/infrastructure/notebooks"
	"remarkablepro-common/infrastructure/records"
	"remarkablepro-common/infrastructure/shelf"
	"remarkablepro-common/infrastructure/statefile"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/loop"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/leaf"
	"remarkablepro-common/ui/screens"

	"inkbread"
	"inkbread/internal/application"
	"inkbread/internal/infrastructure/packed"
	"inkbread/internal/ui/look"
)

const (
	appName         = "inkbread"
	stateFile       = "state.json"
	experimentsFile = "experiments.json"
	notesDir        = "notes"
	entriesFile     = "mine.json"
	// journalDir is the folder under the reader's own that copies are written to.
	journalDir = appName + "-journal"
	// stateFormat versions the state file and that of the experiments.
	stateFormat = 1
)

func main() {
	os.Exit(run())
}

func run() int {
	// The window keeps the portrait size, the panel's own shape (FR-008).
	session, ok := launch.Start(appName, inkbread.Version, look.Size())
	if !ok {
		return 1
	}
	defer session.End()
	log := session.Log

	// From here only what is built into the binary can end the run.
	info, err := screens.NewInfo(screens.Files{
		Manifest: inkbread.Manifest, Logo: inkbread.Logo, Subtitle: application.Motto, Version: inkbread.Version,
		Licence: inkbread.Licence, Address: inkbread.LicenceAddress, Credits: look.Credits,
	})
	if err != nil {
		log.Printf("about: %v", err)
	}
	fonts, err := canvas.NewFonts()
	if err != nil {
		log.Printf("%v", err)
		return 1
	}
	held, err := packed.Load()
	if err != nil {
		log.Printf("%v", err)
		return 1
	}
	pictures := atlas.Pictures{Read: packed.Picture, Log: log}
	notes := notebooks.In(filepath.Join(session.Config, notesDir), log)
	home, err := os.UserHomeDir()
	if err != nil { // the copies are then beside the app, which their page says
		log.Printf("the home folder: %v", err)
	}
	book := application.New(held, application.Clock{Today: clock.Today, Minute: minute}, diary.Deps{
		Store: records.At(filepath.Join(session.Config, entriesFile)), Books: notes, Copies: records.CopiesIn(filepath.Join(home, journalDir), application.Name, log), Log: log,
	})
	desk := leaves.Open(book, statefile.New[application.Settings](filepath.Join(session.Config, experimentsFile), stateFormat),
		statefile.New[worded.State[leaves.Page]](filepath.Join(session.Config, stateFile), stateFormat), notes, log)
	book.Unwrites(desk.Unwrite)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()
	leaf.Run(leaf.Deps{
		Tablet: loop.Tablet{
			Stock: shelf.Open(session.Cache, inkbread.Agent(), log), Has: atlas.Has(fonts), Log: log, Screen: session.Screen,
			After: time.After, Awake: awake.New(appName, log).Hold, Info: info,
		},
		Fault: "InkBread has a fault", Asks: true, Desk: desk, Painters: look.Painters(fonts, info.About, pictures),
	}).Run(ctx)
	return 0
}

// minute is how many minutes of today are past, for a plan that may begin no earlier.
func minute() int {
	now := time.Now()
	return now.Hour()*int(time.Hour/time.Minute) + now.Minute()
}
