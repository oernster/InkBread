// Package rise is how high a starter stood in its jar after one feeding, as the reader wrote it down
// (REQUIREMENTS.md FR-086). What was not written down is a gap: nothing is worked out in its place.
package rise

import (
	"math"
	"slices"
	"strconv"
	"strings"
)

// Mark is a height in centimetres so many minutes after the feeding.
type Mark struct {
	Minute int
	Height float64
}

// Marks are those of one feeding in the order of time.
type Marks []Mark

// How marks are written in an entry: "0 min 4.2 cm, 150 min 5.5 cm".
const (
	between = ", "
	minutes = "min"
	metres  = "cm"
	words   = 4 // of one mark
)

// Read is marks as an entry has them. What is no mark is left out.
func Read(written string) (out Marks) {
	for _, one := range strings.Split(written, between) {
		of := strings.Fields(one)
		if len(of) != words || of[1] != minutes || of[3] != metres {
			continue
		}
		minute, err := strconv.Atoi(of[0])
		height, wrong := strconv.ParseFloat(of[2], 64)
		if err == nil && wrong == nil && minute >= 0 && height > 0 && !math.IsInf(height, 0) {
			out = out.With(Mark{minute, height})
		}
	}
	return out
}

// String is marks as an entry has them.
func (m Marks) String() string {
	of := make([]string, len(m))
	for i, one := range m {
		of[i] = strings.Join([]string{strconv.Itoa(one.Minute), minutes, strconv.FormatFloat(one.Height, 'f', -1, 64), metres}, " ")
	}
	return strings.Join(of, between)
}

// With is the marks with one more, in place of that of the same minute if there is one.
func (m Marks) With(one Mark) Marks {
	out := append(m.Without(one.Minute), one)
	slices.SortFunc(out, func(a, b Mark) int { return a.Minute - b.Minute })
	return out
}

// Without is the marks without that of a minute.
func (m Marks) Without(minute int) Marks {
	return slices.DeleteFunc(slices.Clone(m), func(o Mark) bool { return o.Minute == minute })
}

// Start is the height at the feeding itself; false where it was not written down.
func (m Marks) Start() (float64, bool) {
	if len(m) == 0 || m[0].Minute != 0 {
		return 0, false
	}
	return m[0].Height, true
}

// Highest is the first of the highest marks; false where there is none. The starter may have stood higher
// between two of them.
func (m Marks) Highest() (out Mark, has bool) {
	for _, one := range m {
		if one.Height > out.Height {
			out, has = one, true
		}
	}
	return out, has
}

// Times is how many times its height at the feeding the highest mark is; false without a height at the
// feeding and one after it.
func (m Marks) Times() (float64, bool) {
	start, known := m.Start()
	if !known || len(m) == 1 {
		return 0, false
	}
	top, _ := m.Highest()
	return top.Height / start, true
}

// Gap is a stretch without a mark, from one minute to another.
type Gap struct{ From, To int }

// Gaps are the stretches between two marks that are longer than some minutes.
func (m Marks) Gaps(longer int) (out []Gap) {
	for i := 1; i < len(m); i++ {
		if m[i].Minute-m[i-1].Minute > longer {
			out = append(out, Gap{m[i-1].Minute, m[i].Minute})
		}
	}
	return out
}
