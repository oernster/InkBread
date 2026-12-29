# InkBread: Requirements

Written on 2026-12-29 from the user's plan and from research read the same day. No page is built before its
drawings are approved. The counts are those of what is built in.

## 1. Introduction

### 1.1 Purpose

The world of bread, for the reMarkable Paper Pro: "From grain to golden crust". It lets the reader go from a bread to its grain,
to the mill that ground it, to the oven that baked it and to the people who eat it at a wedding or on a feast. It shows a loaf in the
oven minute by minute and degree by degree, what salt does to a dough and which cause stands behind which fault. A laboratory works
out the baker's percentages and what follows from them and says what it will not work out. Each statement says who makes it. The app fetches a full
Wikipedia article only when the reader asks for one; what is built in needs no network.

### 1.2 Intended audience

Whoever reads it on the tablet and whoever builds and maintains it.

### 1.3 Scope

| Phase | Release | Contents |
|---|---|---|
| 1 | 1.0.0 | Breads, The world, Customs, Grain and flour, Mill and oven, Dough, In the oven, Workshop, Faults, History, Laboratory; Find, Bookmarks, Notes and About these figures from every page that can use them |
| 2 | 1.1.0 | My bread: the reader's own bakes, starters, flours and formulas, a photograph-free diary of them and a copy to keep |

Won't, in any release planned here: one rising time for everyone, advice on health, prices from a source, shopping, a ranking of breads by quality,
advice to taste raw dough, heating flour at home, turning one country's flour types into another's.

Out of scope: sandwiches as a subject, cakes, biscuits, pasta and beer. A neighbour of bread stands here only when a source tells of it as bread or beside bread.

### 1.4 Definitions

| Term | Meaning here |
|---|---|
| Bread in full | A bread with enough facts and words from our sources for a whole page: 201 |
| Shorter page | A bread with fewer facts: 61 |
| Next to bread | A neighbour of bread, such as a pancake of fermented batter; marked on its page and with a star in the lists: 34 |
| Country | A country or people of whom a source tells the bread. Never its proven origin |
| Baker's percentage | The weight of a part as a share of the weight of the flour |
| Preferment | Flour, water and yeast or starter, mixed ahead and left to ferment before the dough is made |
| Starter | A sourdough culture that is kept and fed |
| Proof, rise again | The last rise, after shaping |
| Crumb | The inside of a loaf |
| Lame | A blade that cuts the top of the dough before baking |
| W | A flour's strength, as an alveograph measures it |
| Staling | The growing firm of bread as its starch orders itself again; not only drying |
| Firming rate | Newtons a day by which the crumb needs more force to be pressed |
| Moment | A dated event of history with a source |
| The army manual | TM 10-410, The Army Baker, United States War Department, 1941 |

### 1.5 References

- ISO/IEC/IEEE 29148:2018 (requirement quality characteristics); EARS for the wording of requirements; MoSCoW for their priority
- The Army Baker, TM 10-410, United States War Department, 1941
- FAO, FAOSTAT, crops and livestock products
- eAmbrosia, the European Union's register of geographical indications
- InkCacao: REQUIREMENTS.md, the nearest app in shape
- Wikipedia: <https://en.wikipedia.org>
- Wikimedia Commons: <https://commons.wikimedia.org>
- InkBoard: REQUIREMENTS.md, FR-030 and FR-043 (turning), NFR-COLOUR-002 (colours)

## 2. Overall description

### 2.1 Product perspective

An AppLoad application beside the other eInk apps, sharing their code through the `reMarkablePro-common` module.

### 2.2 User classes

One: the reader. A sliced loaf is as welcome as a starter ten years old.

### 2.3 Operating environment

The tablet as measured in InkBoard's section 2.3: aarch64, AppLoad 0.6.0 on xovi, one 1620 × 2160 qtfb surface in
RGB565, taps in surface pixels and a rotation code on connecting and on every turn. The tablet falls asleep within
seconds of the last touch and every program on it stands still until it wakes; the shared `awake` package holds it awake
while a program asks.

What the sources give, read on 2026-12-29. The counts were taken from the files built in by a script:

| Source | What it gives | Counted |
|---|---|---|
| Wikipedia | Breads | 262: 201 in full, 61 with a shorter page. 34 of them are next to bread; 35 have a point their sources do not settle; each has a free photograph that was looked at |
| Wikipedia | Where breads are told of | 93 countries and peoples; 125 named places with coordinates |
| Wikipedia | Kinds | flatbread 67, loaf 45, roll or bun 32, enriched or festive 24, filled or topped 22, fried 15, batter bread 13, ring or knot 11, quick bread 10, crisp 9, steamed 8, next to bread 6 |
| Wikipedia | What raises, what cooks, what grain | Raising named for 167, cooking for 207, grain for 180; a bread may have two of a kind |
| Wikipedia | Grains, flours, ovens, mills | 38, 29, 17 and 33 |
| Wikipedia | Customs, moments, people | 45 customs; 90 moments; 25 people |
| eAmbrosia | Protected names of breads and their kin | 61 of 19 countries: 54 registered, 7 applied for |
| Open papers | Measurements | the tables and curves of 8 papers |
| The army manual | Steps and faults | 17 steps; 13 faults with 74 causes |
| Food Standards Agency, Food and Drug Administration, Centers for Disease Control and Prevention, Health and Safety Executive | Raw flour, mould, acrylamide, allergens, flour dust | 8 warnings in their own words |
| PubChem | Molecules to draw | 1 |
| FAOSTAT | Harvests | 12 crops, 1961 to 2024. No row for teff, spelt, emmer or einkorn; none for flour or bread |
| Wikibooks, two old cookery books of the United States | Recipes | 211: 141 from Wikibooks, 70 from the books; 93 state weights in metric units |
| Google Patents, Wikipedia | Patents | 10, one of them with its drawing |
| Wikimedia Commons | Photographs | 378 in two sizes, 78 MB; each looked at and credited |

**What has no photograph:** 10 of the 38 grains, 10 of the 29 flours, 7 of the 33 mills, 4 of the 17 ovens, 11 of the 17 steps, 5 of the 11 tools, 28 of the 45 customs and
every fault. No free one was found that shows them.

**No free recipe was found** for pizza dough, brioche, panettone, crumpets, lavash, mantou, pumpernickel or any bread without gluten. The app names them as missing and
writes none of its own.

