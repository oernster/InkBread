# Architecture

The requirements live in [REQUIREMENTS.md](REQUIREMENTS.md). The approved screens
are the golden images in `cmd/screenshot/testdata`, one for each layout.
[DECISIONS-TRADEOFFS.md](DECISIONS-TRADEOFFS.md) says what was chosen, over what and at what cost.

## 1. Invariants

| # | Invariant | Enforced by |
|---|---|---|
| I-1 | Dependencies point inwards: `ui → application → domain ← infrastructure`, across this module and the shared one alike | `tests/structural/structural_test.go`, which runs the shared guards (`remarkablepro-common/archtest`) |
| I-2 | The domain imports no I/O, concurrency or randomness package and never reads the wall clock | the same guard |
| I-3 | One home for colours, the shared `ui/theme`; pure hues, black, white and greys only | the same guard; the shared `ui/theme` tests |
| I-4 | No user-specific data in source, tests or docs | the same guard |
| I-5 | No Go file over 400 lines; none in the 381 to 399 band | the same guard |
| I-6 | Every screen draws exactly as its golden image; no word is cut | `cmd/screenshot/main_test.go`, `tests/fit` |
| I-7 | Nothing is fetched until the reader asks for an article | the shared `ui/atlas/loop` tests |
| I-8 | A panic while drawing or beside the loop is a line in the log and a screen that says so; the app goes on | the same tests |
| I-9 | Ink that cannot be saved stays on the page and is said to be unsaved | the shared `ui/writing` tests (`TestInkThatCannotBeSaved`) |
| I-10 | A sentence stands unchanged with its source beside it | `cmd/packinkbread` against the sources themselves; `TestAGoodListPasses` in it |
| I-11 | Whatever names another thing names one that is there | `TestBadDataIsRefused` in `internal/infrastructure/packed` |
| I-12 | The sums of the laboratory hold; what cannot be worked out is refused in words | `TestTheWorkedExamples`, `TestRefusals` in `internal/application`; the tests of `internal/domain/dough` |
| I-13 | A photograph that is not the one chosen or whose licence does not let it be passed on stops the packing | `TestEachPartFindsItsFault` in `cmd/packinkbread` |
| I-14 | No page gives a rising time of the app's own; every page where dough is handled carries an authority's words on raw flour | `TestNoRisingTime`, `TestRawFlour` in `internal/application` |
| I-15 | What the reader writes down is kept until the reader deletes it; what cannot be saved stays on the page and is said to be unsaved | the shared `application/diary` tests (`TestDeleting`, `TestASaveThatFails`); `TestEntriesAfterARestart` in the shared `infrastructure/records` |
| I-16 | A bake keeps its formula as it was on the day | `TestABakeKeepsItsFormula` in `internal/application` |
| I-17 | Two heights are joined only when nothing is missing between them | `TestGaps` in `internal/domain/rise`; `TestHowFarAStarterRose` in `internal/application` |

## 2. Layers

```
internal/domain/
  breads                    the breads: what they are chosen by, sorted by and found by
  world                     the customs with their days; the protected names
  dough                     baker's percentages, preferments, warmth, ice, loss, blends, units, a plan counted backwards;
                            the percentages of a formula of the reader's
  rise                      the heights of a starter in its jar: how far it rose, where nothing was written down
  measured                  the sets of measured figures and the harvests
  workshop                  what goes into a recipe by weight; the faults with their causes
internal/application        what the app does: Book (the page behind every link and every word it shows), with
                            files for each subject
internal/infrastructure/
  packed                    the data and photographs built in, read and held to itself
internal/ui/
  look                      what the app hands to the shared painters: its size, what About says of its sources
  shot                      one of each kind of screen in both layouts
cmd/inkbread                the composition root
cmd/packinkbread            holds the data to its published sources; makes the photographs
cmd/genicon                 the launcher icon, from assets/app-icon.png
cmd/screenshot              writes the screens as pictures; holds the golden images
files.go                    the files built in from the repository's root
appload/                    the AppLoad manifest
testkit/                    what the tests share
tests/fit                   every page in both layouts: nothing cut, every letter drawn, no way that leads nowhere
tests/structural            the shared guards over this tree
tests/speed                 the pages timed, run on the tablet
```

## 3. How it runs

### 3.1 From the sources to the tablet

The lists are kept in `packed/data`. `cmd/packinkbread` holds every sentence in them to its source, at
the version recorded beside it; it makes the photographs and SOURCES.md. The app reads what is built in
once, at its start; `packed.Load` refuses data that points at something InkBread does not hold. The outlines of the
countries are the shared module's.

### 3.2 A page is data

InkBread draws nothing itself. `application.Book` answers a `leaves.Leaf` for each place in the app: a title,
what stands behind the page, its credit, its blocks for each layout and the ways that lead on. The shared `ui/leaf`
measures the blocks, shares the room between them and draws them. What does not fit, a letter the fonts lack and a
word cut short are all told by the painter, so `tests/fit` can hold every page to its place.

### 3.3 A subject

`application/book.go` names the subjects and sends a link to the one it belongs to; `rooms.go` names the pages that are of no one
thing; `front.go` holds the front page and the bread of the day; `figures.go` says what each number covers and what the search finds.
The pages of a thing, a list, a moment, a person, a patent and a recipe are those of the shared `application/compendium`; the files of
`application` add the pages that only InkBread has, such as `choose.go`, `traditions.go`, `ovencharts.go`, `faults.go` and `plan.go`.

### 3.4 The laboratory

A tool takes its settings from the shared dials, asks `domain/dough` and lays out what comes back. The domain answers a result or
the reason why there is none; the page writes that reason in the result's place with the settings that would mend it. No tool keeps
anything but its settings, save when the reader taps "Keep this feeding": that writes an entry of My bread.

