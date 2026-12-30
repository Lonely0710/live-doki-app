package avatar

import (
	"image/color"
	"math"
	"sort"

	"livedoki/internal/domain"
)

// OKLab distances are scaled by 100, as in the palette comparison.
type lab struct{ l, a, b float64 }

func toLab(c color.RGBA) lab {
	linear := func(v uint8) float64 {
		x := float64(v) / 255
		if x <= 0.04045 {
			return x / 12.92
		}
		return math.Pow((x+.055)/1.055, 2.4)
	}
	r, g, b := linear(c.R), linear(c.G), linear(c.B)
	l := math.Cbrt(.4122214708*r + .5363325363*g + .0514459929*b)
	m := math.Cbrt(.2119034982*r + .6806995451*g + .1073969566*b)
	s := math.Cbrt(.0883024619*r + .2817188376*g + .6299787005*b)
	return lab{
		.2104542553*l + .793617785*m - .0040720468*s,
		1.9779984951*l - 2.428592205*m + .4505937099*s,
		.0259040371*l + .7827717662*m - .808675766*s,
	}
}

func (v lab) distance(w lab) float64 {
	l, a, b := v.l-w.l, v.a-w.a, v.b-w.b
	return 100 * math.Sqrt(l*l+a*a+b*b)
}

// Prefer removing the closest collisions. Count each pair just once.
func clash(a, b lab) float64 {
	gap := 5.5 - math.Round(a.distance(b)*100)/100
	if gap <= 0 {
		return 0
	}
	return gap * gap
}

type pigment struct {
	color color.RGBA
	lab   lab
	cost  float64
}

type colorChoice struct {
	id      string
	options [4]pigment
}

// Palette resolves automatic colors together. Cached photos from removed
// artists and unfollowed demo placeholders must not shift the live palette.
func (s *Store) Palette(artists []domain.Artist) map[string]color.RGBA {
	photos := s.Snapshot()
	resolved := make(map[string]color.RGBA, len(artists))
	var ids []string
	primary := make(map[string]lab)
	for _, ar := range artists {
		id := ArtistID(ar)
		av := photos[id]
		c := av.ThemeColor(ar.Name)
		if manual, ok := parseHex(ar.Color); ok {
			c = manual
			av.Manual = true
			photos[id] = av
		}
		resolved[id] = c
		if !ar.Followed && av.Image == nil {
			continue
		}
		if _, seen := primary[id]; !seen {
			ids = append(ids, id)
		}
		primary[id] = toLab(c)
	}
	sort.Strings(ids)
	var fixed []lab
	var choices []colorChoice
	for _, id := range ids {
		av := photos[id]
		main := primary[id]
		eligible := false
		if !av.Manual && av.RelativeScore > .08 {
			for _, other := range ids {
				if id != other && clash(main, primary[other]) > 0 {
					eligible = true
					break
				}
			}
		}
		if !eligible {
			fixed = append(fixed, main)
			continue
		}
		row := colorChoice{id: id}
		row.options[0] = pigment{color: resolved[id], lab: main}
		for i, scale := range []float64{1, .92, .84} {
			channel := func(v uint8) uint8 { return uint8(math.Round(float64(v) * scale)) }
			v := av.Alternate
			c := color.RGBA{channel(v.R), channel(v.G), channel(v.B), 255}
			row.options[i+1] = pigment{c, toLab(c), .18 + .22*(1-av.RelativeScore) + 2*(1-scale)}
		}
		choices = append(choices, row)
	}
	for i := range choices {
		for j := range choices[i].options {
			p := &choices[i].options[j]
			for _, locked := range fixed {
				p.cost += clash(p.lab, locked)
			}
		}
	}
	for i, j := range selectColors(choices) {
		resolved[choices[i].id] = choices[i].options[j].color
	}
	return resolved
}

// Start with a bounded local search. For small sets, use its cost as an
// upper bound to prune a complete search. Large libraries stay polynomial.
func selectColors(rows []colorChoice) []int {
	n := len(rows)
	selected := make([]int, n)
	cost := func(i, j, end int) float64 {
		p := rows[i].options[j]
		v := p.cost
		for k, other := range selected[:end] {
			if k != i {
				v += clash(p.lab, rows[k].options[other].lab)
			}
		}
		return v
	}
	for round := 0; round < 8; round++ {
		changed := false
		for i, r := range rows {
			prev := selected[i]
			minCost := cost(i, prev, n)
			for j := range r.options {
				if v := cost(i, j, n); v < minCost {
					selected[i], minCost = j, v
				}
			}
			changed = changed || prev != selected[i]
		}
		if !changed {
			break
		}
	}
	if n > 9 {
		return selected
	}
	best := make([]int, n)
	copy(best, selected)
	var limit float64
	for i, j := range selected {
		limit += cost(i, j, i)
	}
	var search func(int, float64)
	search = func(i int, sum float64) {
		if sum >= limit {
			return
		}
		if i == n {
			limit = sum
			copy(best, selected)
			return
		}
		for j := range rows[i].options {
			selected[i] = j
			search(i+1, sum+cost(i, j, i))
		}
	}
	search(0, 0)
	return best
}
