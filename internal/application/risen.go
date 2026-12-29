package application

import (
	"math"
	"slices"
	"strconv"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/record"

	"inkbread/internal/domain/rise"
)

// longestJoined is how many minutes may lie between two marks for the chart to join them; a longer stretch
// is drawn as the gap it is.
const longestJoined = 2 * hour

// risen is how high a starter stood over the hours after a feeding: a dot for each mark, a dashed line that
// only joins neighbours and a hatched gap where nobody looked for longer. A tap on a dot puts it right.
func (b *Book) risen(e record.Entry, marks rise.Marks) leaves.Drawing {
	const (
		dot, joins, edge, room, thick = 17, 4, 2, 1.12, 5
		reach, px, up, down           = 48, 34, 14, 40 // half of the box round a dot that a tap finds
		deep, apart                   = 26, 72         // of the strip of a gap; between two heights that are told
		least                         = 6 * hour
		lead                          = .025 // of the hours, before the first: a dot there stands clear of the figures of the axis
	)
	top, _ := marks.Highest()
	last := max(least, marks[len(marks)-1].Minute)
	every, end := hoursTo(last)
	most, parts := evenly(top.Height * room)
	var ticks []float64
	for m := 0; m <= end; m += every {
		ticks = append(ticks, float64(m))
	}
	axes := leaves.Axes{
		X: [2]float64{-lead * float64(end), float64(end)}, Y: [2]float64{0, most}, XTicks: ticks, YTicks: leaves.Ticks(most, parts), XName: "hours after the feeding", YName: "height in the jar, cm",
		SayX: func(v float64) string { return strconv.FormatFloat(v/hour, 'f', -1, 64) },
	}
	return leaves.Charted(axes, func(c leaves.Chart, r leaves.Room) (out []leaves.Mark) {
		for _, g := range marks.Gaps(longestJoined) {
			from, to := c.At(float64(g.From), 0), c.At(float64(g.To), 0)
			out = append(out, leaves.Box(from[0], from[1]-deep, to[0]-from[0], deep, gapFill, edge))
		}
		if start, known := marks.Start(); known {
			from, to := c.At(0, start), c.At(float64(end), start)
			out = append(out, leaves.Line(from[0], from[1], to[0], to[1], thick, leaves.Blue),
				leaves.Text{Words: "its height at the feeding", X: to[0], Y: to[1] + down, Px: px, Anchor: leaves.End, Halo: true})
		}
		for i := 1; i < len(marks); i++ {
			if marks[i].Minute-marks[i-1].Minute <= longestJoined {
				out = append(out, leaves.Poly{At: [][2]float64{c.At(float64(marks[i-1].Minute), marks[i-1].Height), c.At(float64(marks[i].Minute), marks[i].Height)}, Edge: joins, Dash: [2]float64{16, 12}})
			}
		}
		for i, m := range marks {
			at := c.At(float64(m.Minute), m.Height)
			out = append(out, leaves.Dot(at[0], at[1], leaves.Round, leaves.Red, dot)...)
			from, to := at[0]-reach, at[0]+reach
			if i > 0 {
				from = max(from, (c.At(float64(marks[i-1].Minute), 0)[0]+at[0])/2)
			}
			if i < len(marks)-1 {
				to = min(to, (c.At(float64(marks[i+1].Minute), 0)[0]+at[0])/2)
			}
			out = append(out, leaves.Tap{X: from, Y: at[1] - reach, W: to - from, H: reach + reach, Act: leaves.To(b.mine.Link(markView, e.No, figure(m.Minute)))})
		}
		// The highest is told first; one that would stand on another's figure keeps its dot alone.
		var told []float64
		for _, m := range append(rise.Marks{top}, marks...) {
			at := c.At(float64(m.Minute), m.Height)
			if slices.ContainsFunc(told, func(x float64) bool { return math.Abs(x-at[0]) < apart }) {
				continue
			}
			told = append(told, at[0])
			said := leaves.Text{Words: leaves.Num(m.Height), X: at[0], Y: at[1] - dot - up, Px: px, Looks: leaves.Bold, Anchor: leaves.Middle, Halo: true}
			switch half := r.Width(said.Words, px, leaves.Bold) / 2; {
			case m.Minute == 0: // clear of the axis
				said.X += half + dot
			case at[0]+half > r.W:
				said.X = r.W - half
			}
			out = append(out, said)
		}
		return out
	})
}

// evenly is a scale that holds a height with as little over it as even steps leave: where it ends and in how many
// parts. The scale of the shared charts would end at 15 for a height of 11.
func evenly(height float64) (top float64, parts int) {
	const mostParts, near = 7, 1e-6 // near is how far off a height may be through rounding
	ten := math.Pow(10, math.Floor(math.Log10(height/mostParts)))
	step := ten
	for _, by := range []float64{2, 5, 10} {
		if height > (mostParts+near)*step {
			step = by * ten
		}
	}
	parts = int(math.Ceil(height/step - near))
	return float64(parts) * step, parts
}

// gapFill is where nobody looked.
var gapFill = leaves.Fill{Hue: leaves.White, Pattern: "up"}

// risenKey is the key of that chart, of what stands on it.
func risenKey(marks rise.Marks) leaves.Block {
	const row, px, drop, half, broad, dot, edge = 50, 34, 13, 36, 90, 14, 3
	type entry struct {
		draw  func(y float64) []leaves.Mark
		words string
	}
	of := []entry{{func(y float64) []leaves.Mark { return leaves.Dot(half, y, leaves.Round, leaves.Red, dot) }, "a height you wrote down"}}
	gaps := len(marks.Gaps(longestJoined))
	if len(marks)-1 > gaps {
		of = append(of, entry{func(y float64) []leaves.Mark {
			return []leaves.Mark{leaves.Poly{At: [][2]float64{{0, y}, {2 * half, y}}, Edge: 4, Dash: [2]float64{16, 12}}}
		}, "only joins two of them: not measured"})
	}
	if gaps > 0 {
		of = append(of, entry{func(y float64) []leaves.Mark { return []leaves.Mark{leaves.Box(0, y-13, 2*half, 26, gapFill, edge)} }, "a gap: nothing written down for more than " + lasting(longestJoined)})
	}
	return leaves.Draw{Low: row * len(of), Most: row * len(of), What: func(r leaves.Room) (out []leaves.Mark) {
		for i, k := range of {
			y := row * (float64(i) + .5)
			out = append(append(out, k.draw(y)...), text(k.words, broad, y+drop, px, leaves.Start, leaves.Plain, r.W-broad))
		}
		return out
	}}
}