### 3.5 My bread

What the reader writes down is a `record.Entry` of the shared module: a kind, a number never given again, its fields and its ingredients.
`application/mine.go` says which kinds InkBread keeps, a bake, a formula, a starter, a feeding and a flour, with the fields of each; the shared
`application/diary` writes, changes, deletes and copies them and works out their cost. The pages that only InkBread has are in files of their own:
`minehome.go`, `bake.go`, `hours.go`, `together.go`, `formula.go`, `starters.go`, `risen.go` and `myflours.go`, with `sheet.go` for an entry of several figures
and `minedrawings.go` for the bars.

A bake takes the ingredients of its formula with it, so a later change of the formula leaves it alone. Whether an ingredient is flour is first told by its name; what
the reader says outranks that and is kept with the entry. A tap that changes an entry is a `leaves.Write`; one that only leads on is a `leaves.To`, so the walk through
every page changes nothing.

### 3.6 The loop

One goroutine, the shared `ui/atlas/loop`, owns the desk and the screen. A page records the
places on it that answer a tap as it draws them, so what is drawn and what answers cannot
differ. An act on a page is a link to another place, a setting changed or both; no subject has code of its own for a tap.

### 3.7 What is kept

| File | Holds |
|---|---|
| `~/.config/inkbread/state.json` | the bookmarks, the order of the notes, the pens as they were last left |
| `~/.config/inkbread/experiments.json` | the settings of the tools and the choices made |
| `~/.config/inkbread/notes/` | one file for each thing written about |
| `~/.config/inkbread/mine.json` | the reader's own entries, handwriting included |
| `~/inkbread-journal/` | a folder for each day's copy: `entries.json`, `bakes.csv`, `formulas.csv`, `starters.csv`, `feedings.csv` and `flours.csv` |
| `~/.cache/inkbread/articles/` | one file an article, with an index |
| `~/.cache/inkbread/pictures/` | each picture as fetched |

Every file is written whole or not at all. Nothing is ever removed to save space. Notes that
cannot be read are moved aside and kept.

## 4. What comes from the shared module

| Shared piece | Used for |
|---|---|
| `domain/cited`, `application/credits` | the words and pictures of others with who made them |
| `domain/dates`, `infrastructure/clock` | the day and what has its turn on it |
| `domain/almanac`, `infrastructure/compendium`, `application/compendium` | things, moments, people, patents, recipes and warnings: held, read, held to their sources and shown |
| `domain/kitchen`, `domain/dials` | amounts and heats of recipes; the settings of a tool |
| `domain/record`, `domain/ink`, `application/diary`, `infrastructure/records` | the reader's own entries: what one holds, its handwriting, its pages, its file and its copies |
| `application/leaves`, `ui/leaf` | pages as data; the one painter of them; the desk over them |
| `infrastructure/sources`, `photographs`, `answers`, `pace` | holding the data to its sources and making the photographs |
| `application/atlas`, `ui/atlas`, `ui/atlas/loop` | bookmarks, notes, moves, the head and foot of a page, the search, the run loop |
| `ui/reader`, `infrastructure/shelf` | fetching, keeping and showing a Wikipedia article |
| `infrastructure/launch`, `statefile`, `notebooks`, `awake`, `genicon`, `pngfile` | the start, the files kept, staying awake while fetching, the launcher icon, the pictures of the screens |
| `domain/geography`, `domain/countries`, `infrastructure/countries` | the countries of today on a map |
| `domain/surface`, `infrastructure/qtfb` | the screen: turns, taps, the pen and parts shown again |
| `ui/canvas`, `ui/theme`, `ui/screens` | drawing, the pure hues, the menu, About and the licence |
| `testkit`, `testkit/leafkit`, `testkit/atlaskit`, `archtest` | golden images, the walk through every tap, the fake screen, the guards |
| `gate.ps1`, `build-app.ps1`, `deploy-app.ps1` and their `.sh` twins | what the scripts here run |

## 5. Design decisions

| Decision | Chosen | Rejected | Why |
|---|---|---|---|
| A page | data, laid out by one painter | a layout and a painter for each page | over a hundred kinds of page in two layouts could not be kept in step |
| Where a bread is from | "told of in" | a country of origin | a source that tells of a bread somewhere does not prove where it began |
| How long a dough rises | charts of one trial and a plan with the reader's own lengths | one time | time goes with temperature |
| A chart | one study on one basis | several studies on one axis | their flours, ovens and measures differ |
| The shape of a bread | a list of our own from the photographs, said on the page | a fact of the data | no source sorts breads so |
| The sorts of cause of a fault | ours, said on the page | the manual's own | the manual lists causes without sorting them |
| Flour types of countries | side by side with no table between them | a conversion | their scales measure different things |
| A recipe | whole and as printed, with its source | mended or made up here | nobody baked it for this app |
| A starter in a formula of the reader's | a part of its own | its flour and water shared out among the others | what is in it is seldom known and bakers write it as one line |
| Heights far apart in time | a gap | one line through all | the peak may lie where nobody looked |
| Weights that a recipe does not state | none worked out | cups turned into grams | what a cup weighs depends on how it is filled |
| The counts on every page | counted from the data | written down | a bread added would make them wrong |
| What has no photograph | a page laid out without one | an empty box or a picture of something else | a picture of something else is a wrong statement |
| The settings of the tools | a file of their own | the bookmarks' file | they outlive the app's run, whatever page it was left on |

See [TESTING.md](TESTING.md) for the gate and what each suite proves;
[DEVELOPMENT.md](DEVELOPMENT.md) says how to build it.
