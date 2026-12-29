# What each licence covers

InkBread's own code is © Oliver Ernster, under the GNU General Public License,
version 3: see [LICENSE](LICENSE). The data, words and photographs built into it are
separate works by other people. They keep their own terms; the GPL does not replace them.
None of their authors endorses InkBread.

The files are in `internal/infrastructure/packed/data`.

## Words

`things.json`, `customs.json`, `moments.json` and `people.json` hold whole sentences of Wikipedia's articles, under
[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/).

- **By:** Wikipedia's contributors. The files name each article with the number of the
  revision used; the article's history names who wrote it.
- **Changed here:** marks of reference and pronunciations are left out and loose spaces closed. Nothing else within a sentence is changed.

You may use these files under CC BY-SA 4.0 alone, without the GPL, except for the parts named
below, which keep their own terms.

- **Open papers:** under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/), each named in [SOURCES.md](SOURCES.md).
- **The Army Baker, TM 10-410, 1941:** the steps of `things.json` and all of `faults.json`; a work of the government of the United States.
  The sorts of cause are added here.
- **Patents of the United States:** numbers, titles, dates and names only; the drawing of one of 1894, out of copyright.

The app names the source beside what it gave.

## Recipes

`recipes.json` holds recipes of the Wikibooks Cookbook (CC BY-SA 4.0) and of two cookery books in the public domain in the United
States, by way of Project Gutenberg. Each names its source. The amounts and the steps are as printed; captions of pictures and marks of
layout are left out. `mixes.json` holds the weights they state with shares worked out here.

## Warnings and laws

`warnings.json` holds words of the Food Standards Agency and of the Health and Safety Executive, licensed under the
[Open Government Licence v3.0](https://www.nationalarchives.gov.uk/doc/open-government-licence/version/3/). The words of the U.S. Food and
Drug Administration and of the U.S. Centers for Disease Control and Prevention are works of the government of the United States.

The words of the Bread and Flour Regulations are those legislation.gov.uk gives, under the same licence: contains public sector information
licensed under the Open Government Licence v3.0. The words of the Code of Federal Regulations are a work of the government of the United
States. The law shown is that of the day it was read.

## Protected names

`registered.json` holds names, kinds, dates and countries from eAmbrosia, the European Union's register of geographical indications, under
[CC BY 4.0](https://creativecommons.org/licenses/by/4.0/). The names of the countries are written in English here.

## Harvests

`crops.json` holds figures taken from FAO. FAOSTAT: Production, Crops and livestock products. Licence:
[CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) with
[FAO's terms for its statistical databases](https://www.fao.org/contact-us/terms/db-terms-of-use/en).

- **Changed here:** the rows of twelve crops alone are kept, each with its flag. No figure is changed. FAO does not
  endorse InkBread, its views or its use of the figures.

## Measured figures

`measured.json` holds figures of open papers as they were printed, under CC BY 4.0; the curves were read off the papers' own drawings.
[SOURCES.md](SOURCES.md) names each paper with its address.

## Molecules

The atoms of `molecules.json` stand where PubChem has them.

## Maps

The outlines of the countries are Natural Earth's, in the public domain, as reMarkablePro-common has them: Crimea is drawn as part of Ukraine.

## Photographs

The folder `photographs` holds pictures from Wikimedia Commons and the drawing of one patent, each under its own licence: CC0,
CC BY, CC BY-SA or the public domain. None forbids commercial use or changes.

- **By:** [SOURCES.md](SOURCES.md) names each picture's maker, page and licence; the app
  shows the maker and the licence with the picture.
- **Changed here:** each is made to fit the page.

You may use each under its own licence alone, without the GPL.

InkBread is not connected with any of these bodies, nor with any mill, bakery or brand; it uses no emblem
of theirs.

## Articles

Those a reader opens are Wikipedia's, under CC BY-SA 4.0; each picture has its own
licence, shown with the article. They are fetched, not built in.

## Libraries and fonts

`golang.org/x` libraries are under the BSD 3-Clause licence. The DejaVu fonts are
under [their own](https://github.com/oernster/reMarkablePro-common/blob/main/ui/canvas/fonts/LICENSE-DejaVu.txt),
kept beside them in reMarkablePro-common. A built copy given to anybody else must
have both licences with it.

## Additional permission

Under section 7 of the GNU General Public License, version 3, I give this
additional permission for my own code here and in reMarkablePro-common:

> You may combine this program with the material listed above and convey the
> result, with that material under its own licence rather than under the GPL.
> The GPL still governs the program's own code.

You may leave this permission out of your own copy, as that section says.
