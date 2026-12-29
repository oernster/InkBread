// Command packinkbread holds the data built into the app to its published sources (REQUIREMENTS.md, NFR-ACCURATE-001) and makes the
// photographs. The lists it reads are the ones built in, in internal/infrastructure/packed/data: it changes
// none of them and says what is wrong. Every answer is kept in build/sources, so a second run asks for nothing:
//
//	go run ./cmd/packinkbread
//	go run ./cmd/packinkbread -only photographs
//	go run ./cmd/packinkbread -kept
package main

import (
	"regexp"
	"strings"

	"remarkablepro-common/infrastructure/compendium"
	"remarkablepro-common/infrastructure/sources"
	"remarkablepro-common/ui/canvas"

	"inkbread/internal/application"
	"inkbread/internal/infrastructure/packed"
)

// agent is how the command names itself to the sites it asks.
const agent = "InkBread-research/0.1 (https://paperdev.ink/)"

var heads = sources.Heads{
	Photographs: "# Sources of what is built in\n\n`cmd/packinkbread` writes this file from the data built into InkBread, so the two always agree.\n[NOTICE.md](NOTICE.md) says what each licence covers.\n\n## Photographs and pictures\n\nEach is made to fit the page and is otherwise unchanged; one marked \"cropped\" shows a part of the picture alone.\n\n| What | Picture | Maker | Licence |\n|---|---|---|---|\n",
	Articles:    "\n## Articles of Wikipedia\n\nQuoted sentences, each held to the revision named.\n\n",
	Pages:       "\n## Books, papers, tables and other pages\n\n| Source | Terms |\n|---|---|\n",
	Foot:        "\nThe harvests are those of FAO, FAOSTAT, Production: Crops and livestock products, CC BY 4.0. The outlines of the countries are those of Natural Earth, public domain.\n",
}

// kept is an address that names a page by another in which its words stand whole.
type kept struct {
	named *regexp.Regexp
	at    string
}

// elsewhere is where the words of an address are: those of a book of Project Gutenberg in its plain text, those of a
// scan at the Internet Archive in the text read from it and those of a paper in what its publisher hands to machines, as
// are those of a law.
var elsewhere = []kept{
	{regexp.MustCompile(`^(https://www\.legislation\.gov\.uk/uksi/1998/141)$`), "${1}/data.xml"},
	{regexp.MustCompile(`^https://www\.ecfr\.gov/current/title-21/part-(\d+)$`), "https://www.ecfr.gov/api/versioner/v1/full/2026-12-23/title-21.xml?part=${1}"},
	{regexp.MustCompile(`^https://www\.gutenberg\.org/ebooks/(\d+)$`), "https://www.gutenberg.org/cache/epub/${1}/pg${1}.txt"},
	{regexp.MustCompile(`^https://archive\.org/details/([^/]+).*$`), "https://archive.org/download/${1}/${1}_djvu.txt"},
	{regexp.MustCompile(`^https://europepmc\.org/article/PMC/(PMC\d+)$`), "https://www.ebi.ac.uk/europepmc/webservices/rest/${1}/fullTextXML"},
}

func at(address string) (string, error) {
	for _, k := range elsewhere {
		if k.named.MatchString(address) {
			return k.named.ReplaceAllString(address, k.at), nil
		}
	}
	return address, nil
}

// misread says that the text at an address was read from a scan by a machine.
func misread(address string) bool { return strings.HasPrefix(address, "https://archive.org/") }

// quoted is what of the app is in the words of others.
func quoted(h application.Held) compendium.Quoted {
	return compendium.Quoted{
		Of: h.Almanac, Also: packed.Figures(h), Heads: heads, Within: compendium.Photographs,
	}
}

func parts(h application.Held, by sources.Holding) []sources.Part {
	by.Wiki = unspoken{by.Wiki}
	return quoted(h).Parts(by, sources.Reading{At: at, Misread: misread}, canvas.Whole)
}

func main() {
	sources.Command(agent, func(by sources.Holding) ([]sources.Part, error) {
		h, err := packed.Load()
		if err != nil {
			return nil, err
		}
		return parts(h, by), nil
	})
}
