//go:build windows

package main

import (
	"fmt"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var icons = map[string][]string{
	"packet":   {"1111111", "1000001", "1011101", "1010101", "1011101", "1000001", "1111111"},
	"signal":   {"0000001", "0000001", "0001001", "0001001", "0101001", "0101001", "1111111"},
	"port":     {"1111111", "1000001", "1011101", "1011101", "1000001", "1100011", "1111111"},
	"shield":   {"1111111", "1000001", "1001001", "1011101", "0111110", "0011100", "0001000"},
	"yarn":     {"0011100", "0111010", "1101111", "1011101", "1110111", "0111110", "0011100"},
	"bolt":     {"0001100", "0011000", "0110000", "1111110", "0001100", "0011000", "0110000"},
	"skull":    {"0111110", "1111111", "1011101", "1111111", "0111110", "0101010", "0111110"},
	"bed":      {"1000000", "1011100", "1111111", "1111111", "1000001", "1000001"},
	"heart":    {"0110110", "1111111", "1111111", "0111110", "0011100", "0001000"},
	"star":     {"0001000", "0011100", "1111111", "0111110", "0011100", "0110110", "0100010"},
	"moon":     {"0011100", "0110000", "1100000", "1100000", "1100010", "0111110", "0011100"},
	"gem":      {"0111110", "1101011", "1111111", "0111110", "0011100", "0001000"},
	"drop":     {"0001000", "0011100", "0011100", "0111110", "1111111", "1111111", "0111110"},
	"fish":     {"0000010", "0110110", "1111110", "1011111", "1111110", "0110110", "0000010"},
	"spark":    {"0001000", "0001000", "0011100", "1111111", "0011100", "0001000", "0001000"},
	"plus":     {"0011100", "0011100", "1111111", "1111111", "1111111", "0011100", "0011100"},
	"coin":     {"0011100", "0101010", "1101011", "1101011", "1101011", "0101010", "0011100"},
	"terminal": {"1111111", "1000001", "1101001", "1010001", "1100111", "1000001", "1111111"},
	"game":     {"0111110", "1100011", "1010101", "1110011", "1101011", "1000001"},
	"bag":      {"0011100", "0010100", "0111110", "1100011", "1111111", "1111111", "0111110"},
	"book":     {"1110111", "1010101", "1010101", "1010101", "1010101", "1111111"},
	"crown":    {"1001001", "1101011", "1111111", "0111110", "0111110"},
	"scarf":    {"1111111", "1111111", "0011100", "0011100", "0011100", "0010100"},
	"tree":     {"0001000", "0011100", "0111110", "0011100", "0111110", "1111111", "0001000"},
	"house":    {"0001000", "0011100", "0111110", "1111111", "0110110", "0110110", "0111110"},
}

func pixelIcon(dc uintptr, name string, x, y, k int, c uint32) {
	for yy, r := range icons[name] {
		for xx, v := range r {
			if v == '1' {
				fill(dc, x+xx*k, y+yy*k, k, k, c)
			}
		}
	}
}
func (a *App) addLine(s string) {
	a.scroll = 0
	a.lines = append(a.lines, s)
	if len(a.lines) > 80 {
		a.lines = a.lines[len(a.lines)-80:]
	}
}
func (a *App) setTab(t int) {
	if a.game != nil && t != 1 {
		a.game = nil
		a.input = ""
		a.addLine("Game cancelled.")
	}
	a.tab = t
	a.help = false
	if t != 0 {
		a.expanded = false
		a.wifiView = false
	}
}
func (a *App) historyMove(d int) {
	a.histIndex += d
	if a.histIndex < 0 {
		a.histIndex = 0
	}
	if a.histIndex >= len(a.history) {
		a.histIndex = len(a.history)
		a.input = ""
	} else {
		a.input = a.history[a.histIndex]
	}
}
func (a *App) paste() {
	op, _, _ := u("OpenClipboard").Call(a.hwnd)
	if op == 0 {
		return
	}
	defer u("CloseClipboard").Call()
	h, _, _ := u("GetClipboardData").Call(13)
	if h == 0 {
		return
	}
	p, _, _ := kernel.NewProc("GlobalLock").Call(h)
	if p == 0 {
		return
	}
	defer kernel.NewProc("GlobalUnlock").Call(h)
	size, _, _ := kernel.NewProc("GlobalSize").Call(h)
	n := int(size / 2)
	if n > 4096 {
		n = 4096
	}
	if n == 0 {
		return
	}
	s := syscall.UTF16ToString(unsafe.Slice((*uint16)(unsafe.Pointer(p)), n))
	for _, r := range s {
		if len(a.input) >= 64 {
			break
		}
		if r >= 32 && r <= 126 {
			a.input += string(r)
		}
	}
}
func (a *App) submit() {
	raw := strings.TrimSpace(a.input)
	a.input = ""
	if raw == "" {
		return
	}
	if a.game != nil && a.game.kind == "typing" {
		n := time.Now()
		if normalize(raw) == "stop" {
			a.game = nil
			a.say("Game cancelled.", "")
			return
		}
		if normalize(raw) == "skip" {
			a.game.skipCLI(n)
		} else {
			a.game.typeAnswer(raw, n)
		}
		if a.game.done(n) {
			a.finishGame()
		}
		return
	}
	a.history = append(a.history, raw)
	if len(a.history) > 60 {
		a.history = a.history[1:]
	}
	a.histIndex = len(a.history)
	a.addLine(a.pet.Prompt() + " " + raw)
	a.anim = "thinking"
	a.animUntil = time.Now().Add(500 * time.Millisecond)
	c := parseCommand(raw)
	switch c.Kind {
	case "network":
		a.setTab(0)
		if c.Arg == "show wifi" || c.Arg == "wifi scan" || c.Arg == "wifi inspect" || c.Arg == "wifi status" {
			a.wifiView = true
			a.expanded = false
		}
		if c.Arg == "diagnose" || c.Arg == "show faults" || c.Arg == "show running-config" {
			a.expanded = true
			a.wifiView = false
		}
		before := a.pet.DeviceIndex()
		resolved := a.pet.Resolved
		for _, line := range a.pet.NetworkCommand(c.Arg) {
			a.addLine(line)
			a.status = line
			a.statusUntil = time.Now().Add(5 * time.Second)
		}
		if a.pet.Resolved > resolved {
			a.anim = "win"
			a.animUntil = time.Now().Add(4 * time.Second)
		}
		a.checkEvolution(before)
		a.save()
	case "care":
		a.setTab(0)
		a.act(c.Arg)
	case "sleep", "wake":
		a.setTab(0)
		if (c.Kind == "sleep") == a.pet.Sleeping {
			a.say("Bagir is already "+map[bool]string{true: "in standby.", false: "online."}[a.pet.Sleeping], "")
		} else {
			a.act("sleep")
		}
	case "help":
		a.setTab(0)
		a.help = true
	case "home":
		a.setTab(0)
		a.expanded = false
		a.wifiView = false
	case "status":
		a.setTab(0)
		a.addLine(fmt.Sprintf("LV %d | %s", a.pet.Level(), a.pet.Stage()))
		a.addLine(fmt.Sprintf("Traffic %d | Signal %d | FW %d", int(a.pet.Hunger), a.pet.WiFiQuality(a.pet.Channel), int(a.pet.Health)))
		if d, ok := a.pet.NextDevice(); ok {
			a.addLine(fmt.Sprintf("Next: %s (%d XP left)", d.Name, d.XP-a.pet.XP))
		} else {
			a.addLine("Maximum evolution reached.")
		}
	case "play":
		a.setTab(1)
		if c.Arg != "" {
			a.startGame(c.Arg)
		}
	case "shop":
		a.shopCategory = 0
		a.shopPage = 0
		a.setTab(2)
	case "furniture":
		a.shopCategory = 1
		a.shopPage = 0
		a.setTab(2)
	case "use":
		a.useFurniture(c.Arg)
	case "equip":
		for _, it := range Items {
			if it.ID == c.Arg {
				for j, cat := range shopCategories {
					if shopDetails[it.ID].Category == cat {
						a.shopCategory = j
						a.shopPage = 0
					}
				}
				break
			}
		}
		a.setTab(2)
		a.say(a.pet.Equip(c.Arg), "")
		a.save()
	case "mission":
		a.setTab(0)
		a.pet.RefreshMission(time.Now())
		r, g, c := a.pet.MissionProgress()
		a.addLine(fmt.Sprintf("Daily: fixes %d/3 | games %d/2", r, g))
		a.addLine(fmt.Sprintf("Care %d/5 | claim when complete", c))
	case "claim":
		a.setTab(0)
		before := a.pet.DeviceIndex()
		a.say(a.pet.ClaimMission(time.Now()), "win")
		a.checkEvolution(before)
		a.save()
	case "lab":
		a.setTab(0)
		a.say("Lab gear is always active. Type shop.", "thinking")
	case "face":
		a.pet.Expression = ""
		a.setTab(0)
		a.say("Stock face restored.", "pet")
		a.save()
	case "levels":
		a.setTab(4)
	case "log":
		a.setTab(3)
	case "clear":
		a.lines = nil
		a.scroll = 0
		a.setTab(0)
	case "stop":
		if a.game != nil {
			a.game = nil
			a.say("Game cancelled.", "")
		} else {
			a.addLine("No active game.")
		}
	default:
		a.setTab(0)
		a.addLine("Unknown command. Type help.")
	}
}
func (a *App) consoleRows(dc uintptr, x, y, w, count int) {
	rows := []string{}
	for _, s := range a.lines {
		rows = append(rows, wrapConsole(s, 44)...)
	}
	a.scroll = min(a.scroll, max(0, len(rows)-count))
	end := max(0, len(rows)-a.scroll)
	start := max(0, end-count)
	for i, s := range rows[start:end] {
		c := ink
		if strings.HasPrefix(s, "Bagir#") || strings.HasPrefix(s, "B(") || strings.HasPrefix(s, "> ") {
			c = mint
		}
		if strings.HasPrefix(s, "%") || strings.Contains(s, "timed out") {
			c = gold
		}
		if strings.HasPrefix(s, "RESOLVED") {
			c = mint
		}
		label(dc, x, y+i*15, w, 15, s, "mono", c, 0)
	}
}
func (a *App) expandedConsole(dc uintptr) {
	card(dc, 12, 48, 336, 294)
	label(dc, 22, 52, 220, 22, "Incident console", "bold", ink, 0)
	a.button(dc, 260, 53, 77, 22, "Lab view", "", mint, true, func() { a.expanded = false; a.scroll = 0 })
	label(dc, 22, 76, 316, 17, a.pet.IncidentName(), "mono", gold, 0)
	label(dc, 22, 94, 316, 16, a.pet.IncidentStage(), "small", muted, 0)
	rounded(dc, 18, 113, 324, 220, 9, 0x0d1724)
	a.consoleRows(dc, 24, 116, 312, 14)
}
func (a *App) shell(dc uintptr) {
	card(dc, 12, 380, 336, 94)
	if a.help {
		rows := []string{"diagnose / hint / show ip route", "show ip interface brief / show hosts", "send / flush / repair / standby / boot", "play subnet / play typing / shop / mission", "wifi scan / wifi set 1|6|11 / wifi auto"}
		for i, s := range rows {
			label(dc, 20, 384+i*17, 320, 17, s, "mono", ink, 0)
		}
		return
	}
	if a.wifiView {
		label(dc, 21, 384, 318, 16, "RF WORKSPACE / use CLI to switch", "tiny", muted, 0)
		a.consoleRows(dc, 20, 402, 320, 4)
		return
	}
	if a.expanded {
		label(dc, 21, 384, 318, 16, "NETWORK WORKSPACE", "tiny", muted, 0)
		a.button(dc, 20, 405, 101, 28, "Diagnose", "", mint, true, func() {
			for _, s := range a.pet.NetworkCommand("diagnose") {
				a.addLine(s)
			}
		})
		a.button(dc, 129, 405, 101, 28, "Hint", "", purple, true, func() {
			for _, s := range a.pet.NetworkCommand("hint") {
				a.addLine(s)
			}
		})
		a.button(dc, 238, 405, 101, 28, "Lab view", "", mint, true, func() { a.expanded = false; a.scroll = 0 })
		label(dc, 21, 438, 318, 28, "Scroll console for history · type commands below", "tiny", muted, 0)
		return
	}
	label(dc, 21, 382, 240, 16, "Console", "tiny", muted, 0)
	a.button(dc, 264, 382, 75, 18, "Expand", "", mint, true, func() { a.expanded = true; a.wifiView = false; a.scroll = 0 })
	a.consoleRows(dc, 20, 402, 320, 4)
}
func (a *App) prompt(dc uintptr) {
	rounded(dc, 12, 482, 336, 31, 10, 0x518b79)
	rounded(dc, 13, 483, 334, 29, 9, 0x111d2a)
	prompt := a.pet.Prompt()
	if a.game != nil && a.game.kind == "typing" {
		prompt = ">"
	}
	pw := min(112, len(prompt)*7+10)
	label(dc, 20, 482, pw, 31, prompt, "mono", mint, 0)
	visible := a.input
	capacity := (318 - pw) / 7
	if len(visible) > capacity {
		visible = visible[len(visible)-capacity:]
	}
	if time.Now().UnixMilli()%1000 < 550 {
		visible += "_"
	}
	label(dc, 20+pw, 482, 320-pw, 31, visible, "mono", ink, 0)
	s := "TAB complete  |  UP/DOWN history  |  ENTER run"
	if a.game != nil && a.game.kind == "typing" {
		s = "CLI SPRINT | ENTER submit | ESC cancel"
	} else if c := completion(a.input); c != "" {
		s = "TAB  >  " + c
	} else if a.pet.Incident != nil {
		s = "Type diagnose for details | hint for help"
	}
	label(dc, 13, 515, 334, 18, s, "tiny", muted, 0)
}
func (a *App) logPanel(dc uintptr) {
	card(dc, 12, 380, 336, 94)
	label(dc, 20, 384, 320, 18, fmt.Sprintf("LV %d  |  XP %d  |  Visits %d", a.pet.Level(), a.pet.XP, a.pet.Days), "mono", mint, 0)
	label(dc, 20, 402, 320, 18, fmt.Sprintf("Care %d | Games %d | Fixed %d", a.pet.Actions, a.pet.Games, a.pet.Resolved), "mono", muted, 0)
	for i, s := range a.pet.Events {
		if i >= 3 {
			break
		}
		label(dc, 20, 420+i*16, 320, 16, s, "small", ink, 0)
	}
}

func (a *App) evolutionScene(dc uintptr) {
	card(dc, 12, 62, 336, 280)
	label(dc, 21, 67, 318, 19, "DEVICE EVOLUTION / XP REQUIRED", "mono", mint, 0)
	current := a.pet.DeviceIndex()
	for j, d := range Devices {
		y := 89 + j*19
		c := muted
		state := "LOCK"
		if j < current {
			state = "DONE"
			c = mint
		}
		if j == current {
			state = "LIVE"
			c = gold
			fill(dc, 17, y, 326, 18, 0x354139)
		}
		lv := fmt.Sprintf("%02d", d.Level)
		if d.Sub > 0 {
			lv = fmt.Sprintf("6.%d", d.Sub)
		}
		label(dc, 22, y, 38, 18, lv, "mono", c, 0)
		label(dc, 64, y, 177, 18, d.Name, "mono", c, 0)
		label(dc, 242, y, 45, 18, fmt.Sprint(d.XP), "mono", c, 2)
		label(dc, 291, y, 45, 18, state, "tiny", c, 2)
	}
}
func (a *App) levelPanel(dc uintptr) {
	card(dc, 12, 380, 336, 94)
	label(dc, 20, 384, 320, 19, fmt.Sprintf("CURRENT: %s", a.pet.Stage()), "mono", gold, 0)
	if d, ok := a.pet.NextDevice(); ok {
		label(dc, 20, 405, 320, 19, "NEXT: "+d.Name, "mono", mint, 0)
		label(dc, 20, 425, 320, 19, fmt.Sprintf("%d XP to next upgrade | %d total XP", d.XP-a.pet.XP, a.pet.XP), "mono", ink, 0)
	} else {
		label(dc, 20, 405, 320, 19, "MAX LEVEL / CORE ONLINE", "mono", mint, 0)
	}
	label(dc, 20, 451, 320, 17, "Automatic evolution | play to earn XP", "tiny", muted, 0)
}
