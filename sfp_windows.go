//go:build windows

package main

import (
	"math"
	"time"
	"unsafe"
)

func cableLine(dc uintptr, pts []cablePoint, c uint32, width int) {
	if len(pts) < 2 {
		return
	}
	native := make([]point, len(pts))
	for i, p := range pts {
		native[i] = point{int32(p.X), int32(p.Y)}
	}
	pen, _, _ := g("CreatePen").Call(0, uintptr(width), rgb(c))
	if pen == 0 {
		return
	}
	old, _, _ := selectobj.Call(dc, pen)
	g("Polyline").Call(dc, uintptr(unsafe.Pointer(&native[0])), uintptr(len(native)))
	selectobj.Call(dc, old)
	delobj.Call(pen)
}
func (a *App) drawFiber(dc uintptr, ms int64, disconnected, on bool) {
	port := a.cablePort
	anchor := cablePoint{72, 213}
	loose := cablePoint{91, 177 + int(3*math.Sin(float64(ms)/350))}
	a.cableLoose = loose
	a.cableVisible = disconnected && on
	end := port
	if disconnected {
		end = loose
		if a.cableDrag {
			end = a.cableEnd
		}
	}
	pts := []cablePoint{anchor, {81, 213}, {84, 237}, {max(87, (84+end.X)/2), 242}, {end.X - 12, end.Y + 15}, {end.X - 9, end.Y}, end}
	cableLine(dc, pts, 0x101923, 6)
	cableLine(dc, pts, 0x54b8d9, 3)
	if !disconnected && on {
		i := int(ms/70) % 100
		t := float64(i) / 100
		seg := min(len(pts)-2, int(t*float64(len(pts)-1)))
		f := t*float64(len(pts)-1) - float64(seg)
		x := pts[seg].X + int(float64(pts[seg+1].X-pts[seg].X)*f)
		y := pts[seg].Y + int(float64(pts[seg+1].Y-pts[seg].Y)*f)
		oval(dc, x-2, y-2, 5, 5, mint)
	}
	c := mint
	if disconnected {
		c = gold
		if a.cableDrag && nearCable(end, port, 19) {
			c = mint
		}
	}
	rounded(dc, port.X-8, port.Y-7, 16, 14, 4, c)
	rounded(dc, port.X-5, port.Y-4, 10, 8, 3, 0x102332)
	rounded(dc, end.X-8, end.Y-5, 14, 10, 3, 0xa6dced)
	fill(dc, end.X+3, end.Y-3, 4, 6, 0xe0fcff)
	if disconnected {
		if !a.cableDrag {
			rounded(dc, loose.X-13, loose.Y-11, 25, 22, 7, 0x345165)
			rounded(dc, loose.X-8, loose.Y-5, 14, 10, 3, 0xa6dced)
			fill(dc, loose.X+3, loose.Y-3, 4, 6, 0xe0fcff)
		}
		label(dc, 78, 155, 76, 16, "DRAG FIBER", "tiny", gold, 0)
		label(dc, port.X-18, port.Y+8, 36, 12, "SFP", "tiny", c, 1)
	}
	if time.Now().Before(a.cableFlash) {
		for j := 0; j < 4; j++ {
			pixelIcon(dc, "spark", port.X-14+j*9, port.Y-19-int((ms/45+int64(j*3))%13), 1, mint)
		}
	}
}
func (a *App) beginCableDrag(x, y int) bool {
	if a.tab != 0 || !a.cableVisible || a.pet.Incident == nil || a.pet.Incident.Kind != "sfp" || a.pet.Sleeping || !nearCable(cablePoint{x, y}, a.cableLoose, 22) {
		return false
	}
	a.cableDrag = true
	a.cableEnd = cablePoint{x, y}
	return true
}
func (a *App) endCableDrag() {
	a.cableDrag = false
	if !a.cableVisible || a.tab != 0 || !nearCable(a.cableEnd, a.cablePort, 19) {
		a.say("Fiber not seated. Drag it into the SFP socket.", "")
		return
	}
	before := a.pet.DeviceIndex()
	r := a.pet.Resolved
	msg := a.pet.ConnectSFP()
	if a.pet.Resolved > r {
		a.cableFlash = time.Now().Add(2 * time.Second)
		a.say("SFP UP | optical signal restored", "win")
		a.say(msg, "win")
		a.checkEvolution(before)
		a.save()
	}
}
