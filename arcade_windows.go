//go:build windows

package main

import (
	"fmt"
	"time"
)

var gameIcons = []string{"packet", "port", "signal", "star", "bolt", "shield"}
var gameColors = []uint32{pink, purple, mint, gold, 0x80c9f4, 0xf39c80}

func (a *App) arcade(dc uintptr) {
	q := a.game
	if q == nil {
		for i, it := range []struct {
			kind, name, icon, sub string
			c                     uint32
		}{{"catch", "PACKET RUSH", "packet", fmt.Sprintf("Best %d", a.pet.Best), gold}, {"memory", "BOOT SEQUENCE", "port", fmt.Sprintf("Best %d", a.pet.MemoryBest), purple}, {"hunt", "ROUTE MATCH", "signal", fmt.Sprintf("Best %d", a.pet.HuntBest), mint}, {"dodge", "FIREWALL DASH", "bolt", fmt.Sprintf("Best %d", a.pet.DodgeBest), pink}, {"subnet", "SUBNET LAB", "signal", fmt.Sprintf("Best %d", a.pet.SubnetBest), mint}, {"typing", "CLI SPRINT", "terminal", fmt.Sprintf("Best %d", a.pet.TypingBest), gold}} {
			x := 12 + i%2*170
			y := 378 + i/2*32
			item := it
			card(dc, x, y, 166, 30)
			pixelIcon(dc, it.icon, x+9, y+8, 2, it.c)
			label(dc, x+32, y+1, 130, 15, it.name, "mono", it.c, 0)
			label(dc, x+32, y+15, 130, 14, it.sub, "tiny", muted, 0)
			a.hits = append(a.hits, hit{x, y, 166, 30, func() { a.startGame(item.kind) }})
		}
		return
	}
	card(dc, 12, 378, 336, 96)
	if q.kind == "subnet" || q.kind == "typing" {
		name, desc := "SUBNET LAB", "Choose 1-4 or click an answer."
		if q.kind == "typing" {
			name, desc = "CLI SPRINT", "Type the command exactly, then Enter."
		}
		label(dc, 21, 382, 318, 20, name, "bold", mint, 0)
		label(dc, 21, 402, 318, 18, desc, "small", ink, 0)
		label(dc, 21, 422, 318, 18, q.feedback, "mono", gold, 0)
		if q.kind == "typing" {
			label(dc, 21, 443, 240, 20, fmt.Sprintf("Errors/skips: %d | type skip", q.mistakes), "tiny", muted, 0)
		} else {
			label(dc, 21, 443, 240, 20, "3 lives | 60 seconds | streak bonus", "tiny", muted, 0)
		}
		a.button(dc, 266, 444, 73, 24, "STOP", "", pink, true, func() { a.game = nil; a.input = ""; a.say("Game cancelled.", "") })
		return
	}
	name, desc := "PACKET RUSH", "Forward packets fast. Misses cost links."
	switch q.kind {
	case "memory":
		name, desc = "BOOT SEQUENCE", "Watch, then repeat. Wrong? Retry a round."
	case "hunt":
		name, desc = "ROUTE MATCH", "Match the route icon. Build streaks."
	case "dodge":
		name, desc = "FIREWALL DASH", "Avoid threats; collect valid packets."
	}
	label(dc, 21, 382, 318, 20, name, "bold", mint, 0)
	label(dc, 21, 404, 318, 18, desc, "small", ink, 0)
	label(dc, 21, 424, 318, 18, "Click icons or press number keys.", "small", muted, 0)
	if q.kind == "dodge" {
		label(dc, 21, 442, 220, 18, "Arrow keys also move Bagir.", "tiny", muted, 0)
	}
	a.button(dc, 266, 444, 73, 24, "STOP", "", pink, true, func() { a.game = nil; a.say("Game cancelled.", "") })
}
func (a *App) gameScene(dc uintptr) {
	q := a.game
	n := time.Now()
	card(dc, 12, 62, 336, 170)
	fill(dc, 17, 67, 326, 160, 0x14192b)
	sec := max(0, int(q.deadline.Sub(n).Seconds())+1)
	label(dc, 23, 69, 170, 18, fmt.Sprintf("SCORE %03d  /  %02ds", q.score, sec), "mono", ink, 0)
	if q.kind == "typing" {
		label(dc, 214, 69, 115, 18, fmt.Sprintf("ERRORS %d", q.mistakes), "mono", pink, 2)
	} else {
		for i := 0; i < 3; i++ {
			c := uint32(0x484057)
			if i < q.lives {
				c = pink
			}
			pixelIcon(dc, "heart", 276+i*20, 72, 2, c)
		}
	}
	if q.kind == "subnet" {
		label(dc, 23, 88, 310, 20, fmt.Sprintf("%s/%d", q.subnet.IP, q.subnet.Prefix), "bold", mint, 0)
		label(dc, 23, 108, 310, 18, q.subnet.Task+"?", "mono", gold, 0)
		for i, v := range q.subnet.Options {
			x := 22 + i%2*160
			y := 131 + i/2*43
			ii := i
			card(dc, x, y, 155, 39)
			pixelIcon(dc, "port", x+7, y+13, 1, purple)
			label(dc, x+20, y+1, 130, 37, fmt.Sprintf("%d. %s", i+1, v), "mono", ink, 0)
			a.hits = append(a.hits, hit{x, y, 155, 39, func() { a.gameHit(ii) }})
		}
		return
	}
	if q.kind == "typing" {
		pixelIcon(dc, "terminal", 24, 98, 3, mint)
		label(dc, 53, 95, 280, 24, q.cli.Vendor, "bold", purple, 0)
		label(dc, 23, 123, 310, 19, q.cli.Task, "small", ink, 0)
		fill(dc, 22, 148, 316, 36, 0x20283b)
		frame(dc, 22, 148, 316, 36, edge)
		label(dc, 29, 148, 302, 36, q.cli.Text, "mono", mint, 0)
		label(dc, 23, 187, 310, 20, fmt.Sprintf("COMMAND %02d  |  STREAK x%d", q.trainingRound+1, q.combo), "mono", gold, 0)
		label(dc, 23, 207, 310, 17, "Use the command prompt below.", "tiny", muted, 0)
		return
	}
	if q.kind == "dodge" {
		a.dodgeScene(dc, q, n)
		return
	}
	if q.kind == "memory" {
		a.memoryScene(dc, q, n)
		return
	}
	count, cols := 9, 3
	if q.kind == "hunt" {
		count, cols = 6, 3
	}
	rows := count / cols
	cw := 102
	ch := 36
	if rows == 2 {
		ch = 46
	}
	top := 111
	if q.kind == "hunt" {
		label(dc, 23, 87, 218, 20, fmt.Sprintf("MATCH ROUTE  /  COMBO %d", q.combo), "mono", muted, 0)
		pixelIcon(dc, gameIcons[q.runeTarget], 297, 87, 2, gameColors[q.runeTarget])
	} else {
		label(dc, 23, 88, 310, 18, fmt.Sprintf("STREAK x%d   |   5 hits = bonus", q.combo), "mono", gold, 0)
	}
	for i := 0; i < count; i++ {
		x := 22 + i%cols*106
		y := top + i/cols*ch
		ii := i
		c := uint32(0x4b5067)
		shape := "packet"
		if q.kind == "hunt" {
			r := q.runes[i]
			shape = gameIcons[r]
			c = gameColors[r]
		} else if i == q.target {
			c = gold
		}
		fill(dc, x, y, cw, ch-4, 0x20283b)
		frame(dc, x, y, cw, ch-4, c)
		if i == q.lastHit && n.Before(q.flash) {
			frame(dc, x+2, y+2, cw-4, ch-8, mint)
		}
		pixelIcon(dc, shape, x+43, y+(ch-18)/2, 2, c)
		label(dc, x+5, y+3, 20, 14, fmt.Sprint(i+1), "tiny", muted, 0)
		a.hits = append(a.hits, hit{x, y, cw, ch - 4, func() { a.gameHit(ii) }})
	}
}
func (a *App) memoryScene(dc uintptr, q *Game, n time.Time) {
	active := -1
	instruction := fmt.Sprintf("ROUND %d  |  %d / %d", q.level, q.input, len(q.seq))
	if n.Before(q.showUntil) {
		instruction = "WATCH THE SEQUENCE"
		elapsed := time.Duration(len(q.seq))*650*time.Millisecond - q.showUntil.Sub(n)
		if elapsed >= 0 {
			j := int(elapsed / (650 * time.Millisecond))
			if j < len(q.seq) && elapsed%(650*time.Millisecond) < 470*time.Millisecond {
				active = q.seq[j]
			}
		}
	}
	label(dc, 23, 88, 310, 19, instruction, "mono", purple, 0)
	for i := 0; i < 4; i++ {
		x := 23 + i*79
		ii := i
		c := gameColors[i]
		if n.Before(q.showUntil) && i != active {
			c = 0x4c4962
		}
		fill(dc, x, 115, 74, 91, 0x25263d)
		frame(dc, x, 115, 74, 91, c)
		if i == active || (q.lastHit == i && n.Before(q.flash)) {
			fill(dc, x+3, 118, 68, 85, 0x3e4057)
			frame(dc, x+2, 117, 70, 87, c)
		}
		pixelIcon(dc, gameIcons[i], x+23, 139, 4, c)
		label(dc, x, 178, 74, 20, fmt.Sprint(i+1), "mono", c, 1)
		a.hits = append(a.hits, hit{x, 115, 74, 91, func() { a.gameHit(ii) }})
	}
}
func (a *App) dodgeScene(dc uintptr, q *Game, n time.Time) {
	label(dc, 23, 89, 310, 18, fmt.Sprintf("WAVE %d   |   GOLD +2  SAFE +1", q.level), "mono", gold, 0)
	for i := 0; i < 5; i++ {
		x := 23 + i*63
		ii := i
		fill(dc, x, 110, 58, 111, 0x25263b)
		c := edge
		if i == q.hazard {
			c = pink
			fill(dc, x+2, 112, 54, 107, 0x492c40)
			progress := 1 - q.hazardAt.Sub(n).Seconds()/.85
			yy := 113 + int(max(0., min(1., progress))*76)
			pixelIcon(dc, "skull", x+20, yy, 3, pink)
		}
		if i == q.reward {
			pixelIcon(dc, "packet", x+22, 181, 2, gold)
		}
		if i == q.pos {
			c = mint
			a.drawCat(dc, x+29, 212, "sit", 1, n.UnixMilli(), false)
		}
		frame(dc, x, 110, 58, 111, c)
		label(dc, x+3, 112, 15, 15, fmt.Sprint(i+1), "tiny", muted, 0)
		a.hits = append(a.hits, hit{x, 110, 58, 111, func() { a.gameHit(ii) }})
	}
}
func (a *App) store(dc uintptr) {
	if a.furniturePage {
		for i, it := range Items[6:] {
			x := 12 + i*113
			id := it.ID
			c := purple
			sub := fmt.Sprintf("%d coins", it.Price)
			if a.pet.Owned[id] {
				c = mint
				sub = "Placed"
			}
			card(dc, x, 380, 108, 64)
			pixelIcon(dc, []string{"house", "moon", "star"}[i], x+43, 386, 3, c)
			label(dc, x, 410, 108, 17, []string{"patch", "cables", "ups"}[i], "mono", c, 1)
			label(dc, x, 427, 108, 15, sub, "tiny", muted, 1)
			a.hits = append(a.hits, hit{x, 380, 108, 64, func() { a.say(a.pet.Equip(id), ""); a.save() }})
		}
		a.button(dc, 12, 448, 336, 24, "BACK TO LAB THEMES / LEDs", "", muted, true, func() { a.furniturePage = false })
		return
	}
	names := []string{"house", "moon", "tree", "heart", "scarf", "crown"}
	for i, it := range Items[:6] {
		x := 12 + i%3*113
		y := 378 + i/3*34
		id := it.ID
		c := purple
		sub := fmt.Sprintf("%dc", it.Price)
		if a.pet.Owned[id] {
			sub = "Owned"
		}
		if a.pet.Room == id || a.pet.Accessory == id {
			c = mint
			sub = "Equipped"
		}
		card(dc, x, y, 108, 32)
		pixelIcon(dc, names[i], x+5, y+9, 2, c)
		label(dc, x+24, y+1, 81, 15, []string{"access", "neon", "core", "stock", "red LED", "gold LED"}[i], "mono", c, 0)
		label(dc, x+24, y+16, 81, 13, sub, "tiny", muted, 0)
		a.hits = append(a.hits, hit{x, y, 108, 32, func() { a.say(a.pet.Equip(id), ""); a.save() }})
	}
	a.button(dc, 12, 448, 336, 24, "LAB EQUIPMENT  >", "", mint, true, func() { a.furniturePage = true })
}
