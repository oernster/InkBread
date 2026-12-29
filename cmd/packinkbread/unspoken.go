package main

import (
	"context"
	"slices"
	"strings"

	"remarkablepro-common/infrastructure/sources"
)

// unspoken reads articles as the app quotes them: beside an article as it stands is the same with no bracket that holds
// a pronunciation or another script. A sentence stands that is in either.
type unspoken struct{ sources.Pages }

// Page answers sources.Pages.
func (u unspoken) Page(ctx context.Context, revision int64) (sources.Page, error) {
	p, err := u.Pages.Page(ctx, revision)
	p.Plain += "\n" + bare(p.Plain)
	return p, err
}

// scripts are the signs of pronunciation and the letters of scripts other than ours, each from one to another.
var scripts = [][2]rune{{0x250, 0x1DFF}, {0x2C00, 0xA71F}, {0xAB30, 0xFAFF}, {0xFB1D, 0xFEFF}}

// spoken says that a bracket tells how a name is said or written elsewhere.
func spoken(group string) bool {
	return strings.Contains(group, "romanized") || strings.Contains(group, "pronounced") || strings.ContainsFunc(group, func(r rune) bool {
		return slices.ContainsFunc(scripts, func(s [2]rune) bool { return r >= s[0] && r <= s[1] })
	})
}

// bare is some words without each outermost bracket of that kind; one that is never closed keeps its words.
func bare(plain string) string {
	var out strings.Builder
	depth, from := 0, 0
	for i, r := range plain {
		if r == '(' {
			if depth == 0 {
				from = i
			}
			depth++
		}
		if depth == 0 {
			out.WriteRune(r)
			continue
		}
		if r == ')' {
			depth--
			if group := plain[from : i+1]; depth == 0 && !spoken(group) {
				out.WriteString(group)
			}
		}
	}
	if depth > 0 {
		out.WriteString(plain[from:])
	}
	return out.String()
}
