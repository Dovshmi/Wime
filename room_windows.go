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
	card(dc, 12, 62, 336, 170)
	wall := uint32(0x14212d)
	if a.pet.Room == "forest" {
		wall = 0x19332e
	}
	if a.pet.Room == "void" {
		wall = 0x251d39
	}
	fill(dc, 17, 67, 326, 157, wall)
	for x := 20; x < 343; x += 16 {
		fill(dc, x, 87, 1, 116, 0x283340)
	}
	for y := 88; y < 205; y += 16 {
		fill(dc, 17, y, 326, 1, 0x283340)
	}
	label(dc, 24, 69, 238, 17, d.Name, "mono", purple, 0)
	lv := fmt.Sprintf("LV %02d", d.Level)
	if d.Sub > 0 {
		lv = fmt.Sprintf("LV 6.%d", d.Sub)
	}
	label(dc, 265, 69, 68, 17, lv, "mono", mint, 2)
	// Rack side panels, network monitor, animated traffic and central bench.
	fill(dc, 25, 91, 57, 102, 0x101820)
	frame(dc, 25, 91, 57, 102, 0x4a5b6c)
	for i := 0; i < 5; i++ {
		y := 97 + i*17
		fill(dc, 30, y, 47, 13, 0x334454)
		fill(dc, 33, y+3, 23, 2, 0x516476)
		for j := 0; j < 3; j++ {
			c := uint32(0x37515a)
			if (ms/170+int64(i+j))%4 != 0 && !a.pet.Sleeping {
				c = mint
			}
			fill(dc, 61+j*5, y+5, 3, 3, c)
		}
	}
	fill(dc, 275, 92, 59, 54, 0x0e1821)
	frame(dc, 275, 92, 59, 54, 0x546878)
	for i := 0; i < 6; i++ {
		h := int(7 + 10*(1+math.Sin(float64(ms)/430+float64(i)*1.3)))
		if a.pet.Sleeping || (a.pet.Incident != nil && (a.pet.Incident.Kind == "power" || a.pet.Incident.Kind == "sfp" || a.pet.Incident.Kind == "ping")) {
			h = 2
		}
		fill(dc, 281+i*8, 139-h, 5, h, mint)
	}
	label(dc, 276, 92, 57, 13, "TRAFFIC", "tiny", muted, 1)
	fill(dc, 282, 155, 45, 36, 0x243748)
	frame(dc, 282, 155, 45, 36, 0x5a7182)
	label(dc, 283, 155, 43, 15, "UPS", "tiny", muted, 1)
	fill(dc, 288, 173, 32, 5, 0x14212b)
	fill(dc, 288, 173, int(32*a.pet.Energy/100), 5, gold)
	fill(dc, 91, 184, 176, 6, 0x566779)
	fill(dc, 99, 190, 6, 12, 0x405163)
	fill(dc, 253, 190, 6, 12, 0x405163)
	// Cables and active packets travel across the bench.
	fill(dc, 81, 171, 35, 2, 0x4d8da2)
	fill(dc, 114, 171, 2, 13, 0x4d8da2)
	fill(dc, 241, 171, 40, 2, 0x4d8da2)
	fill(dc, 241, 171, 2, 13, 0x4d8da2)
	if !a.pet.Sleeping && (a.pet.Incident == nil || (a.pet.Incident.Kind != "power" && a.pet.Incident.Kind != "sfp" && a.pet.Incident.Kind != "ping")) {
		for i := 0; i < 3; i++ {
			x := 82 + int((ms/35+int64(i*11))%34)
			fill(dc, x, 170, 4, 3, mint)
			x = 242 + int((ms/29+int64(i*13))%38)
			fill(dc, x, 170, 4, 3, gold)
		}
	}
	if a.pet.Owned["shelf"] {
		fill(dc, 100, 99, 69, 11, 0x45566b)
		for i := 0; i < 8; i++ {
			fill(dc, 105+i*8, 102, 5, 5, 0x0e1821)
		}
	}
	if a.pet.Owned["tunnel"] {
		fill(dc, 99, 194, 156, 4, 0x6991a2)
		for i := 0; i < 12; i++ {
			fill(dc, 105+i*12, 194, 2, 4, 0x203c4b)
		}
	}
	if a.pet.Owned["lamp"] {
		fill(dc, 277, 150, 54, 3, gold)
		fill(dc, 286, 187, 35, 2, mint)
	}
	a.drawDevice(dc, 180, 181, ms, true)
	// Airflow / maintenance particles.
	active := a.anim != "" && n.Before(a.animUntil)
	if active {
		k, c := "spark", mint
		switch a.anim {
		case "wash":
			k, c = "drop", 0x80c9f4
		case "snack", "meal":
			k, c = "packet", gold
		case "pet":
			k, c = "signal", mint
		case "heal":
			k, c = "plus", pink
		case "fault":
			k, c = "bolt", pink
		}
		for i := 0; i < 3; i++ {
			yy := 116 + int((ms/45+int64(i*13))%28)
			pixelIcon(dc, k, 132+i*36, yy, 1, c)
		}
	}
	if a.pet.Sleeping {
		label(dc, 110, 117, 140, 18, "STANDBY...", "mono", muted, 1)
	} else if a.pet.Health < 40 {
		label(dc, 110, 117, 140, 18, "FAULT DETECTED", "mono", pink, 1)
	}
	status := a.status
	if n.After(a.statusUntil) || status == "" {
		status = map[string]string{"standby": "Standby | power recovering", "fault": "Firmware fault | run repair", "low traffic": "Low traffic | run send", "low power": "Low power | run standby", "cache full": "Cache full | run flush", "weak signal": "Weak link | run ping", "online": "Online | forwarding packets", "idle": "Idle | links operational"}[a.pet.State()]
	}
	if a.pet.Incident != nil && (n.After(a.statusUntil) || status == "") {
		status = "! " + a.pet.IncidentName() + " | diagnose"
	}
	fill(dc, 26, 205, 308, 18, 0x0d1721)
	label(dc, 30, 205, 300, 18, status, "small", ink, 1)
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
	} else if d.Shape != "chassis" && d.Shape != "core" {
		h += 14
	}
	if !a.pet.Sleeping && ms%2400 < 160 {
		y--
	}
	left, top := x-w/2, y-h
	fill(dc, left-3, y, w+6, 3, 0x0b131b)
	if full && (d.Shape == "home" || d.Shape == "tower") {
		for _, xx := range []int{left + 5, left + w - 8} {
			fill(dc, xx, top-20, 3, 23, 0x667789)
			fill(dc, xx-1, top-21, 5, 3, d.Color)
		}
	}
	fill(dc, left, top, w, h, 0x18222d)
	fill(dc, left+2, top+2, w-4, h-4, d.Color)
	fill(dc, left+4, top+3, w-8, 3, 0xe1e5ed)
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
		a.routerFace(dc, x, top+13, ms, true)
		if !a.pet.Sleeping {
			for i := 0; i < 3; i++ {
				yy := top - 6 - i*4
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

// Pixel-art eyes and mouth only; facial animation depends on actual state.
func (a *App) routerFace(dc uintptr, x, y int, ms int64, full bool) {
	k := 1
	if full {
		k = 2
	}
	anim := ""
	if time.Now().Before(a.animUntil) {
		anim = a.anim
	}
	face := a.pet.Face(anim, ms)
	eye := uint32(0xb2ffdc)
	if face == "sick" || face == "scared" || face == "worried" || face == "sad" || face == "annoyed" {
		eye = pink
	}
	if face == "sleep" || face == "tired" || face == "dizzy" {
		eye = muted
	}
	if face == "excited" || face == "hungry" {
		eye = gold
	}
	fill(dc, x-9*k, y-5*k, 18*k, 10*k, 0x1b2937)
	var eyes, mouth []string
	switch face {
	case "sleep", "blink":
		eyes = []string{"00000", "00000", "11111", "00000"}
		mouth = []string{"00000", "00100", "00000"}
	case "tired":
		eyes = []string{"00000", "11111", "01110", "00000"}
		mouth = []string{"00000", "01110", "00000"}
	case "scared", "curious":
		eyes = []string{"01110", "11011", "11011", "01110"}
		mouth = []string{"01110", "01010", "01110"}
	case "sick", "dizzy":
		eyes = []string{"10001", "01010", "00100", "01010"}
		mouth = []string{"01010", "10101", "00000"}
	case "annoyed":
		eyes = []string{"10000", "01111", "01110", "00100"}
		mouth = []string{"00000", "11111", "00000"}
	case "worried", "sad":
		eyes = []string{"01110", "01110", "01110", "00100"}
		mouth = []string{"01110", "10001", "00000"}
	case "hungry", "eating":
		eyes = []string{"01110", "11111", "11111", "01110"}
		mouth = []string{"01110", "01010", "01110"}
		if ms/160%2 == 0 {
			mouth = []string{"00000", "01110", "00000"}
		}
	case "excited", "relieved":
		eyes = []string{"00100", "01010", "10001", "00000"}
		mouth = []string{"10001", "11111", "01110"}
	default:
		eyes = []string{"01110", "01110", "01110", "01110"}
		mouth = []string{"10001", "10001", "01110"}
	}
	for j, xx := range []int{x - 7*k, x + 2*k} {
		for yy, row := range eyes {
			for dx, v := range row {
				if v == '1' {
					px := dx
					if j == 1 && face == "annoyed" {
						px = 4 - dx
					}
					fill(dc, xx+px*k, y-4*k+yy*k, k, k, eye)
				}
			}
		}
	}
	for yy, row := range mouth {
		for dx, v := range row {
			if v == '1' {
				fill(dc, x-2*k+dx*k, y+k+yy*k, k, k, eye)
			}
		}
	}
}
