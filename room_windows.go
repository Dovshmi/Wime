//go:build windows

package main

import (
	"fmt"
	"math"
	"time"
)

func (a *App) useFurniture(id string) { a.setTab(0); a.say("Lab diagnostic: "+id, "pet") }
func (a *App) scene(dc uintptr) {
	n := time.Now()
	ms := n.UnixMilli()
	d := a.pet.Device()
	p := &a.pet
	card(dc, 12, 48, 336, 235)
	wall := uint32(0x192737)
	accent := uint32(0x35495b)
	switch p.Room {
	case "forest":
		wall, accent = 0x18352f, 0x34594b
	case "void":
		wall, accent = 0x2b2040, 0x524063
	case "ice":
		wall, accent = 0x173244, 0x41697e
	case "sunset":
		wall, accent = 0x392b32, 0x69504c
	}
	// Soft atmospheric wall, restrained accent marks instead of an overwhelming grid.
	rounded(dc, 17, 53, 326, 225, 12, wall)
	for j := 0; j < 11; j++ {
		fill(dc, 22, 79+j*13, 316, 1, blend(wall, accent, 16))
	}
	for j := 0; j < 5; j++ {
		fill(dc, 78+j*53, 77, 1, 140, blend(wall, accent, 20))
	}
	rounded(dc, 23, 58, 314, 21, 10, 0x101c29)
	label(dc, 31, 58, 224, 21, d.Name, "bold", ink, 0)
	lv := fmt.Sprintf("LV %02d", d.Level)
	if d.Sub > 0 {
		lv = fmt.Sprintf("LV 6.%d", d.Sub)
	}
	rounded(dc, 266, 60, 65, 17, 8, 0x26463e)
	label(dc, 266, 60, 65, 17, lv, "tiny", mint, 1)
	fault := ""
	if p.Incident != nil {
		fault = p.Incident.Kind
	}
	on := !p.Sleeping && fault != "power"
	// Back wall: a tall rack, patch panel, monitor and animated cooling unit.
	rounded(dc, 23, 88, 53, 139, 10, accent)
	rounded(dc, 25, 90, 49, 135, 8, 0x101923)
	for i := 0; i < 7; i++ {
		y := 94 + i*18
		rounded(dc, 28, y, 43, 14, 5, 0x36495a)
		fill(dc, 31, y+3, 19, 2, 0x65798b)
		for j := 0; j < 3; j++ {
			c := uint32(0x344657)
			if on && (ms/150+int64(i+j))%5 != 0 {
				c = mint
			}
			fill(dc, 53+j*5, y+7, 3, 3, c)
		}
	}
	fill(dc, 87, 87, 82, 12, 0x253645)
	label(dc, 88, 86, 79, 13, "UPLINK", "tiny", muted, 1)
	if p.Owned["shelf"] {
		for i := 0; i < 10; i++ {
			fill(dc, 89+i*8, 101, 6, 6, 0x637b8d)
			fill(dc, 90+i*8, 102, 4, 4, 0x101a26)
		}
	}
	rounded(dc, 265, 87, 71, 63, 10, accent)
	rounded(dc, 267, 89, 67, 59, 8, 0x0c1621)
	label(dc, 266, 89, 69, 14, "LIVE TRAFFIC", "tiny", muted, 1)
	for i := 0; i < 8; i++ {
		h := int(6 + 13*(1+math.Sin(float64(ms)/390+float64(i)*1.3)))
		if !on || fault == "sfp" || fault == "ping" || fault == "admin" {
			h = 2
		}
		fill(dc, 270+i*8, 143-h, 5, h, mint)
	}
	// Optional equipment appears in dedicated locations, not over the face.
	if p.Owned["monitor"] {
		fill(dc, 177, 87, 78, 42, 0x111b25)
		frame(dc, 177, 87, 78, 42, accent)
		label(dc, 180, 88, 72, 13, "NOC ONLINE", "tiny", mint, 1)
		for i := 0; i < 3; i++ {
			w := 18 + int((ms/180+int64(i*13))%28)
			fill(dc, 184, 105+i*6, w, 2, 0x5caa9e)
		}
	}
	if p.Owned["fan"] || p.Owned["cooling"] {
		fill(dc, 88, 117, 29, 29, 0x314657)
		frame(dc, 88, 117, 29, 29, accent)
		for i := 0; i < 4; i++ {
			t := float64(ms)/220 + float64(i)*math.Pi/2
			fill(dc, 100+int(8*math.Cos(t)), 129+int(8*math.Sin(t)), 5, 5, 0x80c9f4)
		}
		fill(dc, 100, 129, 5, 5, muted)
	}
	if p.Owned["plant"] {
		fill(dc, 122, 141, 14, 9, 0x9e7766)
		fill(dc, 128, 125, 3, 16, 0x70bd8e)
		fill(dc, 122, 130, 7, 4, 0x70bd8e)
		fill(dc, 131, 127, 7, 4, 0x70bd8e)
	}
	if p.Owned["beacon"] {
		c := gold
		if fault != "" && ms/300%2 == 0 {
			c = pink
		}
		fill(dc, 242, 78, 14, 7, c)
	}
	// Bench and floor. Animated cables stop if their link is down.
	fill(dc, 17, 234, 326, 19, 0x202d3b)
	for x := 20; x < 343; x += 33 {
		fill(dc, x, 234, 1, 19, accent)
	}
	fill(dc, 81, 225, 179, 7, 0x65798b)
	fill(dc, 91, 232, 5, 16, 0x405163)
	fill(dc, 250, 232, 5, 16, 0x405163)
	// Left uplink cable rendered from actual socket below.
	fill(dc, 231, 215, 45, 3, 0x4d8da2)
	if on && fault != "sfp" && fault != "ethernet" && fault != "module" && fault != "ping" && fault != "routewrong" && fault != "admin" {
		for i := 0; i < 4; i++ {

			fill(dc, 233+int((ms/31+int64(i*11))%39), 214, 4, 4, gold)
		}
	} else if fault != "" {
		pixelIcon(dc, "bolt", 84, 205, 1, pink)
	}
	if p.Owned["tunnel"] {
		fill(dc, 83, 239, 178, 5, 0x517789)
		for i := 0; i < 14; i++ {
			fill(dc, 86+i*12, 240, 3, 3, 0x14212b)
		}
	}
	rounded(dc, 271, 177, 63, 51, 10, accent)
	rounded(dc, 273, 179, 59, 47, 8, 0x273949)
	label(dc, 272, 179, 61, 16, "UPS", "mono", muted, 1)
	fill(dc, 278, 199, 48, 5, 0x14212b)
	fill(dc, 278, 199, int(48*p.Energy/100), 5, gold)
	if p.Owned["lamp"] {
		label(dc, 272, 207, 61, 15, "BOOST", "tiny", mint, 1)
	}
	if fault == "power" {
		label(dc, 272, 208, 61, 15, "AC LOST", "tiny", gold, 1)
	}

	if p.Owned["charger"] || p.Owned["supercap"] {
		c := muted
		if p.Sleeping && fault != "power" {
			c = mint
			if ms/350%2 == 0 {
				c = gold
			}
		}
		pixelIcon(dc, "bolt", 278, 185, 1, c)
	}
	if p.Owned["healthmon"] {
		pixelIcon(dc, "heart", 247, 88, 1, mint)
	}
	if p.Owned["backup"] {
		pixelIcon(dc, "bolt", 319, 185, 1, gold)
	}
	// The hero gets the center of the stage and a much larger face.
	a.drawDevice(dc, 171, 222, ms, true)
	// Small installed modules sit along the lower edge of the chassis, except the loose part.
	part, _ := p.Hardware()
	for j, id := range []string{"fan", "ram", "ethernet", "module"} {
		if part.ID == id {
			continue
		}
		pt := hardwareSocket(a.cablePort, id)
		c := uint32(0x7895aa)
		if on && (ms/220+int64(j))%4 != 0 {
			c = mint
		}
		rounded(dc, pt.X-5, pt.Y-3, 10, 6, 2, 0x101923)
		fill(dc, pt.X-3, pt.Y-1, 6, 2, c)
	}
	if part, ok := p.Hardware(); ok {
		if part.ID != "sfp" {
			a.drawFiber(dc, ms, false, on)
		}
		a.drawHardware(dc, ms, part)
	} else {
		a.drawFiber(dc, ms, false, on)
	}
	if fault == "" && !p.Sleeping && p.Health <= 80 {
		a.button(dc, 177, 235, 83, 17, "SERVICE KIT", "", gold, true, func() { a.say(p.StartMaintenance(time.Now(), a.incidentRNG), "thinking"); a.save() })
	} else if p.Sleeping {
		text := fmt.Sprintf("CHARGE %d%%", int(p.Energy))
		if fault == "power" {
			text = "AC LOST"
		}
		label(dc, 175, 235, 86, 16, text, "tiny", mint, 1)
	} else if p.Recovering() && p.Health < 100 {
		label(dc, 175, 235, 86, 16, "HEALING +HP", "tiny", mint, 1)
	}
	if fault != "" {
		c := pink
		icon := "bolt"
		switch fault {
		case "wifi", "army", "appliance", "congestion", "antenna":
			icon = "signal"
			c = gold
		case "malware":
			icon = "shield"
		case "hacker":
			icon = "shield"
		case "sfp":
			icon = "port"
		case "ping", "routewrong", "admin", "dns", "dhcp":
			icon = "packet"
		}
		pixelIcon(dc, icon, 243, 154+int(3*math.Sin(float64(ms)/200)), 2, c)

	} else if p.Sleeping {
		label(dc, 222, 137, 36, 18, "Z z z", "mono", muted, 1)
	}
	if n.Before(a.animUntil) {
		icon, c := "spark", mint
		switch a.anim {
		case "snack", "meal":
			icon, c = "packet", gold
		case "wash":
			icon, c = "drop", 0x80c9f4
		case "pet":
			icon, c = "heart", pink
		case "heal":
			icon, c = "plus", mint
		case "fault":
			icon, c = "bolt", pink
		case "win":
			icon, c = "star", gold
		}
		for i := 0; i < 4; i++ {
			yy := 135 - int((ms/35+int64(i*13))%35)
			pixelIcon(dc, icon, 126+i*25, yy, 1, c)
		}
	}
	for i, id := range []string{"analyzer", "spares", "shield", "scanner"} {
		if p.Owned[id] {
			pixelIcon(dc, shopDetails[id].Icon, 277+i*13, 161, 1, mint)
		}
	}
	// Compact daily mission indicator stays in the lab, not the HUD.
	r, g, cnt := p.MissionProgress()
	missionText := fmt.Sprintf("DAILY  %d/10", r+g+cnt)
	if p.Mission.Claimed {
		missionText = "DAILY DONE"
	} else if r+g+cnt == 10 {
		missionText = "CLAIM +25c"
	}
	fill(dc, 90, 235, 79, 16, 0x192733)
	label(dc, 91, 235, 77, 16, missionText, "tiny", gold, 1)
	if r+g+cnt == 10 && !p.Mission.Claimed {
		a.hits = append(a.hits, hit{90, 235, 79, 16, func() {
			before := p.DeviceIndex()
			msg := p.ClaimMission(time.Now())
			a.say(msg, "win")
			a.checkEvolution(before)
			a.save()
		}})
	}
	status := a.status
	if n.After(a.statusUntil) || status == "" {
		status = map[string]string{"shutdown": "Shutdown / charging - boot to wake", "fault": "Low health / service kit", "low traffic": "Packet buffer low / send", "low power": "Power low / shutdown -h now", "cache full": "Cache full / flush", "weak signal": "Weak signal / ping", "online": "Online / forwarding packets", "idle": "Idle / links operational"}[p.State()]
		if p.Incident != nil {
			status = "! " + p.IncidentName() + " / diagnose"
			if part, ok := p.Hardware(); ok {
				status = "DRAG " + part.Name + " > " + part.Socket
			}
		} else if !p.Sleeping && ms%18000 > 15000 {
			status = []string{"Checking uplink...", "Scanning the network...", "All links stable."}[int(ms/18000)%3]
		}
	}
	rounded(dc, 18, 255, 324, 23, 10, 0x101a26)
	c := ink
	if fault != "" {
		c = gold
		a.hits = append(a.hits, hit{18, 255, 324, 23, func() {
			a.setTab(0)
			a.wifiView = false
			a.expanded = false
			a.scroll = 0
			for _, line := range a.pet.NetworkCommand("diagnose") {
				a.addLine(line)
			}
		}})
	}
	if fault == "sfp" {
		status = "Drag loose fiber plug into SFP socket"
	}
	label(dc, 22, 255, 316, 23, status, "small", c, 1)
}
func (a *App) drawDevice(dc uintptr, x, y int, ms int64, full bool) {
	d := a.pet.Device()
	w, h := 76, 24
	switch d.Shape {
	case "home":
		w, h = 73, 22
		if d.Level == 3 {
			w, h = 85, 26
		}
	case "tower":
		w, h = 49, 40
	case "desktop":
		w, h = 83, 25
	case "switch":
		w, h = 108, 24
		if d.Level == 9 {
			w, h = 120, 27
		}
	case "firewall":
		w, h = 88+d.Sub*6, 29
	case "forti":
		w, h = 99, 30
	case "chassis":
		w, h = 112, 46
		if d.Level == 10 {
			w, h = 120, 49
		}
	case "core":
		w, h = 125, 50
	}
	if !full {
		w, h = 36, 21
	} else {
		w = max(86, min(174, w*13/10))
		h = max(68, h+26)
	}
	if full && !a.pet.Sleeping && !a.cableDrag {
		y -= int(2 + 2*math.Sin(float64(ms)/260))
		if a.pet.Incident != nil {
			x += int(2 * math.Sin(float64(ms)/120))
		}
		if time.Now().Before(a.animUntil) && a.anim == "win" {
			y -= int(5 + 5*math.Sin(float64(ms)/105))
		}
	}
	left, top := x-w/2, y-h
	if full {
		a.cablePort = cablePoint{left + 4, y - 19}
	}
	fill(dc, left-3, y, w+6, 3, 0x0b131b)
	if full && (d.Shape == "home" || d.Shape == "tower") {
		for _, xx := range []int{left + 5, left + w - 8} {
			wiggle := int(2 * math.Sin(float64(ms)/400))
			fill(dc, xx, top-12, 3, 15, 0x667789)
			fill(dc, xx+wiggle, top-23, 3, 12, 0x667789)
			fill(dc, xx+wiggle-1, top-24, 5, 3, d.Color)
		}
	}
	rounded(dc, left, top, w, h, 12, 0x18222d)
	rounded(dc, left+2, top+2, w-4, h-4, 10, d.Color)
	rounded(dc, left+7, top+4, w-14, 3, 3, 0xe1e5ed)
	fill(dc, left+2, top+h-5, w-4, 3, 0x546475)
	if full && (d.Shape == "chassis" || d.Shape == "core") {
		for j := 0; j < 3; j++ {
			yy := top + 10 + j*10
			fill(dc, left+5, yy, w-10, 8, 0x344759)
			for k := 0; k < min(d.Ports, 12); k++ {
				xx := left + 8 + k*(w-16)/min(d.Ports, 12)
				fill(dc, xx, yy+2, 5, 4, 0x111b26)
				if !a.pet.Sleeping && (ms/130+int64(j+k))%3 != 0 {
					fill(dc, xx, yy+1, 3, 1, mint)
				}
			}
		}
	} else {
		ports := d.Ports
		if !full {
			ports = 4
		}
		for i := 0; i < ports; i++ {
			xx := left + 5 + i*(w-10)/ports
			fill(dc, xx, y-11, 4, 6, 0x243443)
			if !a.pet.Sleeping && (ms/150+int64(i))%4 != 0 {
				fill(dc, xx, y-13, 3, 2, mint)
			}
		}
		if full && (d.Shape == "firewall" || d.Shape == "forti") {
			accent := pink
			if d.Shape == "forti" {
				accent = 0xf16e67
			}
			fill(dc, left+4, top+7, w-8, 3, accent)
		}
	}
	c := mint
	if a.pet.Health < 40 || a.pet.Incident != nil {
		c = pink
	}
	if a.pet.Sleeping {
		c = gold
	}
	if a.pet.Accessory == "scarf" && !a.pet.Sleeping {
		c = pink
	}
	if a.pet.Accessory == "crown" && !a.pet.Sleeping {
		c = gold
	}
	if ms%850 < 680 || a.pet.Sleeping {
		fill(dc, left+w-9, top+7, 4, 3, c)
	}
	if full {
		a.routerFace(dc, x, top+30, ms, true)
		if !a.pet.Sleeping {
			for i := 0; i < 3; i++ {
				yy := top - 8 - i*4
				fill(dc, x-2-i*3, yy, 4+i*6, 1, uint32(0x5c8497))
			}
		}
	}
	if !full {
		a.routerFace(dc, x, top+6, ms, false)
	}
}
func (a *App) drawCat(dc uintptr, x, y int, pose string, face int, ms int64, effects bool) {
	a.drawDevice(dc, x, y, ms, false)
}