**Breads that are missing** since our sources had too little or no page of their own: bloomer, farmhouse loaf, huffkin, granary bread, Vollkornbrot, pan de cristal, pain complet, pogne, papo-secos, Ethiopian dabo, pain de Gonesse;
pain de mie is named within the pullman loaf's page.

History leans to Europe because the sources do: 49 of the 90 moments. The app says so on the page of history.

### 2.4 Constraints

- C-1: The application runs under AppLoad 0.6.0 on xovi. Its launcher is named "InkBread"; its folder is
  `/home/root/xovi/exthome/appload/inkbread`.
- C-2: All application files live under `/home`.
- C-3: No API keys: every source is free and keyless.
- C-4: No user-specific data in source code, documentation or tests.
- C-5: Code the other apps share comes from `reMarkablePro-common` through a `replace` directive to the sibling folder; a
  piece a second app needs moves there rather than being copied.
- C-6: Clean architecture as in the other apps: ui → application → domain ← infrastructure, held by structural tests;
  domain and application at 100% coverage.
- C-7: All data is built into the application. Commands run by the maintainer make it from named versions of the
  sources, each checked by its SHA-256 or its revision.
- C-8: No data or picture is released until its source's terms allow it to be passed on, commercially as well.
- C-9: Go only: no Python, no C or C++ on the tablet or in the commands.
- C-10: Quantities are held in SI units; the unit is part of the type's name. Mass and volume are never exchanged for one another.
- C-11: One chart shows one study on one basis. Figures of two studies never share an axis.
- C-12: A sentence the research marks "do not show" is never shown; one it marks as needing a label stands only under the name of what it speaks of.

### 2.5 Assumptions and dependencies

| ID | Assumption | Checked by | Confirm by |
|---|---|---|---|
| A-1 | The pages the sister apps share for lists, history, people, recipes and the laboratory serve this app without a change to how theirs look | Their golden images | Before 1.0.0 is released |
| A-2 | The cross table of faults, with causes written upright over 17 columns, is readable on the panel | The user's eye on the tablet | Before 1.0.0 is released |
| A-3 | Natural Earth's outlines, with the borders the shared module already corrects, serve the maps here | Looking at each map at both ends of its zoom | Before 1.0.0 is released |

## 3. Requirements

Priorities use MoSCoW: Must, Should, Could, Won't. Within a phase every requirement is needed for that phase's release.
Words in quotation marks are the words on a button.

### 3.1 Functional requirements: every subject

**FR-001 Front page** (Must, phase 1)
InkBread shall show a front page with one tile for each subject in that release; a tap on a tile opens its subject.
Acceptance: 1.0.0 shows eleven tiles, the Laboratory's of double width; 1.1.0 shows My bread as the twelfth; the number under each tile equals the one a test counts in the data.

**FR-002 Label of a page** (Must, phase 1)
InkBread shall show on every subject's page the word Sources, Measured, Worked out or Schematic for what is showing.
Acceptance: inspection of the golden images of every subject in both layouts.

**FR-003 Credit** (Must, phase 1)
InkBread shall name on every subject's page the source of its figures, words and pictures with their licence; a photograph
also names its maker. A list of small photographs says that each is credited on its own page.
Acceptance: inspection of the golden images; a test finds the credit of every photograph on the page a list leads to.

**FR-004 About these figures** (Must, phase 1)
When the reader taps About these figures in the corner menu, InkBread shall show for the subject on the page (from the front page, for every subject) what its numbers
cover and what they leave out, then its sources with their licences. SOURCES.md names every article, page and picture with its version.
Acceptance: a test finds the words for every subject; they say that the breads are those our sources describe, not all there are.

**FR-005 Missing value** (Must, phase 1)
If a source has no value for a figure, then InkBread shall write "not known" in its place.
Acceptance: the grain of coppia ferrarese shows "not known".

**FR-006 Bookmarks** (Must, phase 1)
InkBread shall list the bookmarks, the latest first, offer "Keep this page" above them and a cross on each that removes
it; a tap on one shows that page.
Acceptance: a bookmark is there after a restart and shows the same page.

**FR-007 Bookmark not saved** (Must, phase 1; the failure path of FR-006)
If a bookmark cannot be saved, then InkBread shall say so on the screen and log the reason.
Acceptance: with the folder read-only, the words are shown.

**FR-008 Layout follows the tablet** (Must, phase 1)
When AppLoad reports a rotation, InkBread shall draw whatever is showing again in the landscape layout for codes 1 and 2
and in the portrait layout for codes 0 and 3, keeping the choices, the letters entered, the settings of a tool and an article's page.
Acceptance: a test per screen turning a fake screen and then tapping a control of the new layout.

**FR-009 Start on the front page** (Must, phase 1)
When InkBread starts, it shall show the front page. "Contents" at the foot of every page leads back to it. Until the app is closed, the choices made
and the settings of each tool stay as they were left.
Acceptance: set the flour to 600 g, go to the front page, open the tool: it is still 600 g.

**FR-010 Corner menu** (Must, phase 1)
InkBread shall offer in the shared corner menu, which opens over the page showing: Back, About these figures, About,
Licence and Close InkBread.
Acceptance: Close returns to the tablet's interface.

**FR-011 Words shown** (Must, phase 1)
InkBread shall describe each thing with whole sentences of its source, unchanged, taken from a revision or a page that is
recorded; where a pronunciation was taken out, the credit says so. The short lines that are the app's own say only what the data on that page shows.
Acceptance: a test compares every built-in sentence with its recorded source; none opens with a word that leans on a sentence not shown.

**FR-012 Read about it** (Must, phase 1)
When the reader taps "Read about it", InkBread shall show the Wikipedia article of what is showing in the shared reader
(its credits at the end) and keep it with its pictures. A page with no such article offers no such button.
Acceptance: Back returns to the same page; the article opens again with the network off.

**FR-013 Article that cannot be had** (Must, phase 1; the failure path of FR-012)
If an article is not kept and cannot be fetched, then InkBread shall say on the page whether Wi-Fi is needed, Wikipedia is
busy or it has no such article.
Acceptance: with the network off, the page says that Wi-Fi is needed to read it the first time.

