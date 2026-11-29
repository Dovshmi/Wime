//go:build windows

package main

import "fmt"

func meterColor(n int) uint32 {
	if n < 30 {
		return 0xff8e9e
	}
	if n < 65 {
		return gold
	}
	return mint
}
func (a *App) stats(dc uintptr) {
	p := &a.pet
	card(dc, 12, 289, 336, 53)
	vals := []struct {
		name, icon string
		value      int
	}{{"Traffic", "packet", int(p.Hunger)}, {"Power", "bolt", int(p.Energy)}, {"Cache OK", "shield", int(p.Clean)}, {"Wi-Fi", "signal", p.WiFiQuality(p.Channel)}}
	for i, v := range vals {
		x := 17 + i*82
		c := meterColor(v.value)
		rounded(dc, x, 292, 79, 30, 6, 0x223144)
		pixelIcon(dc, v.icon, x+5, 296, 1, c)
		label(dc, x+16, 292, 61, 14, v.name, "tiny", ink, 0)
		label(dc, x+5, 306, 30, 14, fmt.Sprintf("%d%%", v.value), "tiny", c, 0)
		rounded(dc, x+36, 311, 38, 5, 3, 0x101b29)
		if v.value > 0 {
			rounded(dc, x+36, 311, max(2, 38*v.value/100), 5, 3, c)
		}
	}
	if a.tab == 0 {
		a.hits = append(a.hits, hit{263, 292, 79, 30, func() {
			a.wifiView = !a.wifiView
			a.expanded = false
			a.scroll = 0
			for _, s := range p.NetworkCommand("wifi scan") {
				a.addLine(s)
			}
		}})
	}
	// A separate health + XP strip. No ambiguous per-channel numbers on home.
	for i := 0; i < 10; i++ {
		c := uint32(0x455368)
		if i < p.Hearts() {
			c = pink
		}
		pixelIcon(dc, "heart", 19+i*9, 329, 1, c)
	}
	label(dc, 111, 323, 31, 18, fmt.Sprintf("%d/10", p.Hearts()), "tiny", ink, 0)
	label(dc, 145, 323, 43, 18, fmt.Sprintf("CH %d", p.Channel), "tiny", meterColor(p.WiFiQuality(p.Channel)), 1)
	n, t := p.Progress()
	s := fmt.Sprintf("XP %d/%d", n, t)
	if _, ok := p.NextDevice(); !ok {
		s = "MAX LV"
	}
	label(dc, 195, 323, 75, 18, s, "tiny", muted, 0)
	rounded(dc, 271, 329, 67, 6, 3, 0x101b29)
	if n > 0 && t > 0 {
		rounded(dc, 271, 329, max(2, 67*n/t), 6, 3, mint)
	}
}
func (a *App) wifiScene(dc uintptr) {
	p := &a.pet
	card(dc, 12, 48, 336, 235)
	label(dc, 24, 55, 224, 25, "Wi-Fi spectrum", "head", ink, 0)
	a.button(dc, 265, 55, 71, 23, "Lab view", "", mint, true, func() { a.wifiView = false })
	q := p.WiFiQuality(p.Channel)
	label(dc, 24, 85, 312, 19, fmt.Sprintf("2.4 GHz  /  Active CH %d  /  %d%% link", p.Channel, q), "small", meterColor(q), 0)
	label(dc, 24, 105, 312, 17, p.WiFiSource(), "small", muted, 0)
	if !p.wifiAvailable() {
		label(dc, 24, 147, 312, 48, "RADIO OFFLINE - restore power / boot", "bold", gold, 1)
		return
	}
	for i, ch := range wifiChannels {
		r := p.WiFiReading(ch)
		x := 23 + i*106
		c := meterColor(r.Quality)
		rounded(dc, x, 130, 101, 101, 10, 0x243548)
		if ch == p.Channel {
			rounded(dc, x, 130, 101, 101, 10, 0x427567)
			rounded(dc, x+1, 131, 99, 99, 9, 0x223b42)
		}
		s := fmt.Sprintf("CH %d", ch)
		if ch == p.Channel {
			s += "  ACTIVE"
		}
		label(dc, x+5, 133, 91, 16, s, "tiny", ink, 1)
		label(dc, x+5, 149, 91, 28, fmt.Sprintf("%d%%", r.Quality), "head", c, 1)
		label(dc, x+8, 179, 85, 14, "LINK QUALITY", "tiny", muted, 0)
		rounded(dc, x+8, 194, 85, 5, 3, 0x101b29)
		if r.Quality > 0 {
			rounded(dc, x+8, 194, max(2, 85*r.Quality/100), 5, 3, c)
		}
		label(dc, x+8, 201, 85, 14, fmt.Sprintf("Noise %d%%", r.Noise), "tiny", gold, 0)
		rounded(dc, x+8, 218, 85, 4, 3, 0x101b29)
		if r.Noise > 0 {
			rounded(dc, x+8, 218, max(2, 85*r.Noise/100), 4, 3, gold)
		}
	}
	msg := "Target: 65% link or higher. Lower noise is better."
	if p.Owned["analyzer"] {
		b := p.BestWiFi()
		if b.Quality >= minWiFiQuality {
			msg = fmt.Sprintf("RF analyzer recommends channel %d.", b.Channel)
		} else {
			msg = "No usable channel. Check antenna."
		}
	}
	label(dc, 24, 235, 312, 17, msg, "tiny", muted, 0)
	label(dc, 24, 255, 312, 18, "CLI: wifi set 1 | 6 | 11   /   wifi scan", "small", mint, 1)
}

// Spectrum is a small bottom-panel instrument; the animated lab remains visible.
func (a *App) inlineWiFi(dc uintptr) {
	p := &a.pet
	label(dc, 21, 383, 240, 16, "Wi-Fi scan / "+p.WiFiSource(), "tiny", muted, 0)
	a.button(dc, 264, 382, 75, 18, "Console", "", mint, true, func() { a.wifiView = false })
	for i, ch := range wifiChannels {
		r := p.WiFiReading(ch)
		x := 20 + i*107
		c := meterColor(r.Quality)
		bgc := uint32(0x243548)
		if ch == p.Channel {
			bgc = 0x285349
		}
		rounded(dc, x, 403, 102, 58, 7, bgc)
		label(dc, x+5, 405, 92, 16, fmt.Sprintf("CH %d  %d%%", ch, r.Quality), "bold", c, 0)
		rounded(dc, x+6, 424, 90, 5, 3, 0x101b29)
		if r.Quality > 0 {
			rounded(dc, x+6, 424, max(2, r.Quality*90/100), 5, 3, c)
		}
		label(dc, x+5, 431, 92, 16, fmt.Sprintf("Noise %d%%", r.Noise), "tiny", muted, 0)
		if p.Owned["analyzer"] && ch == p.BestWiFi().Channel && r.Quality >= minWiFiQuality {
			label(dc, x+5, 445, 92, 13, "Recommended", "tiny", mint, 0)
		} else if ch == p.Channel {
			label(dc, x+5, 445, 92, 13, "ACTIVE", "tiny", mint, 0)
		}
	}
}
