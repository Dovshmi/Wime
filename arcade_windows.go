//go:build windows

package main

import (
	"fmt"
	"time"
)

var gameIcons = []string{"packet", "port", "signal", "star", "bolt", "shield"}
var gameColors = []uint32{pink, purple, mint, gold, 0x80c9f4, 0xf39c80}

func (a *App) arcadeHub(dc uintptr) {
	card(dc, 12, 48, 336, 294)
	label(dc, 22, 53, 315, 27, "Arcade", "head", ink, 0)
	label(dc, 22, 80, 315, 17, "Earn coins and XP. Beat your best scores.", "small", muted, 0)
	games := []struct {
		kind, name, icon string
		best             int
		c                uint32
	}{{"switching", "Switching Lab", "port", a.pet.ccnaBest("switching"), gold}, {"services", "IP Services", "packet", a.pet.ccnaBest("services"), purple}, {"routing", "Routing Lab", "signal", a.pet.ccnaBest("routing"), mint}, {"security", "Security Lab", "shield", a.pet.ccnaBest("security"), pink}, {"subnet", "Subnet Lab", "signal", a.pet.SubnetBest, 0x80c9f4}, {"typing", "CLI Sprint", "terminal", a.pet.TypingBest, mint}, {"packet", "Packet Journey", "packet", a.pet.ccnaBest("packet"), mint}, {"acl", "Firewall Defender", "shield", a.pet.ccnaBest("acl"), pink}, {"cable", "Cable Master", "port", a.pet.ccnaBest("cable"), gold}, {"vlan", "VLAN Builder", "signal", a.pet.ccnaBest("vlan"), purple}, {"exam", "CLI Exam", "terminal", a.pet.ccnaBest("exam"), mint}}
	pages := (len(games) + 5) / 6
	a.arcadePage = min(max(a.arcadePage, 0), pages-1)
	a.button(dc, 270, 53, 65, 23, fmt.Sprintf("%d/%d >", a.arcadePage+1, pages), "", mint, true, func() { a.arcadePage = (a.arcadePage + 1) % pages })
	for i, it := range games[a.arcadePage*6 : min(len(games), a.arcadePage*6+6)] {
		x, y := 20+i%2*164, 103+i/2*77
		item := it
		rounded(dc, x, y, 156, 70, 12, 0x243548)
		rounded(dc, x+8, y+8, 32, 32, 10, 0x142433)
		pixelIcon(dc, item.icon, x+14, y+14, 3, item.c)
		label(dc, x+47, y+8, 103, 25, item.name, "small", ink, 0)
		label(dc, x+9, y+44, 137, 19, fmt.Sprintf("Best %d    Play >", item.best), "tiny", item.c, 0)
		a.hits = append(a.hits, hit{x, y, 156, 70, func() { a.startGame(item.kind) }})
	}
}
func (a *App) arcade(dc uintptr) {
	q := a.game
	if q == nil {
		card(dc, 12, 380, 336, 94)
		label(dc, 22, 388, 312, 23, "Choose your challenge", "bold", ink, 0)
		label(dc, 22, 415, 312, 18, "11 networking games | bests | rewards", "small", muted, 0)
		label(dc, 22, 439, 312, 19, "Use the tiles above or type play subnet", "tiny", mint, 0)
		return
	}

	card(dc, 12, 378, 336, 96)
	if isCCNA(q.kind) {
		label(dc, 21, 382, 318, 20, ccnaName(q.kind), "bold", mint, 0)
		for i, l := range wrapConsole(q.feedback, 48) {
			if i < 3 {
				label(dc, 21, 405+i*15, 315, 15, l, "small", ink, 0)
			}
		}
		if q.feedback == "" {
			label(dc, 21, 405, 315, 20, "Choose 1-4. Explanations follow each answer.", "small", muted, 0)
		}
		a.button(dc, 266, 444, 73, 24, "STOP", "", pink, true, func() { a.game = nil; a.say("Game cancelled.", "") })
		return
	}
	if q.kind == "subnet" || isTyping(q.kind) {
		name, desc := "SUBNET LAB", "Choose 1-4 or click an answer."
		if isTyping(q.kind) {
			name, desc = "CLI SPRINT", "Type the command exactly, then Enter."
			if q.kind == "exam" {
				name, desc = "CLI EXAM", "Recall the command. Type skip for answer."
			}
		}
		label(dc, 21, 382, 318, 20, name, "bold", mint, 0)
		label(dc, 21, 402, 318, 18, desc, "small", ink, 0)
		label(dc, 21, 422, 318, 18, q.feedback, "mono", gold, 0)
		if isTyping(q.kind) {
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
	h := 170
	if isCCNA(q.kind) {
		h = 221
	}
	card(dc, 12, 62, 336, h)
	rounded(dc, 17, 67, 326, h-10, 10, 0x14192b)
	sec := max(0, int(q.deadline.Sub(n).Seconds())+1)
	label(dc, 23, 69, 170, 18, fmt.Sprintf("SCORE %03d  /  %02ds", q.score, sec), "mono", ink, 0)
	if isTyping(q.kind) {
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
	if isCCNA(q.kind) {
		a.ccnaScene(dc, q)
		return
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
	if isTyping(q.kind) {
		pixelIcon(dc, "terminal", 24, 98, 3, mint)
		label(dc, 53, 95, 280, 24, q.cli.Vendor, "bold", purple, 0)
		label(dc, 23, 123, 310, 19, q.cli.Task, "small", ink, 0)
		fill(dc, 22, 148, 316, 36, 0x20283b)
		frame(dc, 22, 148, 316, 36, edge)
		if q.kind == "exam" {
			label(dc, 29, 148, 302, 36, "Recall the command from memory.", "small", gold, 0)
		} else {
			label(dc, 29, 148, 302, 36, q.cli.Text, "mono", mint, 0)
		}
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

func (a *App) ccnaScene(dc uintptr, q *Game) {
	label(dc, 23, 87, 310, 17, q.ccnaProgress()+" | "+ccnaName(q.kind), "tiny", mint, 0)
	rounded(dc, 22, 105, 316, 24, 6, 0x243548)
	pixelIcon(dc, "port", 27, 112, 1, purple)
	label(dc, 40, 105, 292, 24, q.ccna.Diagram, "tiny", gold, 1)
	for i, l := range wrapConsole(q.ccna.Prompt, 48) {
		if i < 2 {
			label(dc, 23, 130+i*15, 310, 15, l, "small", ink, 0)
		}
	}
	for i, v := range q.ccna.Choices {
		x := 22
		y := 162 + i*27
		w, h := 316, 25
		if q.kind == "packet" || q.kind == "cable" || q.kind == "vlan" || q.kind == "acl" {
			x = 22 + i%2*160
			y = 162 + i/2*52
			w, h = 156, 47
		}
		ii := i
		c := uint32(0x243548)
		tc := ink
		if q.ccnaAnswer >= 0 {
			if i == q.ccna.Correct {
				c = 0x285349
				tc = mint
			} else if i == q.ccnaAnswer {
				c = 0x553144
				tc = pink
			}
		}
		rounded(dc, x, y, w, h, 6, c)
		if w < 316 {
			pixelIcon(dc, "port", x+8, y+6, 1, tc)
			for j, l := range wrapConsole(v, 20) {
				if j < 2 {
					label(dc, x+7, y+17+j*13, w-14, 13, l, "tiny", tc, 0)
				}
			}
		} else {
			label(dc, x+9, y, 302, 25, fmt.Sprintf("%d. %s", i+1, v), "small", tc, 0)
		}
		if q.ccnaAnswer < 0 {
			a.hits = append(a.hits, hit{x, y, w, h, func() { a.gameHit(ii) }})
		}
	}
}