**FR-014 Find** (Must, phase 1)
When the reader enters letters on the shared keys, InkBread shall list what matches: a word starting with them in the name of a bread, grain, flour, oven, mill, custom, person, moment
or recipe, those of a name that starts so first, with the sort of each. Accents count for nothing.
Acceptance: "bar" lists barbari bread first and barley among the grains; "ruisreikaleipa" finds Ruisreikäleipä.

**FR-015 Nothing found** (Must, phase 1; the failure path of FR-014)
If nothing matches, then InkBread shall say so, keep what was entered and offer "Look on Wikipedia", which asks Wikipedia for an article of that name and
follows FR-012 and FR-013.
Acceptance: "zzz" shows the words; nothing is asked of the network before the tap.

**FR-016 Notes by hand** (Must, phase 1)
When the reader taps Notes on a page about one thing, InkBread shall open the shared notebook for it; everything written
is listed from Bookmarks. A page about no one thing offers no Notes.
Acceptance: a note on sangak is there after a restart; the wall of breads has no Notes.

**FR-017 Ink that cannot be saved** (Must, phase 1; the failure path of FR-016)
If a note cannot be saved, then InkBread shall say so on the notebook's page and keep the ink on the screen.
Acceptance: with the folder read-only, the words are shown and the strokes stay.

**FR-018 Words in English** (Must, phase 1)
InkBread shall show everything in English but proper names and the names a bread has where it is eaten.
Acceptance: no picture's own words are in another language.

**FR-019 Bread of the day** (Must, phase 1)
InkBread shall show on the front page one bread that has a photograph, with a sentence of its source. It shall be the same all day, change at midnight by the tablet's clock and need no network.
Acceptance: the same date gives the same bread on every start; none comes twice before each has come once.

**FR-020 No picture held** (Must, phase 1)
If no free photograph of a thing is held, then InkBread shall lay the page or its card out without a place for one.
Acceptance: a test finds no empty box on any page; the page of triticale has none.

**FR-021 No way to nowhere** (Must, phase 1)
If a thing has no recipe, measurement, moment, place or article, then InkBread shall show no button for it.
Acceptance: a test finds something behind every button of every page.

### 3.2 Phase 1: Breads

**FR-022 The wall** (Must, phase 1)
InkBread shall show a wall of breads in four bands by shape: loaf, ring, plait and sheet; a tap on a band opens all of that shape. The page shall say that the shape is what our own eye saw in the photograph.
Acceptance: each bread of a band has a photograph that shows that shape; the page says how many breads there are, how many are in full, how many shorter and how many next to bread.

**FR-023 The list** (Must, phase 1)
InkBread shall list all breads by name, with "Sort" for kind, country or grain. A bread next to bread carries a star that the page explains.
Acceptance: the pages of the list hold 262 breads, 34 with a star.

**FR-024 Choosing** (Must, phase 1)
When the reader taps boxes for what raises, the grain, the cooking or the kind, InkBread shall show how many breads have them all and the first of them. Each group says of how many breads it is not known. Crumb, crust and keeping are not offered.
Acceptance: rye with sourdough gives 9.

**FR-025 A choice with no bread** (Must, phase 1; the failure path of FR-024)
If no bread has all that is chosen, then InkBread shall say so and name the box whose taking away gives the most.
Acceptance: fried with sourdough and rye says that none is left; without "fried" there are 9.

**FR-026 A bread's page** (Must, phase 1)
InkBread shall show for a bread its photograph whole, its name, sentences, kind, what raises it, how it is cooked, its grain, the countries it is told of in, its protected name where it has one and ways on.
Acceptance: sangak's page leads to the oven of hot stones.

**FR-027 Shorter page** (Must, phase 1)
If our sources give few facts of a bread, then InkBread shall say on its page that it is one of the shorter ones.
Acceptance: 61 pages carry the words.

**FR-028 Next to bread** (Must, phase 1)
InkBread shall say on the page of a neighbour of bread that it is one.
Acceptance: injera's page says so.

**FR-029 What is not settled** (Must, phase 1)
Where a source calls a story a legend or two sources differ, InkBread shall show both the story and what is said of it, side by side. It shall never say that a country invented a bread.
Acceptance: Borodinsky bread shows the legend and the sentence that no source supports it.

**FR-030 Side by side** (Should, phase 1)
InkBread shall set two or three breads side by side and mark each line where they differ.
Acceptance: bagel, obwarzanek and simit show a mark at every differing line and none elsewhere.

### 3.3 Phase 1: The world and customs

**FR-031 Map of the world** (Must, phase 1)
InkBread shall fill each country by how many breads are told of there, in three steps with patterns, with a dot for each named place, a key on the page and the words that this is no proof of origin.
Acceptance: the steps equal the counts of the data; the key names every mark.

**FR-032 A country** (Must, phase 1)
InkBread shall show for a country its breads and a map whose numbers are explained on the same page.
Acceptance: India shows 19 breads on three pages; every number has its line.

**FR-033 Traditions of their own** (Must, phase 1)
InkBread shall give maize and cassava breads, steamed breads and the breads of Africa a page each, reached from the world and from history.
Acceptance: each is one tap from the page of history.

**FR-034 Protected names** (Must, phase 1)
InkBread shall list the names in the EU's register with their kind, year and country; it shall tell a registered name from one applied for. A protected name shall never be the title of a recipe.
Acceptance: 54 registered and 7 applied for; a test finds no protected name among the recipes' titles.

**FR-035 Customs** (Must, phase 1)
InkBread shall show the 45 customs by sort, by the day of the year and by country, each with its occasion and sentences.
Acceptance: the counts of the six sorts add up to 45.

**FR-036 Lavash, listed twice** (Must, phase 1)
InkBread shall show the entries of 2014 and of 2016 in UNESCO's list on one page and one map.
Acceptance: neither entry is shown anywhere without the other.

### 3.4 Phase 1: Grain and flour

**FR-037 Grains** (Must, phase 1)
InkBread shall show the 38 grains and what stands in for grain with the number of our breads that name each.
Acceptance: the numbers equal those of the data.

**FR-038 A grain's page** (Must, phase 1)
InkBread shall show for a grain its photograph, sentences, breads and harvest. It shall say that a grain holds gluten only where a public authority names it.
Acceptance: rye names the Food Standards Agency; no page calls anything free of gluten.