// Face is a gentle expressive display; never use horror or glitch shapes.
func blend(a, b uint32, t int) uint32 {
	var c uint32
	for _, shift := range []uint{0, 8, 16} {
		v := (int((a>>shift)&255)*(100-t) + int((b>>shift)&255)*t) / 100
		c |= uint32(v) << shift
	}
	return c
}
func (a *App) routerFace(dc uintptr, x, y int, ms int64, full bool) {
	if !full {
		rounded(dc, x-10, y-5, 20, 12, 5, 0x14212d)
		oval(dc, x-7, y-3, 4, 5, mint)
		oval(dc, x+3, y-3, 4, 5, mint)
		rounded(dc, x-2, y+4, 5, 2, 2, mint)
		return
	}
	anim := ""
	if time.Now().Before(a.animUntil) {
		anim = a.anim
	}
	f := a.pet.Face(anim, ms)
	pose := facePose(f, ms)
	c := uint32(0xb2ffdc)
	if a.pet.Expression == "neonface" {
		c = 0xc5b9ff
	}
	if pose.Sleepy {
		c = 0x9bb7d2
	}
	if pose.Worried {
		c = 0x9cddfa
	}
	if pose.Warning {
		c = 0xff8e9e
		if f == "critical" {
			c = 0xc67c90
		}
	}
	rounded(dc, x-36, y-22, 72, 47, 13, 0x526575)
	rounded(dc, x-34, y-20, 68, 43, 11, 0x0d1a29)
	rounded(dc, x-31, y-17, 62, 36, 9, 0x14263a)
	for j, xx := range []int{x - 24, x + 9} {
		eh := pose.Height
		if pose.Wink && j == 0 {
			eh = 3
		}
		ey := y - 4 - eh/2
		if pose.Angry && eh > 5 {
			ey += pose.Tilt
		}
		ex := xx + pose.Gaze
		if pose.Crescent && eh > 5 {
			oval(dc, ex, ey, 15, 12, c)
			oval(dc, ex+2, ey+5, 11, 9, 0x14263a)
		} else {
			rounded(dc, ex, ey, 15, eh, min(12, eh), c)
			if pose.Angry && eh > 5 {
				for k := 0; k < 12; k++ {
					off := k / 4
					if j == 1 {
						off = (11 - k) / 4
					}
					rounded(dc, ex+k, ey-2, 2, 3+off, 2, 0x14263a)
				}
			}
			if eh >= 10 {
				oval(dc, ex+3+pose.Highlight, ey+2, 5, 5, 0xf5fffc)
				oval(dc, ex+10, ey+eh-5, 3, 3, blend(c, 0x14263a, 28))
			}
		}
	}
	switch pose.Mouth {
	case "smile":
		oval(dc, x-7, y+7, 14, 10, c)
		oval(dc, x-8, y+3, 16, 10, 0x14263a)
	case "open", "surprise":
		mh := max(5, pose.MouthHeight)
		oval(dc, x-6, y+7, 12, mh, c)
		oval(dc, x-3, y+9, 6, max(2, mh-4), 0x14263a)
	case "pout":
		rounded(dc, x-6, y+10, 12, 3, 3, c)
		oval(dc, x-6, y+9, 4, 4, c)
		oval(dc, x+2, y+9, 4, 4, c)
	case "tiny":
		rounded(dc, x-3, y+11, 6, 3, 3, c)
	case "soft":
		oval(dc, x-5, y+9, 10, 6, c)
		oval(dc, x-3, y+11, 6, 4, 0x14263a)
	default:
		rounded(dc, x-5, y+10, 10, 3, 3, c)
	}
}
