package main

// Cable interaction coordinates use the same logical pixels as the lab.
type cablePoint struct{ X, Y int }

func nearCable(a, b cablePoint, radius int) bool {
	dx, dy := a.X-b.X, a.Y-b.Y
	return dx*dx+dy*dy <= radius*radius
}
func (p *Pet) ConnectSFP() string { return p.InstallPart("sfp", "SFP socket") }