**FR-039 Inside a grain** (Must, phase 1)
InkBread shall show a grain of wheat cut open with its parts named, marked as a schematic that is not to scale.
Acceptance: each part has a number and a name in both layouts.

**FR-040 Four wheats** (Should, phase 1)
InkBread shall show protein, starch and fibre of einkorn, emmer, spelt and a bread wheat from one trial.
Acceptance: every bar equals the averages printed in the paper.

**FR-041 Flours** (Must, phase 1)
InkBread shall show the 29 flours and meals and say that the types of different countries are not turned into one another.
Acceptance: no page offers such a table.

**FR-042 Harvests** (Should, phase 1)
InkBread shall chart the harvest of each cereal FAO counts, by year and by country; it shall say what FAO has no row for.
Acceptance: the figures equal FAOSTAT's digit for digit; the words name teff, spelt, emmer and einkorn.

### 3.5 Phase 1: Mill and oven

**FR-043 From stone to roller** (Must, phase 1)
InkBread shall show the road from hand stones to the roller mill in photographs with ages and say that an age is that of the kind of mill, never of the mill in the picture.
Acceptance: eight stops in both layouts, in the order of the data.

**FR-044 Stones and rollers** (Must, phase 1)
InkBread shall show a pair of millstones cut through and the way of the grain through rollers as schematics.
Acceptance: each part has its name on the page.

**FR-045 A mill's page** (Must, phase 1)
InkBread shall show for a mill its photograph, sentences, what turns it and its place.
Acceptance: the panemone windmill says that wind turns it and leads to its place.

**FR-046 Ovens** (Must, phase 1)
InkBread shall show the 17 ovens, griddles and fires, each with the breads it bakes.
Acceptance: the tandoor's page shows a schematic; its photograph says that it is of ovens made for gardens.

### 3.6 Phase 1: Dough

**FR-047 No rising time for everyone** (Must, phase 1)
InkBread shall say wherever it shows a rise that time goes with temperature and that a dough is judged by eye. It shall give no rising time of its own.
Acceptance: the words stand on Dough, The rise and every recipe; a test finds no rising time outside a recipe, a chart or a source's sentence.

**FR-048 Salt and dough** (Must, phase 1)
InkBread shall chart from one trial the gas made, kept and lost and the loaf's volume against the salt.
Acceptance: the values equal Tables 2 and 3 of PMC5575641.

**FR-049 Gluten** (Must, phase 1)
InkBread shall show as a schematic how kneading joins gluten.
Acceptance: every sign is in the key on the page.

**FR-050 Yeast** (Must, phase 1)
InkBread shall show yeast under the microscope and the warmth it works at, by the army manual.
Acceptance: the figures are shown in °C and in the manual's °F.

**FR-051 The rise** (Must, phase 1)
InkBread shall chart two doughs of one trial, say that the lines were read off a figure and give the finger test in the manual's words.
Acceptance: the page says that it is no timetable.

**FR-052 Sourdough** (Must, phase 1)
InkBread shall chart the sourness and the bacteria of the rye sourdoughs of four bakeries, each bakery with its own mark.
Acceptance: 18 samples; samples with no pH are left out and counted as not measured.

**FR-053 Strong and weak flour** (Should, phase 1)
InkBread shall chart strength and protein of four classes of flour from one table and say that each has its own scale.
Acceptance: the values equal Table 2 of PMC7404662.

### 3.7 Phase 1: In the oven

**FR-054 Degree by degree** (Must, phase 1)
InkBread shall show on a thermometer from 20 to 240 °C what happens at which heat in dough, crumb, crust and oven, each line with the source that says it; it shall say that the lines are not one baking.
Acceptance: eight lines, each with its source.

**FR-055 Minute by minute** (Must, phase 1)
InkBread shall draw one loaf at six moments to the heights measured, with the heat at one point beneath and say what of the drawing is ours.
Acceptance: heights and heat equal the points read off Figure 4 of PMC12071401; the page says that the point's place in the loaf is not known to us.

**FR-056 Three ways of heat** (Must, phase 1)
InkBread shall show conduction, radiation and convection in a brick oven as a schematic.
Acceptance: each way differs by its line as well as by its hue.

**FR-057 Is it done?** (Must, phase 1)
InkBread shall chart from one trial the minutes until the middle was at 90, 95 and 98 °C at three oven heats, as printed; it shall say that they are no timetable.
Acceptance: the odd value at 240 °C is shown and named.

**FR-058 Crust** (Must, phase 1)
InkBread shall tell of cutting, of browning and of one smell of the crust, with the Food Standards Agency's words on acrylamide.
Acceptance: the molecule equals PubChem's; no advice is given beyond the agency's words.

**FR-059 Going stale** (Must, phase 1)
InkBread shall chart how fast one bread grew firm in four ways of keeping, with the spread; it shall give the Food Standards Agency's words on mould.
Acceptance: no page says how many days a bread keeps.

### 3.8 Phase 1: Workshop and faults

**FR-060 The steps** (Must, phase 1)
InkBread shall show the 17 steps from scales to rack in order, by the army manual, each with a page of its own.
Acceptance: the arrows walk all 17.

**FR-061 Raw flour** (Must, phase 1)
InkBread shall show the authorities' words on raw flour and raw dough on every page where dough is handled. It shall never advise tasting raw dough.
Acceptance: a test finds the words on each step before baking, on each recipe and on the kneading page.

**FR-062 Tools** (Should, phase 1)
InkBread shall show the tools of the bread maker with what each is for.
Acceptance: no maker's name is the subject of a picture.

**FR-063 Recipes** (Must, phase 1)
InkBread shall list the 211 recipes by name, with "Choose" by what raises, how it is cooked and source; it shall name the breads for which no free recipe was found.
Acceptance: the eight missing are named on the page.

**FR-064 A recipe** (Must, phase 1)
InkBread shall show a recipe whole in its source's words, with its source and revision, its weights and the baker's percentages where weights are stated. It shall say that times and heats are the recipe's own.
Acceptance: Focaccia I shows five parts whose percentages agree with its weights.

**FR-065 A recipe with no weights** (Must, phase 1; the failure path of FR-064)
If a recipe states no weights, then InkBread shall show its measures as printed, explain their short forms and say why no percentages are worked out.
Acceptance: the white bread of 1918's book says that its cake of yeast has no stated weight.

