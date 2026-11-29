package main

import (
	"math/rand"
	"time"
)

// Hardware incidents and maintenance use the same mouse-driven part matching.
type HardwarePart struct{ ID, Name, Socket string }

var hardwareParts = map[string]HardwarePart{
	"sfp":      {"sfp", "Fiber plug", "SFP socket"},
	"power":    {"power", "AC plug", "UPS input"},
	"antenna":  {"antenna", "Antenna", "RF mount"},
	"fan":      {"fan", "Cooling fan", "Fan bay"},
	"ram":      {"ram", "Memory module", "Memory slot"},
	"ethernet": {"ethernet", "Ethernet plug", "LAN socket"},
	"module":   {"module", "Line module", "Expansion bay"},
}
var serviceParts = []string{"fan", "ram", "module", "ethernet", "antenna"}

func (p *Pet) Hardware() (HardwarePart, bool) {
	if p.Incident == nil {
		return HardwarePart{}, false
	}
	id := p.Incident.Kind
	if id == "maintenance" {
		id = p.Incident.Part
	}
	if id == "antenna" && p.Incident.AntennaFixed {
		return HardwarePart{}, false
	}
	part, ok := hardwareParts[id]
	return part, ok
}
func (p *Pet) StartMaintenance(now time.Time, rng *rand.Rand) string {
	p.Tick(now)
	if p.Incident != nil || p.Sleeping {
		return "Finish the active fault / boot first."
	}
	if p.Health > 80 {
		return "Hardware healthy. No service needed."
	}
	if p.Coins < 8 {
		return "Service kit costs 8 coins."
	}
	p.Coins -= 8
	id := serviceParts[rng.Intn(len(serviceParts))]
	p.Incident = &Incident{Kind: "maintenance", Part: id}
	p.Log("Service: reseat " + hardwareParts[id].Name)
	return "SERVICE: drag the loose " + hardwareParts[id].Name + " into its bay."
}
func (p *Pet) InstallPart(id, socket string) string {
	part, ok := p.Hardware()
	if !ok || part.ID != id || part.Socket != socket {
		return "Wrong socket. Match the part to its bay."
	}
	if p.Incident.Kind == "maintenance" {
		p.Health = clamp(p.Health + 25)
		if p.Owned["workbench"] {
			p.Health = clamp(p.Health + 10)
		}
		p.Incident = nil
		p.Actions++
		p.Log("Hardware serviced")
		return "SERVICE COMPLETE | health restored"
	}
	if p.Incident.Kind == "antenna" {
		p.Incident.AntennaFixed = true
		return p.resolveIncident()
	}
	msg := p.resolveIncident()
	p.consumeReplacement(part.ID)
	return msg
}
func (p *Pet) Recovering() bool {
	return !p.Sleeping && p.Incident == nil && p.Hunger >= 65 && p.Clean >= 65 && p.Energy >= 65 && p.WiFiQuality(p.Channel) >= 65
}
