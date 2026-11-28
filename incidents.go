package main

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"
)

// All incidents are fictional. No commands contact real systems.
type Incident struct {
	Kind           string `json:"kind"`
	Elapsed        int    `json:"elapsed"`
	BlockedChannel int    `json:"blocked_channel,omitempty"`
	Mode           string `json:"mode,omitempty"`
	Step           int    `json:"step,omitempty"`
	Gateway        string `json:"gateway,omitempty"`
	RouteRemoved   bool   `json:"route_removed,omitempty"`
	DHCPNetwork    bool   `json:"dhcp_network,omitempty"`
	Stolen         int    `json:"stolen,omitempty"`
}
type FaultDef struct {
	Kind, Name, Symptom, Hint, Fix string
	Weight                         int
}

var Faults = []FaultDef{
	{"wifi", "WI-FI INTERFERENCE", "Wi-Fi retries rising.", "show wifi; channel 1/6/11", "channel", 18},
	{"ping", "WAN UNREACHABLE", "8.8.8.8: request timed out.", "show ip route", "config-route", 15},
	{"sfp", "SFP DISCONNECTED", "Optical link down / LOS.", "show interfaces; reseat sfp", "reseat sfp", 12},
	{"power", "POWER OUTAGE", "Mains power lost. Battery running.", "show power; restore power", "restore power", 10},
	{"army", "LOCAL RF INTERFERENCE", "Simulated military RF noise nearby.", "show wifi; channel 1/6/11", "channel", 9},
	{"malware", "MALWARE DETECTED", "CPU busy; cache overloaded.", "scan; quarantine", "quarantine", 5},
	{"admin", "INTERFACE DOWN", "WAN interface disabled.", "show ip interface brief", "config-interface", 9},
	{"dns", "DNS FAILURE", "Web names fail; IP may work.", "show hosts", "config-dns", 7},
	{"routewrong", "WAN UNREACHABLE", "Internet pings time out; local gateway responds.", "show ip route", "config-route", 8},
	{"dhcp", "CLIENT ADDRESS FAILURE", "LAN client has no IPv4 lease.", "show ip dhcp pool", "config-dhcp", 6},
	{"hacker", "UNAUTHORIZED ACCESS", "Management hijacked; coins stolen!", "show security; lockout", "lockout", 1},
}