**FR-066 Faults, crosswise** (Must, phase 1)
InkBread shall show the 13 faults against 17 sorts of cause, with a mark where the manual names one. It shall say that the sorts are ours.
Acceptance: a test finds each of the 74 causes under a sort; landscape shows the table on two pages so that each row can be tapped.

**FR-067 A fault's page** (Must, phase 1)
InkBread shall show for a fault every cause in the manual's words, each leading to its subject.
Acceptance: "Lack of volume" shows eight.

### 3.9 Phase 1: History

**FR-068 The line of time** (Must, phase 1)
InkBread shall show the 90 moments by region on a line whose paces are marked, say in words that the sources lean to Europe and lead to the pages of the other traditions.
Acceptance: the numbers beside the regions add up to 90.

**FR-069 Bread before farming** (Must, phase 1)
InkBread shall show the crumbs of Shubayqa before the first known sowing, with both of the dates its source gives and say that nobody can say bread began there.
Acceptance: the page shows 14,600 to 11,600 years and 14,500 years.

**FR-070 A moment** (Must, phase 1)
InkBread shall show for a moment its date as exact as the source gives it, its place and its sentences. A patent or a first sale shall never be called an invention's place.
Acceptance: "around" and "before" are kept.

**FR-071 People** (Must, phase 1)
InkBread shall show the 25 people with what each did. A life in slavery is told plainly.
Acceptance: the pages of Joseph Lee and of Eurysaces say it.

### 3.10 Phase 1: Laboratory

**FR-072 The tools** (Must, phase 1)
InkBread shall offer the tools of this section. Each shows its drawing, its settings with their limits and what it will not work out.
Acceptance: every tool page carries the heading "What it will not work out".

**FR-073 A refusal** (Must, phase 1; the failure path of FR-074 to FR-083)
If a setting makes a result impossible, then InkBread shall write "not worked out" in the result's place with the reason in words and offer the settings that would mend it.
Acceptance: a preferment with 400 g of water in a dough of 350 g shows the words and no figure.

**FR-074 Baker's percentages** (Must, phase 1)
InkBread shall work out each part as a share of the flour. It refuses flour of 0 g and cups or spoons.
Acceptance: 500, 350, 10 and 5 g give 100, 70, 2 and 1 %, 865 g in all.

**FR-075 More or fewer loaves** (Must, phase 1)
InkBread shall multiply every weight by one number, from loaves or from the size of a tin in centimetres. It gives no baking time.
Acceptance: 2 loaves to 3 turn 500 g into 750 g.

**FR-076 Preferment** (Must, phase 1)
InkBread shall work out what is left to add once a preferment is taken from the dough.
Acceptance: 100 g at 100 % in 500 g of flour and 350 g of water leaves 450 g and 300 g; 10 % of the flour is preferment.

**FR-077 Feeding a starter** (Must, phase 1)
InkBread shall work out flour and water for a feeding by its ratio and the water of the starter after it. It gives no hours.
Acceptance: 20 g fed 1 : 2 : 2 gives 100 g.

**FR-078 Water's temperature** (Must, phase 1)
InkBread shall work out the water's temperature by the army manual's rule. It refuses water above 35 °C for the part that wets the yeast and water at or below freezing.
Acceptance: dough 26, flour 22, room 21, mixing 6 °C give 29 °C.

**FR-079 Water with a preferment** (Must, phase 1)
InkBread shall work out the same with a preferment and say on the page that this rule is our own and gives a cold or small preferment too much weight.
Acceptance: a preferment of 24 °C beside the values of FR-078 gives 31 °C; the words "This rule is our own" stand on the page.

**FR-080 Weight and loss** (Must, phase 1)
InkBread shall work out what a loaf lost from its weights before and after, the dough needed for loaves of a wanted weight and pieces of equal weight with what is left over.
Acceptance: 900 g to 792 g is 12 %; two loaves of 800 g at 15 % need 1,882 g; 860 g in three gives 286 g each with 2 g over.

**FR-081 Two flours** (Should, phase 1)
InkBread shall work out how much of each of two flours gives a wanted protein. It refuses a protein that is not between the two and figures on two bases.
Acceptance: 12 and 9 % give 11 % at 66.67 and 33.33 %.

**FR-082 Units** (Must, phase 1)
InkBread shall turn grams into ounces and degrees Celsius into Fahrenheit and back. It refuses cups, spoons and cakes of yeast.
Acceptance: 250 g is 8.818 oz; 230 °C is 446 °F.

**FR-083 Planning backwards** (Should, phase 1)
InkBread shall work out when to begin from when the bread is wanted and the lengths the reader sets. It says that its first lengths are an example and no advice. It refuses a beginning that has passed, a circle of steps and an empty length.
Acceptance: steps of 20, 150, 20, 75, 40 and 60 minutes for 07:30 begin at 01:25.

**FR-084 Ice and the warmth of mixing** (Could, phase 1)
InkBread shall work out the ice for a cooler dough by the full balance of heat; from a dough already mixed it shall work out what mixing added.
Acceptance: 100 units of water at 80 °F for 60 °F need 10.4 of ice; a dough of 26 °C from 22, 21 and 29 °C gives 6 °C.

### 3.11 Phase 2: My bread

**FR-085 My bakes** (Must, phase 2)
When the reader keeps a bake, InkBread shall hold its date, formula, flour, warmth, weights, phases as planned and as they went, words by hand and how it came out. The formula stays as it was on that day.
What was not written down says "not written down" and is counted nowhere.
Acceptance: it is there after a restart and after an update; with 360 g of water to 500 g of flour the bake says 72%, still so after its formula is changed.

**FR-086 My starters and flours** (Must, phase 2)
InkBread shall hold the reader's starters with their feedings and flours with the figures on the bag. It sends no reminder, since it does not run in the background.
Heights over 2 hours apart are not joined on the chart.
Acceptance: a feeding worked out in the Laboratory can be kept with one tap and goes to the starter fed last; from 4 cm at the feeding to 9.6 cm at 6 hours it rose 2.4 times.

**FR-087 A copy to keep** (Must, phase 2)
InkBread shall write and read back a copy of all the reader's own entries.
It says that a copy never holds the pages under Notes.
Acceptance: what is read back equals what was written; a copy brought in twice adds nothing the second time.

