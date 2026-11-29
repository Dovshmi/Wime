package main

// Cable interaction coordinates use the same logical pixels as the lab.
type cablePoint struct{ X, Y int }

func nearCable(a, b cablePoint, radius int) bool {
	dx, dy := a.X-b.X, a.Y-b.Y
	return dx*dx+dy*dy <= radius*radius
}
func (p *Pet) ConnectSFP() string {
	if p.Incident == nil || p.Incident.Kind != "sfp" {
		return "Optical link already connected."
	}
	if p.Sleeping {
		return "Boot Bagir before reconnecting the link."
	}
	return p.resolveIncident()
}
