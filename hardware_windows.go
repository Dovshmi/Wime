//go:build windows

package main

import (
	"math"
)

// The loose part lives on the workbench and follows the captured mouse.
func (a *App) drawHardware(dc uintptr, ms int64, part HardwarePart) {
	if part.ID == "sfp" {
		a.drawFiber(dc, ms, true, true)
		return
	}
	a.cableVisible = true
	a.cableLoose = cablePoint{99, 183 + int(3*math.Sin(float64(ms)/280))}
	a.cablePort = hardwareSocket(a.cablePort, part.ID)
	target := a.cablePort
	end := a.cableLoose
	if a.cableDrag {
		end = a.cableEnd
	}
	c := gold
	if a.cableDrag && nearCable(end, target, 19) {
		c = mint
	}
	rounded(dc, target.X-13, target.Y-9, 26, 18, 5, c)
	rounded(dc, target.X-10, target.Y-6, 20, 12, 3, 0x101923)
	label(dc, max(18, target.X-46), target.Y+10, 92, 12, part.Socket, "tiny", c, 1)
	if part.ID == "power" || part.ID == "ethernet" || part.ID == "fiberbreak" {
		anchor := cablePoint{65, 222}
		color := uint32(0x54b8d9)
		if part.ID == "power" {
			anchor = cablePoint{327, 236}
			color = 0xd5a56c
		}
		pts := []cablePoint{anchor, {anchor.X, 243}, {end.X - 12, 243}, {end.X - 12, end.Y}, end}
		cableLine(dc, pts, 0x101923, 6)
		cableLine(dc, pts, color, 3)
	}
	if !a.cableDrag {
		rounded(dc, end.X-16, end.Y-13, 32, 26, 7, 0x345165)
	}
	switch part.ID {
	case "dust":
		rounded(dc, end.X-12, end.Y-4, 24, 8, 3, 0xa6dced)
		for j := 0; j < 5; j++ {
			fill(dc, end.X-12+j*3, end.Y+4, 2, 6, gold)
		}
	case "batteryfault", "psufault":
		rounded(dc, end.X-12, end.Y-9, 24, 18, 3, 0x8098ad)
		pixelIcon(dc, "bolt", end.X-4, end.Y-6, 1, gold)
	case "fan":
		rounded(dc, end.X-10, end.Y-10, 20, 20, 4, 0x7d98ad)
		oval(dc, end.X-7, end.Y-7, 14, 14, 0x172638)
		for j := 0; j < 4; j++ {
			t := float64(j) * math.Pi / 2
			fill(dc, end.X+int(5*math.Cos(t))-2, end.Y+int(5*math.Sin(t))-2, 5, 5, 0x80c9f4)
		}
	case "ram":
		rounded(dc, end.X-14, end.Y-6, 28, 12, 3, 0x4c997e)
		for j := 0; j < 4; j++ {
			fill(dc, end.X-11+j*6, end.Y-4, 4, 6, 0x172638)
			fill(dc, end.X-11+j*6, end.Y+4, 3, 2, gold)
		}
	case "antenna":
		rounded(dc, end.X-3, end.Y-15, 6, 24, 3, 0xa6dced)
		fill(dc, end.X-5, end.Y+7, 10, 4, gold)
	case "module":
		rounded(dc, end.X-13, end.Y-8, 26, 16, 4, 0xa6b8ca)
		for j := 0; j < 3; j++ {
			fill(dc, end.X-9+j*7, end.Y-3, 5, 6, 0x172638)
		}
	default:
		rounded(dc, end.X-9, end.Y-6, 18, 12, 3, 0xa6dced)
		fill(dc, end.X+4, end.Y-4, 6, 8, gold)
	}
	label(dc, 78, 151, 112, 16, "DRAG "+part.Name, "tiny", gold, 0)
}

func hardwareSocket(port cablePoint, id string) cablePoint {
	switch id {
	case "power", "batteryfault":
		return cablePoint{276, 214}
	case "fiberbreak", "opticfault":
		return port
	case "psufault":
		return cablePoint{port.X + 48, port.Y + 10}
	case "dust":
		return cablePoint{port.X + 12, port.Y + 10}
	case "antenna":
		return cablePoint{port.X + 14, port.Y - 51}
	case "fan":
		return cablePoint{port.X + 12, port.Y + 10}
	case "ram":
		return cablePoint{port.X + 25, port.Y + 10}
	case "ethernet":
		return cablePoint{port.X + 39, port.Y + 10}
	case "module":
		return cablePoint{port.X + 53, port.Y + 10}
	}
	return port
}