**FR-088 Cost of a loaf** (Could, phase 2)
InkBread shall work out what a loaf cost from prices the reader has typed; with a price missing it says so and shows no 0.
Acceptance: one price left empty gives "not worked out".

**FR-089 My formulas** (Must, phase 2)
InkBread shall hold the reader's formulas with their baker's percentages, begun empty or from a recipe held here. The reader can change what counts as flour; a starter is a part of its own.
Acceptance: 450 g and 50 g of flour, 365 g of water, 100 g of starter and 10 g of salt give 90, 10, 73, 20 and 2%.

**FR-090 Bakes side by side** (Should, phase 2)
InkBread shall set two or three bakes side by side with their hours on one scale. A phase that was not timed is a question mark whose width means nothing.
Acceptance: three bakes with no cooling written down each show a question mark at their end.

### 3.12 Non-functional requirements

| ID | Requirement | Measured by |
|---|---|---|
| NFR-SPEED-001 | From a tap to the frame handed to AppLoad takes at most 2 seconds on every page; the panel's own redraw is not counted | A timing run on the tablet |
| NFR-START-001 | A page shows within 5 seconds of launch | Stopwatch on the tablet |
| NFR-ACCURATE-001 | Every built-in value equals its source's, digit for digit, unit conversions aside | Making the data again, which must give the same files |
| NFR-ACCURATE-002 | Every result of the laboratory agrees with reference values worked out in two ways apart from the app to 1 part in 1,000,000,000 | The worked cases of the research in the domain's tests |
| NFR-DIGITS-001 | No value shows more digits than its source gives; a result shows at most four | A test over every value shown |
| NFR-COLOUR-001 | Every colour drawn is one of ff0000, ff8000, ffff00, 00ff00, 00ffff, 0000ff and 8000ff, black, white or a grey; photographs keep their own | A test over the theme |
| NFR-COLOUR-002 | Text on a colour is black or white, whichever has the higher WCAG 2 contrast | A test over the theme |
| NFR-COLOUR-003 | The screen is opened in AppLoad's content refresh mode, without which the panel shows green as grey | The shared `qtfb` test |
| NFR-COLOUR-004 | Nothing is told by colour alone: areas differ in pattern, lines in their marks, marks in their shape or a word | Greyscale review of the golden images |
| NFR-LEGIBLE-001 | Sentences, buttons and figures are at least 34 px, the steps of a recipe at least 32 px, labels, notes and credits at least 30 px | A test over the size table |
| NFR-TOUCH-001 | Whatever answers a tap is at least 78 px high | A test over every page's places |
| NFR-NET-001 | Nothing is fetched except an article the reader asks for | A test counting requests |
| NFR-AWAKE-001 | The tablet is kept awake only while an article is being fetched, for at most 30 seconds after it ends | The shared `awake` tests |
| NFR-DATA-001 | Losing power during a save leaves the file as it was before or after it, never part of each | The shared atomic write's test |
| NFR-PRIV-001 | Nothing leaves the tablet but requests for articles and pictures, each naming the app, its version and its public page, with nothing about the reader | A test of the request |
| NFR-LOG-001 | Failures go to a log under `/home`, capped as the other apps' is | The shared runtime's test |

Not claimed: that it holds every bread; that a study's figures are those of the reader's oven. Both are said in About these figures.

### 3.13 External interfaces

- Wikipedia's MediaWiki API and page HTML; Wikimedia Commons by picture name.
- AppLoad's qtfb protocol and the marker's device through the shared module.

### 3.14 Data requirements

- **Breads:** a stable name, other names, kind, what raises, cooks and makes it, countries, place, whether it is next to bread, what is not settled, words with their source and what each leads to. The shape of the wall is a list of our own beside them.
- **Grains, flours, mills, ovens, customs, people, moments:** the same, with how exact a date is.
- **Measurements:** the value as printed, its unit, basis, spread, paper and table; for a curve, how closely it could be read.
- **Recipes:** amounts as printed, weights only where printed, steps, cautions and the revision.
- **Faults:** the manual's words with the paragraph; the sort of cause, which is ours, in a field of its own.
- **Safety:** the words, the body and the day they were read.
- **Photographs:** each with its maker, its page, its licence and what was changed.
- **State kept on the tablet:** bookmarks, notes, the settings of the tools, the pens as last left and articles; from 1.1.0 the reader's own
  entries. They stay until the reader deletes them; no update removes them and there is no storage limit.

## 4. Other requirements

### 4.1 Legal

The app's own code is GPL-3.0. Each source keeps its own terms, which NOTICE.md sets out:

| Source | Terms | Used |
|---|---|---|
| Wikipedia, Wikibooks | CC BY-SA 4.0 | Sentences, recipes and articles, each from a recorded revision |
| Open papers | CC BY, paper by paper | Measurements, curves, sentences |
| The Army Baker, TM 10-410, 1941 | Work of the United States government | Steps, faults, rules of temperature |
| Woman's Institute Library of Cookery, volume 1; a second old cookery book, Project Gutenberg 15464 | Public domain in the United States, as Project Gutenberg says | 70 recipes |
| Food Standards Agency, Health and Safety Executive, legislation.gov.uk | Open Government Licence v3.0 | Raw flour, mould, acrylamide, allergens, flour dust, laws |
| Food and Drug Administration, Centers for Disease Control and Prevention, Code of Federal Regulations | Works of the United States government | Raw dough, standards of flour |
| eAmbrosia | CC BY 4.0 | Protected names |
| FAOSTAT | CC BY 4.0 with terms of FAO's own, accepted for this app (Q-1) | Harvests |
| PubChem | Public | Molecules |
| Wikimedia Commons | Public domain, CC0, CC BY or CC BY-SA, picture by picture | Photographs, each with its maker, its licence and links to both |
| Natural Earth | Public domain | Maps |

A law shown is that of the day it was read; the app says which day. Folic acid in flour is a law for England from 13 December 2026 and is told of England only. The drawing of
Joseph Lee's patent of 1894 may be used, since the patent was granted over 95 years ago; the drawings of later patents may not. InkBread is not connected with any of these bodies, nor with any mill, bakery, shop or brand.

### 4.2 Localisation

English only, in British spelling. A quoted sentence keeps its source's spelling. Names of breads keep their accents.

### 4.3 Risk

