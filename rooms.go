package main

import (
	"errors"
	"github.com/akruglikov/m40-local/internal/robot"
)

type Preview struct {
	Native         bool
	Rects          [][4]int
	Covered, Total int
}

// Compute from the current raster, never trust the browser's preview for dispatch.
func (p *Plan) preview(ids []int) (Preview, error) {
	if !p.Usable {
		return Preview{}, invalidEdit
	}
	return p.roomLayout(ids)
}

// A local layout can be inspected before verification. Only preview and
// cleanRooms may use it to prepare a command for a usable map.
func (p *Plan) roomLayout(ids []int) (Preview, error) {
	v := Preview{Native: true}
	var selected [256]bool
	if len(ids) == 0 {
		return v, invalidEdit
	}
	for _, id := range ids {
		if id < 1 || id > 63 || selected[id] || p.Rooms[id] == "" {
			return v, invalidEdit
		}
		selected[id] = true
	}
	w, h := p.Width, p.Height
	for i, r := range p.grid {
		if selected[r] {
			v.Total++
		}
		if selected[r] != selected[p.original[i]] {
			v.Native = false
		}
	}
	if v.Total == 0 {
		return v, invalidEdit
	}
	if v.Native {
		v.Covered = v.Total
		return v, nil
	}
	// Maximal rectangles from a histogram of free runs. The integral image
	// scores actual selected floor, so empty margins never improve coverage.
	stride := w + 1
	sums := make([]int, stride*(h+1))
	blocked := make([]bool, len(p.grid))
	for i, r := range p.grid {
		j := i + i/w + stride + 1
		sums[j] = sums[j-1] + sums[j-stride] - sums[j-stride-1]
		if selected[r] {
			sums[j]++
		} else if r != 0 {
			blocked[i] = true
		}
	}
	minimum := max(2, (500+p.step-1)/p.step)
	type bar struct{ x, height int }
	stack := make([]bar, 0, w)
	for len(v.Rects) < 5 && v.Covered < v.Total {
		heights := make([]int, w+1)
		best, area := 0, 0
		var rect [4]int
		for y := 1; y <= h; y++ {
			stack = stack[:0]
			for x := 0; x <= w; x++ {
				if x < w {
					if blocked[(y-1)*w+x] {
						heights[x] = 0
					} else {
						heights[x]++
					}
				}
				left := x
				for len(stack) > 0 && stack[len(stack)-1].height > heights[x] {
					b := stack[len(stack)-1]
					stack = stack[:len(stack)-1]
					left = b.x
					if x-left < minimum || b.height < minimum {
						continue
					}
					top := y - b.height
					n := sums[y*stride+x] - sums[y*stride+left] - sums[top*stride+x] + sums[top*stride+left]
					a := (x - left) * b.height
					if n > best || n == best && a < area {
						best = n
						area = a
						rect = [4]int{left, top, x, y}
					}
				}
				if heights[x] > 0 && (len(stack) == 0 || stack[len(stack)-1].height < heights[x]) {
					stack = append(stack, bar{left, heights[x]})
				}
			}
		}
		if best == 0 {
			break
		}
		v.Covered += best
		v.Rects = append(v.Rects, rect)
		for y := rect[1]; y < rect[3]; y++ {
			for x := rect[0]; x < rect[2]; x++ {
				blocked[y*w+x] = true
			}
		}
	}
	if v.Covered == 0 {
		return v, errors.New("Нет подходящих зон шириной от 50 см. Уточните границы.")
	}
	return v, nil
}
func (p *Plan) cleanRooms(d robot.Device, s robot.State, ids []int, allowPartial bool) error {
	v, err := p.preview(ids)
	if err != nil {
		return err
	}
	if v.Native {
		return robot.Rooms(d, s, ids)
	}
	if !allowPartial && v.Covered < v.Total {
		return errors.New("Зоны покрывают только часть комнаты. Проверьте план.")
	}
	var areas [][5]int
	for _, rect := range v.Rects {
		z, e := p.area(rect, 1)
		if e != nil {
			return e
		}
		areas = append(areas, z)
	}
	return robot.Act(d, s, "areas", 0, areas)
}