func faultDef(kind string) (FaultDef, bool) {
	for _, d := range Faults {
		if d.Kind == kind {
			return d, true
		}
	}
	return FaultDef{}, false
}
func validChannel(c int) bool { return c == 1 || c == 6 || c == 11 }
func (p *Pet) Hearts() int    { return max(1, min(10, int(p.Health)/10)) }
func (p *Pet) IncidentName() string {
	if p.Incident != nil {
		if d, ok := faultDef(p.Incident.Kind); ok {
			return d.Name
		}
	}
	return "ALL SYSTEMS NORMAL"
}
func (p *Pet) WiFiQuality(c int) int {
	if !validChannel(c) || p.Sleeping {
		return 0
	}
	if p.Incident != nil {
		switch p.Incident.Kind {
		case "wifi", "army":
			if c == p.Incident.BlockedChannel {
				return 15
			}
			return 88
		case "power":
			return 0
		}
	}
	if p.Sleeping {
		return 0
	}
	return max(0, min(100, int(p.Mood)))
}
func (p *Pet) InitIncidents() {
	if !validChannel(p.Channel) {
		p.Channel = 6
	}
	if p.Incident != nil {
		if _, ok := faultDef(p.Incident.Kind); !ok {
			p.Incident = nil
		} else {
			p.Incident.Elapsed = max(0, p.Incident.Elapsed)
			p.Incident.Stolen = max(0, p.Incident.Stolen)
			if !validChannel(p.Incident.BlockedChannel) {
				p.Incident.BlockedChannel = p.Channel
			}
		}
	}
	if p.Incident == nil && p.NextIncident <= 0 {
		p.NextIncident = 90
	}
}
func (p *Pet) startIncident(kind string) string {
	if p.Incident != nil {
		return ""
	}
	d, ok := faultDef(kind)
	if !ok {
		return ""
	}
	p.Incident = &Incident{Kind: kind, BlockedChannel: p.Channel, Gateway: fmt.Sprintf("192.168.%d.1", 10+rand.Intn(200))}
	p.damageIncident(true)
	msg := "ALERT: " + d.Name
	p.Log(msg)
	return msg
}
func (p *Pet) damageIncident(initial bool) string {
	if p.Incident == nil {
		return ""
	}
	i := p.Incident
	dmg := 5.0
	if initial {
		dmg = 10
	}
	switch i.Kind {
	case "wifi", "army":
		loss := 20.0
		if p.Owned["analyzer"] {
			loss = 8
		}
		p.Mood = clamp(p.Mood - loss)
		if i.Kind == "army" {
			p.Mood = clamp(p.Mood - 8)
		}
	case "ping", "admin", "dns", "routewrong", "dhcp":
		p.Hunger = clamp(p.Hunger - 15)
		p.Mood = clamp(p.Mood - 8)
	case "sfp":
		loss := 20.0
		if p.Owned["spares"] {
			loss = 8
			dmg *= .5
		}
		p.Hunger = clamp(p.Hunger - loss)
	case "power":
		loss := 22.0
		if p.Owned["lamp"] {
			loss = 8
		}
		if p.Owned["backup"] {
			dmg *= .5
		}
		p.Energy = clamp(p.Energy - loss)
	case "malware":
		loss := 23.0
		if p.Owned["scanner"] {
			loss = 9
		}
		p.Clean = clamp(p.Clean - loss)
		p.Energy = clamp(p.Energy - 10)
	case "hacker":
		p.Clean = clamp(p.Clean - 12)
		cap, rate := 16, 4
		if p.Owned["shield"] {
			cap, rate = 8, 2
		}
		stolen := min(p.Coins, min(rate, cap-i.Stolen))
		if stolen > 0 {
			p.Coins -= stolen
			i.Stolen += stolen
			p.Log(fmt.Sprintf("Intruder stole %d coins!", stolen))
		}
	}
	p.Health = max(10, p.Health-dmg)
	if i.Kind == "hacker" {
		return fmt.Sprintf("Intrusion: %d coins stolen total.", i.Stolen)
	}
	return "Unresolved fault: health degraded."
}