A personal reader; FMEA is disproportionate. The main risk is raw flour: FR-061 answers it. The next is an allergen: the app never says that anything is free of one (FR-038). The next is
mouldy bread: FR-059 gives the authority's words. The next is a study's minutes taken for the reader's own oven: FR-047, FR-057. The next is a bread given to the wrong people: FR-029, FR-031 and FR-036.

## Appendix A: Where this differs from the original plan

| Plan | Here | Why |
|---|---|---|
| Breads by crumb, density and keeping | Shown only where a source gives them; not offered for choosing | Our sources seldom state them |
| A country of origin | "Told of in" | A source that tells of a bread somewhere does not prove where it began |
| Similar treatment of every bread | 201 in full, 61 shorter, marked | The facts are not there for the rest |
| Bread's shape as a fact of the data | A list of our own from what the photographs show, said on the page | No source sorts breads so |
| Rising times and a forecast | The water's temperature, charts of one trial, a plan with the reader's own lengths | Time goes with temperature; no source gives one time for all |
| Conversion between flour types of countries | Left out | The scales measure different things |
| Recipes of the app's own, tested | 211 of others, whole, with their source; what is missing is named | No text or recipe is made up here |
| Advice on quality and nutrition | Left out | No page gives advice on health |
| Cost of a loaf in the first run | 1.1.0, from prices the reader types | It belongs with the reader's own flours |
| Starter, bakes and journal in the first run | Notes by hand now; the rest as My bread in 1.1.0 | The reference need not wait for it |
| Themed collections, recently viewed | Bread of the day, the wall, See also | As the other apps |
| Coloured papers and muted browns | Pure colours on white | Muted shades read as grey on this panel |
| Original summaries | Sentences of the sources, unchanged | No text written by AI |
| 40 to 55 drawn pages | 71 | Each tool, each measured chart and each failure has a drawing |

## Appendix B: Open questions

None is open. These were settled before the first page was built:

| ID | Question | Settled |
|---|---|---|
| Q-1 | FAO's own terms bar the use of its figures "for or in conjunction with the promotion of a commercial enterprise". Do they hold for InkBread? | Yes: the harvest figures are shown on those terms |
| Q-2 | 262 breads, with three admitted once their pictures were found; or 259? | 262: the same rule admits them |
| Q-3 | Does a thing with no free photograph stay? | Yes, laid out without a place for one |
| Q-4 | May the drawing of Joseph Lee's patent be shown? | Yes: it is free and shows his own machine |
| Q-5 | Focaccia I has 3.6 % salt, more than most recipes. Is it shown as printed? | Yes: the app does not mend its sources |

## Appendix C: Traceability

