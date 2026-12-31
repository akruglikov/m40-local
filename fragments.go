package main

import "errors"

// Gallery images are cumulative. Keep the newest measurements and only use
// older, corroborated observations to suggest missing areas in the preview.
func (o *observer) fromGallery(dir string) (Assembly, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.snap.Stream.Active {
		return Assembly{}, errBusy
	}
	var t tile
	var anchor framePosition
	var votes []byte
	count := 0
	for _, item := range o.gallery.list() {
		f := o.gallery.frame(dir, item.ID)
		p := f.Position
		if p.Map <= 0 || p.Step <= 0 || p.Step > 500 {
			continue
		}
		if count > 0 && (p.Map != anchor.Map || p.Step != t.step || (p.Top-anchor.Top)%p.Step != 0 || (p.Left-anchor.Left)%p.Step != 0) {
			continue
		}
		im := frameRaster(f.Image)
		if im == nil {
			continue
		}
		w, h := im.Rect.Dx(), im.Rect.Dy()
		if w > 2000 || h > 2000 {
			continue
		}
		if count == 0 {
			anchor = p
			t = tile{w, h, p.Left, p.Top - h*p.Step, p.Step, make([]byte, w*h)}
			votes = make([]byte, w*h)
		}
		// Expand outwards for older crops without adding their pixel
		// values as if they were deltas.
		blank := tile{w, h, p.Left, p.Top - h*p.Step, p.Step, make([]byte, w*h)}
		seen := t
		seen.grid = votes
		if !t.add(blank) {
			continue
		}
		seen.add(blank)
		votes = seen.grid
		dx, dy := (p.Left-t.left)/p.Step, (t.bottom+t.h*t.step-p.Top)/p.Step
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				value := im.Pix[y*im.Stride+x]
				if value != 1 && value != 2 {
					continue
				}
				i := (t.h-1-y-dy)*t.w + x + dx
				if count == 0 {
					t.grid[i] = value
				} else if t.grid[i] == 0 {
					// One earlier observation is useful even if only two
					// snapshots exist. Never mark it as a measured wall.
					votes[i]++
				}
			}
		}
		count++
	}
	if count < 2 {
		return Assembly{}, errors.New("Недостаточно совместимых снимков. Можно запустить новый объезд.")
	}
	added := 0
	for i, v := range votes {
		if v >= 2 || v == 1 && count == 2 {
			t.grid[i] = 3
			added++
		}
	}
	if !o.saveMosaic(dir, t, 1, added, count) {
		return Assembly{}, errors.New("Не удалось сохранить сборку. Проверьте снимки и место на диске.")
	}
	return o.mosaic.Assembly, nil
}