// Advance only from the live UI timer, never from offline Tick or LoadPet.
func (p *Pet) AdvanceIncident(seconds int, rng *rand.Rand) string {
	if seconds <= 0 || p.Sleeping {
		return ""
	}
	seconds = min(seconds, 5)
	if p.Incident != nil {
		i := p.Incident
		before := i.Elapsed
		i.Elapsed += seconds
		if i.Elapsed/35 > before/35 {
			return p.damageIncident(false)
		}
		return ""
	}
	p.NextIncident -= seconds
	if p.NextIncident > 0 {
		return ""
	}
	roll := rng.Intn(100)
	for _, d := range Faults {
		if roll < d.Weight {
			return p.startIncident(d.Kind)
		}
		roll -= d.Weight
	}
	return ""
}
func (p *Pet) resolveIncident() string {
	if p.Incident == nil {
		return "No active fault."
	}
	i := p.Incident
	d, _ := faultDef(i.Kind)
	switch i.Kind {
	case "wifi", "army":
		p.Mood = clamp(p.Mood + 30)
	case "ping", "sfp", "admin", "dns", "routewrong", "dhcp":
		p.Hunger = clamp(p.Hunger + 25)
	case "power":
		p.Energy = clamp(p.Energy + 35)
	case "malware", "hacker":
		p.Clean = clamp(p.Clean + 35)
	}
	p.Health = clamp(p.Health + 10)
	coins, xp := 5, 12
	if i.Kind == "hacker" {
		coins = 10
		xp = 25
	}
	p.Coins += coins
	p.XP += xp
	p.Resolved++
	p.Incident = nil
	p.NextIncident = 120 + rand.Intn(121)
	p.Log("Resolved: " + d.Name)
	return fmt.Sprintf("RESOLVED! +%d coins / +%d XP", coins, xp)
}
func (p *Pet) NetworkCommand(cmd string) []string {
	cmd = canonicalLab(cmd)
	i := p.Incident
	kind := ""
	if i != nil {
		kind = i.Kind
	}
	result := func(s ...string) []string { return s }
	if kind == "dhcp" {
		if r, ok := p.DHCPCommand(cmd); ok {
			return r
		}
	}
	if isLabCommand(cmd) {
		return p.LabCommand(cmd)
	}
	switch cmd {
	case "renew wan":
		if kind == "ping" || kind == "routewrong" {
			return result("WAN link is up. Check show ip route.")
		}
		return result("No DHCP lease fault detected.")
	case "show faults", "diagnose":
		if i == nil {
			return result("No active faults. All clear.")
		}
		d, _ := faultDef(kind)
		return result(d.Name, d.Symptom, p.IncidentStage(), "Type hint only if stuck.")
	case "show wifi":
		return result(fmt.Sprintf("2.4GHz | current CH %d", p.Channel), fmt.Sprintf("CH 1: %d%%  CH 6: %d%%  CH 11: %d%%", p.WiFiQuality(1), p.WiFiQuality(6), p.WiFiQuality(11)), "Switch: channel 1, 6 or 11")
	case "ping 8.8.8.8":
		if kind == "hacker" {
			return result("Management hijacked. Run lockout.")
		}
		if (kind == "ping" || kind == "routewrong" || kind == "admin") && i.Step > 0 {
			if i.Mode != "" {
				return result("Return to EXEC mode: end")
			}
			return result("8.8.8.8: !!!!! | 0% loss", p.resolveIncident())
		}
		if p.Sleeping || kind == "ping" || kind == "routewrong" || kind == "admin" || kind == "sfp" || kind == "power" {
			return result("8.8.8.8: request timed out.", "5 probes sent, 0 received.")
		}
		return result("8.8.8.8: reply (simulated) | 0% loss")
	case "show interfaces":
		if kind == "sfp" {
			return result("SFP: DOWN | LOS detected", "RX optical signal: absent")
		}
		if kind == "admin" && i.Step == 0 {
			return result("Gi0/0: administratively down", "Check show ip interface brief.")
		}
		if kind == "ping" || kind == "routewrong" {
			return result("SFP: UP | WAN: UP", "Check IPv4 routing table.")
		}
		if kind == "power" || p.Sleeping {
			return result("Interfaces unavailable: power offline.")
		}
		return result("SFP: UP | WAN: UP | LAN: UP")
	case "show power":
		if kind == "power" {
			return result("AC: DOWN | backup power active", "AC input: 0 V (simulated)")
		}
		return result("AC: OK | backup available")
	case "scan", "show security":
		if kind == "malware" {
			return result("Malware detected in simulated cache.", "Threat state: active")
		}
		if kind == "hacker" {
			return result(fmt.Sprintf("Unknown session | %d coins stolen", i.Stolen), "Management session: unauthorized")
		}
		return result("Security scan: no threats detected.")
	}
	if strings.HasPrefix(cmd, "channel ") {
		if kind == "hacker" {
			return result("Management hijacked. Run lockout.")
		}
		c, e := strconv.Atoi(strings.TrimPrefix(cmd, "channel "))
		if e != nil || !validChannel(c) {
			return result("Valid channels: 1, 6, 11")
		}
		if p.Sleeping || kind == "power" {
			return result("Restore power / boot before switching.")
		}
		if kind == "wifi" || kind == "army" {
			if c == i.BlockedChannel {
				return result("Channel still noisy. Choose another.")
			}
			p.Channel = c
			return result(fmt.Sprintf("Switched to CH %d.", c), p.resolveIncident())
		}
		p.Channel = c
		return result(fmt.Sprintf("Wi-Fi switched to CH %d.", c))
	}
	if p.Sleeping {
		return result("Boot the device first.")
	}
	if i != nil {
		d, _ := faultDef(kind)
		if cmd == d.Fix && kind != "ping" && kind != "admin" && kind != "dns" && kind != "routewrong" && kind != "dhcp" {
			return result(p.resolveIncident())
		}
	}
	return result("No matching fault for that action.")
}