| Requirement | The test that fails when it breaks |
|---|---|
| FR-001 | `cmd/screenshot`: `TestTheScreensMatchTheirGoldens`; `application`: `TestTheFrontPage` |
| FR-002 | the golden images of `cmd/screenshot`, each looked at beside its drawing |
| FR-003 | `application`: `TestEverySentenceHasItsSource`; the golden images of `cmd/screenshot`, each looked at beside its drawing |
| FR-004 | `application`: `TestWhatTheNumbersCover`; `tests/fit`: `TestAboutEndsAboveBack` |
| FR-005 | `application`: `TestEveryPageIsThere`, `TestABread` |
| FR-006 | `application/leaves`: `TestBookmarks` and the `ui/atlas/loop` tests, in reMarkablePro-common |
| FR-007 | `application/leaves`: `TestBookmarks`, in reMarkablePro-common |
| FR-008 | the `ui/atlas/loop` tests, in reMarkablePro-common |
| FR-009 | `application`: `TestSettingsStay` |
| FR-010 | `ui/atlas/loop`: `TestTheMenu`, in reMarkablePro-common |
| FR-011 | `cmd/packinkbread`: `TestAGoodListPasses`, `TestEachPartFindsItsFault`, `TestPronunciationIsLeftOut`; `application`: `TestEverySentenceHasItsSource` |
| FR-012 | `application`: `TestArticlesAndNotes`; the `ui/atlas/loop` tests, in reMarkablePro-common |
| FR-013 | `ui/atlas/loop`: `TestArticlesThatDoNotCome`, in reMarkablePro-common |
| FR-014 | `application`: `TestFind`; `tests/fit`: `TestFindFits` |
| FR-015 | `ui/atlas/loop`: `TestAskingForWhatIsNotFound`; `ui/leaf`: `TestWhoAsks`, in reMarkablePro-common; `tests/fit`: `TestFindFits` |
| FR-016 | `application`: `TestArticlesAndNotes`; `ui/atlas/loop`: `TestNotes`, in reMarkablePro-common |
| FR-017 | `ui/writing`: `TestInkThatCannotBeSaved`, in reMarkablePro-common |
| FR-018 | `cmd/packinkbread`: `TestTheFontsHaveEveryLetter`; `application`: `TestEveryPageIsThere` |
| FR-019 | `application`: `TestTheFrontPage` |
| FR-020 | `application`: `TestEveryPageIsThere` |
| FR-021 | `application`: `TestEveryPageIsThere`, `TestNoSuchPage`, `TestABreadLeadsToItsRecipes`; `tests/fit`: `TestEveryPageFits` |
| FR-022 | `application`: `TestTheWall` |
| FR-023 | `application`: `TestTheListOfBreads` |
| FR-024 | `application`: `TestChoosing`, `TestOneBreadLeft`; `domain/breads`: `TestChoosing`; `tests/fit`: `TestChoosingFits` |
| FR-025 | `application`: `TestAChoiceWithNoBread`; `tests/fit`: `TestChoosingFits` |
| FR-026 | `application`: `TestABread`, `TestABreadLeadsToItsRecipes` |
| FR-027 | `application`: `TestShorterAndNextToBread` |
| FR-028 | `application`: `TestShorterAndNextToBread` |
| FR-029 | `application`: `TestWhatIsNotSettled` |
| FR-030 | `application`: `TestSideBySide`, `TestSideBySideWide` |
| FR-031 | `application`: `TestTheMapOfBreads` |
| FR-032 | `application`: `TestACountry`; `tests/fit`: `TestNumbersLieApart` |
| FR-033 | `application`: `TestTraditions` |
| FR-034 | `application`: `TestProtectedNames` |
| FR-035 | `application`: `TestCustoms`; `domain/world`: `TestCustoms` |
| FR-036 | `application`: `TestLavashListedTwice` |
| FR-037 | `application`: `TestTheGrains` |
| FR-038 | `application`: `TestAGrain` |
| FR-039 | `application`: `TestCutOpen` |
| FR-040 | `application`: `TestCutOpen` |
| FR-041 | `application`: `TestTheFlours` |
| FR-042 | `application`: `TestTheHarvest`; `domain/measured`: `TestHarvests` |
| FR-043 | `application`: `TestTheMills` |
| FR-044 | `application`: `TestCutOpen` |
| FR-045 | `application`: `TestTheMills` |
| FR-046 | `application`: `TestTheOvens` |
| FR-047 | `application`: `TestNoRisingTime`, `TestLawAndSafety` |
| FR-048 | `application`: `TestSalt`; `domain/measured`: `TestGas` |
| FR-049 | `application`: `TestGlutenAndYeast` |
| FR-050 | `application`: `TestGlutenAndYeast` |
| FR-051 | `application`: `TestTheRise`; `domain/measured`: `TestCurves` |
| FR-052 | `application`: `TestSourdoughAndStrength` |
| FR-053 | `application`: `TestSourdoughAndStrength` |
| FR-054 | `application`: `TestDegreeByDegree` |
| FR-055 | `application`: `TestInTheOven` |
| FR-056 | `application`: `TestInTheOven`; the golden images of `cmd/screenshot`, each looked at beside its drawing |
| FR-057 | `application`: `TestDoneCrustAndStaling` |
| FR-058 | `application`: `TestDoneCrustAndStaling` |
| FR-059 | `application`: `TestDoneCrustAndStaling` |
| FR-060 | `application`: `TestTheSteps` |
| FR-061 | `application`: `TestLawAndSafety`, `TestRawFlour` |
| FR-062 | `application`: `TestTheTools` |
| FR-063 | `application`: `TestTheRecipes` |
| FR-064 | `application`: `TestARecipe`; `domain/workshop`: `TestRecipes` |
| FR-065 | `application`: `TestARecipe` |
| FR-066 | `application`: `TestTheFaults`; `domain/workshop`: `TestFaults` |
| FR-067 | `application`: `TestAFault` |
| FR-068 | `application`: `TestTheLineOfTime` |
| FR-069 | `application`: `TestMoments` |
| FR-070 | `application`: `TestMoments` |
| FR-071 | `application`: `TestThePeople` |
| FR-072 | `application`: `TestEveryLaboratoryTool` |
| FR-073 | `application`: `TestRefusals` |
| FR-074 | `application`: `TestTheWorkedExamples`; `domain/dough`: `TestShares` |
| FR-075 | `application`: `TestTheWorkedExamples`; `domain/dough`: `TestTimes` |
| FR-076 | `application`: `TestTheWorkedExamples`; `domain/dough`: `TestAPrefermentIsPartOfTheDough` |
| FR-077 | `application`: `TestTheWorkedExamples`; `domain/dough`: `TestFeeding` |
| FR-078 | `application`: `TestTheWorkedExamples`; `domain/dough`: `TestWarmth` |
| FR-079 | `application`: `TestTheWorkedExamples`; `domain/dough`: `TestWarmth` |
| FR-080 | `application`: `TestTheWorkedExamples`; `domain/dough`: `TestLossAndCutting` |
| FR-081 | `application`: `TestTheWorkedExamples`; `domain/dough`: `TestBlend` |
| FR-082 | `application`: `TestTheWorkedExamples`; `domain/dough`: `TestUnits` |
| FR-083 | `application`: `TestTheWorkedExamples`, `TestThePlansDays`; `domain/dough`: `TestAPlanIsCountedBackwards`, `TestTwoStepsAtOnce`, `TestAStepLeftOut`, `TestPlansThatAreRefused` |
| FR-084 | `application`: `TestTheWorkedExamples`; `domain/dough`: `TestIce` |
| FR-085 | `application`: `TestABakeIsWrittenDown`, `TestTheListOfBakes`, `TestABakeKeepsItsFormula`, `TestTheHoursOfABake`; the shared `infrastructure/records`: `TestEntriesAfterARestart` |
| FR-086 | `application`: `TestAStarterIsFed`, `TestAFeedingIsKeptWithOneTap`, `TestHowFarAStarterRose`, `TestAFlourOfOnesOwn`; `domain/rise`: `TestHowFarItRose`, `TestGaps` |
| FR-087 | `application`: `TestACopyOutAndIn` |
| FR-088 | `application`: `TestWhatALoafCost` |
| FR-089 | `application`: `TestAFormulaOfOnesOwn`, `TestWhatCountsAsFlour`, `TestALongFormula`; `domain/dough`: `TestPercents`; `tests/fit`: `TestEveryCopyOfAHeldRecipeFits` |
| FR-090 | `application`: `TestBakesSideBySide`; `domain/dough`: `TestLasted` |
| NFR-SPEED-001 | `tests/speed`, run on the tablet |
| NFR-START-001 | by hand on the tablet |
| NFR-ACCURATE-001 | `cmd/packinkbread` against the sources themselves |
| NFR-ACCURATE-002 | `application`: `TestTheWorkedExamples`; the `domain/dough` tests |
| NFR-DIGITS-001 | `application/leaves`: `TestNumbers`, in reMarkablePro-common |
| NFR-COLOUR-001 | `application`: `TestEveryPageIsThere` |
| NFR-COLOUR-002 | the `ui/theme` tests, in reMarkablePro-common |
| NFR-COLOUR-003 | the `qtfb` tests, in reMarkablePro-common |
| NFR-COLOUR-004 | the golden images of `cmd/screenshot`, each looked at beside its drawing |
| NFR-LEGIBLE-001 | `tests/fit`: `TestEveryPageFits`, `TestTitlesLieClear` |
| NFR-TOUCH-001 | `tests/fit`: `TestEveryPageFits` |
| NFR-NET-001 | the `ui/atlas/loop` tests, in reMarkablePro-common |
| NFR-AWAKE-001 | the `awake` tests, in reMarkablePro-common |
| NFR-DATA-001 | the `statefile` and `notebooks` tests, in reMarkablePro-common |
| NFR-PRIV-001 | `.`: `TestTheAppNamesItselfAndItsPage` |
| NFR-LOG-001 | the `runtime` tests, in reMarkablePro-common |
