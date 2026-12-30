# InkBread

From grain to golden crust, for the eInk reMarkable Paper Pro device

![The front page in landscape: the bread of the day beside the twelve subjects](docs/inkbread-front-landscape.png)

*The app's own screens, drawn by `cmd/screenshot`. Held the other way round, the
tablet shows the [portrait page](docs/screens/inkbread-front-portrait.png).*

A companion to bread. It goes from a bread to its grain, to the mill that ground it, to the oven that baked it and to the people who
eat it at a wedding or on a feast. It shows a loaf in the oven minute by minute, what salt does to a dough and which cause stands
behind which fault. My bread is a diary of your own bakes. What is built in needs no network; the full articles of Wikipedia do.

> **Commercial licences available.** InkBread is free and open source under
> GPL-3.0. If those terms do not suit what you are building, such as a
> closed-source product, a commercial licence can be bought from me separately.
> It covers my own code; third-party libraries, the words and
> figures of the sources and the photographs keep their own licences. See
> [commercial licensing](https://ernster.dev/commercial-licensing.html).

## Who it is for

Anyone with a reMarkable Paper Pro in developer mode, with xovi and AppLoad, who
bakes bread, eats it or wonders where it comes from. A sliced loaf is as welcome as a starter ten years old.

![Minute by minute in landscape: one loaf drawn at six moments in the oven, with the heat inside it beneath](docs/inkbread-spring-landscape.png)

*One loaf in one oven, to the heights that were measured. It is no forecast for another.*

![A feeding in landscape: nine heights of a starter in its jar, a gap where none was written down and the highest mark at 2.4 times the first](docs/screens/inkbread-mine-feeding-landscape.png)

*My bread, with entries made up for the picture.*

## Who it is not for

- An unmodified tablet.
- Anyone who wants advice on health or needs to know that a food is free of an allergen: the app never says so.
- Anyone who wants to be told how long a dough rises: that goes with its warmth, so InkBread gives no universal rising time.
- Anyone who wants to turn one country's flour types into another's: the scales measure different things.
- Anyone looking for a shop, a shop's price or the best bread: the only prices are those you write down yourself and nothing is judged by quality.

## What it does

- **Breads:** 262 of them, 201 in full and 61 with a shorter page. 34 are neighbours of bread and marked so. Sort them by kind, country or grain;
  choose by what raises them, by grain or by oven; set three side by side.
- **The world:** 93 countries and peoples that our sources tell of, with 125 places on the map and the 61 names of breads that the EU protects or was asked to.
- **Customs:** 45, by sort, by the day of the year and by country.
- **Grain and flour:** 38 grains and what stands in for grain, 29 flours, a grain cut open and the harvests of 12 crops from 1961 to 2024.
- **Mill and oven:** 33 mills and machines from the hand stone to the roller; 17 ovens, griddles and other ways to bake.
- **Dough:** salt, gluten, yeast, the rise, sourdough and the strength of flour, each from a named study or an old manual.
- **In the oven:** degree by degree, minute by minute, the crust and why bread goes stale.
- **Workshop:** 17 steps, 11 tools and 211 recipes of others, whole, each with its source.
- **Faults:** 13 of them against 17 sorts of cause.
- **History:** 90 dated moments, 25 people and 10 patents. Slavery is told plainly.
- **Laboratory:** baker's percentages, more or fewer loaves, a preferment, feeding a starter, the water's temperature, ice, the weight lost in baking,
  two flours, units and a plan counted backwards.
- **My bread:** a diary of your own, by hand or by keys. Bakes with their warmth, their hours as planned and as they went, their weight before and after the oven,
  crust, crumb and flavour; formulas in baker's percentages, your own or begun from a recipe held here; starters with their feedings and how far each rose; flours with
  the figures on their bags. Set two or three bakes side by side and see what a loaf cost by your own prices. One button writes a copy of it all on the tablet; it can be brought in again.
- **Bread of the day** on the front page.
- **Find** any of them by name, accents or not.
- **Notes by hand** about any one of them.
- **Read about it** opens the Wikipedia article with its pictures. It needs Wi-Fi
  the first time; after that it is kept on the tablet.
- **Bookmarks** keep a page to come back to.
- **Turns with the tablet** between a landscape and a portrait layout.

Every page says what stands behind it: Sources, Measured, Worked out or Schematic. What no source gives is
written "not known".

## What it does not do

- It does not hold every bread. The 262 are those our sources describe. More than half of its moments of history lie in Europe, because the sources lean that way.
- It does not say where a bread was invented. "Told of in" names the countries a source speaks of.
- It does not forecast your dough or your oven. A study's minutes are those of its own loaves.
- It has no recipe of its own and names eight breads for which no free one was found. The recipes are printed as their sources have them; nobody has baked them for this app.
- It does not advise tasting raw dough. Every recipe carries a public authority's words on raw flour.
- It does not remind you to feed a starter or to bake: it does not run while it is closed. Nor does it say when a starter is ripe.
- It does not check what you write in My bread. One bake beside another proves little; the page says so. A copy holds no page of Notes.

What you write in My bread is kept until you delete it. It asks for no account and has no active AI in the software. Nothing leaves the tablet but the
requests for an article you ask to read. Each names the app, its version and
this page, as Wikipedia asks.

## Built with

| Part | With |
|---|---|
| Language | Go 1.26, one binary with no C code |
| Screen | AppLoad's qtfb, through [reMarkablePro-common](https://github.com/oernster/reMarkablePro-common) |
| Words of every subject | sentences of [Wikipedia](https://en.wikipedia.org), each at a recorded revision; open papers |
| Steps and faults | The Army Baker, TM 10-410, United States War Department, 1941 |
| Recipes | [Wikibooks](https://en.wikibooks.org); two old cookery books |
| Measured charts | open papers under CC BY |
| Harvests | [FAOSTAT](https://www.fao.org/faostat/) of the FAO |
| Protected names | [eAmbrosia](https://ec.europa.eu/agriculture/eambrosia/geographical-indications-register/), the EU's register |
| Raw flour, mould, acrylamide, flour dust | the Food Standards Agency; the Health and Safety Executive; the U.S. Food and Drug Administration; the U.S. Centers for Disease Control and Prevention |
| Laws | [legislation.gov.uk](https://www.legislation.gov.uk); the Code of Federal Regulations of the United States |
| Molecule | [PubChem](https://pubchem.ncbi.nlm.nih.gov) |
| Maps | [Natural Earth](https://www.naturalearthdata.com/) |
| Photographs | [Wikimedia Commons](https://commons.wikimedia.org). [SOURCES.md](SOURCES.md) names each maker |
| Articles | Wikipedia's MediaWiki API and Wikimedia Commons |
| Fonts | DejaVu Sans and DejaVu Serif, embedded |

## Install

On Windows, a Mac with Apple Silicon or 64-bit Linux, [InkFoundry](https://ernster.dev/InkFoundry/) does it:

1. Keep your documents first: the apps need developer mode and turning it on
   erases the tablet. [How to back up](https://ernster.dev/InkCacao/backup.html).
2. [Download InkFoundry](https://ernster.dev/InkFoundry/download.html),
   run it and connect the tablet with its cable. It prepares the tablet.
3. Tick InkBread and press Install.
4. Open AppLoad on the tablet and start InkBread.

### From source

Prepare the tablet once with the
[setup guide](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md).
Then, with Go 1.26 installed and the computer online:

```powershell
git clone https://github.com/oernster/InkBread.git
Set-Location InkBread
.\build.ps1
.\deploy.ps1 -Tablet <tablet address>
```

```sh
git clone https://github.com/oernster/InkBread.git
cd InkBread
./build.sh
./deploy.sh <tablet address>
```

After a reMarkable software update, AppLoad has to be
[set up again](https://github.com/oernster/reMarkablePro-common/blob/main/SETUP.md#after-a-remarkable-software-update).

## Test

```powershell
.\test.ps1
```

```sh
./test.sh
```

## More screens

- [The wall of breads](docs/screens/inkbread-breads-landscape.png)
- [One bread](docs/screens/inkbread-bread-portrait.png)
- [Where breads are told of](docs/screens/inkbread-world-landscape.png)
- [Faults and their causes](docs/screens/inkbread-faults-landscape.png)
- [A preferment worked out](docs/screens/inkbread-preferment-landscape.png)
- [One bake of your own](docs/screens/inkbread-mine-bake-portrait.png)
- [A formula of your own](docs/screens/inkbread-mine-formula-portrait.png)
- [Three bakes side by side](docs/screens/inkbread-mine-side-landscape.png)

## Documents

- [REQUIREMENTS.md](REQUIREMENTS.md): what it does and the test behind each rule
- [ARCHITECTURE.md](ARCHITECTURE.md): the layers and the decisions
- [DECISIONS-TRADEOFFS.md](DECISIONS-TRADEOFFS.md): what was chosen, what it costs and why
- [TESTING.md](TESTING.md): the gate and what each suite proves
- [DEVELOPMENT.md](DEVELOPMENT.md): working on it from source

## Room on the tablet

InkBread takes about 95 MB, most of it photographs. InkFoundry keeps the old copy until an update is in place, so an update needs about twice that for a moment.

Each Wikipedia article you open is kept with its pictures and is not in that figure. The few measured across these apps took 0.5 to 4 MB each. Nothing kept is removed by itself, so it grows as you read. The app does not watch the room left. On a full tablet a new article does not open; nor can what you write be saved. If you mean to read a lot, about 500 MB free is a sensible amount: room for more than a hundred at the larger size.

To clear only the saved articles, open InkFoundry 1.13.0 or later, press More beside the app, then Clear what it saved; the button shows once there is enough to be worth it. Your handwritten notes, My bread, bookmarks and settings stay. Reading an article again then needs Wi-Fi, since it is fetched afresh.

## Supporting the project

InkBread is free and stays free. There is no paid tier, no licence key and no
feature held back behind a donation.

<a href="https://www.paypal.com/ncp/payment/M7XJUDDW6MMA8"><img src="assets/donate.png" alt="Donate to InkBread" width="120"></a>

## Licence

© Oliver Ernster. InkBread's own code is free software under the GNU General
Public License, version 3 (GPL-3.0); see [LICENSE](LICENSE). A commercial licence
for my own code is also available, separately from the open-source licence: see
[commercial licensing](https://ernster.dev/commercial-licensing.html).

The words, the figures and the photographs built in are other people's work and keep their own terms.
So do the `golang.org/x` libraries (BSD 3-Clause) and the DejaVu fonts.
[NOTICE.md](NOTICE.md) says what each licence covers.
