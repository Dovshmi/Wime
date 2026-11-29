package main

import (
	"fmt"
	"math/rand"
	"strings"
)

// All incidents are fictional. No commands contact real systems.
type Incident struct {
	VLAN           int    `json:"vlan,omitempty"`
	Part           string `json:"part,omitempty"`
	Kind           string `json:"kind"`
	Elapsed        int    `json:"elapsed"`
	BlockedChannel int    `json:"blocked_channel,omitempty"`
	Mode           string `json:"mode,omitempty"`
	Step           int    `json:"step,omitempty"`
	Gateway        string `json:"gateway,omitempty"`
	RouteRemoved   bool   `json:"route_removed,omitempty"`
	DHCPNetwork    bool   `json:"dhcp_network,omitempty"`
	RFNoise        [3]int `json:"rf_noise,omitempty"`
	AntennaFixed   bool   `json:"antenna_fixed,omitempty"`
	Stolen         int    `json:"stolen,omitempty"`
}
type FaultDef struct {
	Kind, Name, Symptom, Hint, Fix string
	Weight                         int
}

var Faults = []FaultDef{
	{"wifi", "WI-FI INTERFERENCE", "Wi-Fi retries rising.", "wifi scan; wifi set 1/6/11", "channel", 9},
	{"ping", "WAN UNREACHABLE", "8.8.8.8: request timed out.", "show ip route", "config-route", 11},
	{"sfp", "SFP DISCONNECTED", "Optical link down / LOS.", "show interfaces; drag the optical plug to SFP port", "physical", 10},
	{"power", "POWER OUTAGE", "Mains power lost. Battery running.", "show power; drag AC plug into UPS", "physical", 8},
	{"army", "LOCAL RF INTERFERENCE", "Simulated military RF noise nearby.", "wifi scan; wifi set 1/6/11", "channel", 6},
	{"malware", "MALWARE DETECTED", "CPU busy; cache overloaded.", "scan; quarantine", "quarantine", 5},
	{"admin", "INTERFACE DOWN", "WAN interface disabled.", "show ip interface brief", "config-interface", 7},
	{"dns", "DNS FAILURE", "Web names fail; IP may work.", "show hosts", "config-dns", 6},
	{"routewrong", "WAN UNREACHABLE", "Internet pings time out; local gateway responds.", "show ip route", "config-route", 7},
	{"dhcp", "CLIENT ADDRESS FAILURE", "LAN client has no IPv4 lease.", "show ip dhcp pool", "config-dhcp", 5},
	{"appliance", "APPLIANCE RF NOISE", "Wi-Fi retries spike near an appliance.", "wifi scan; choose link quality >=65%", "channel", 3},
	{"congestion", "WI-FI CONGESTION", "Office airtime is overloaded.", "wifi scan; choose link quality >=65%", "channel", 3},
	{"antenna", "ANTENNA FAULT", "All channels have weak signal despite low noise.", "wifi inspect; drag antenna into RF mount", "physical", 3},
	{"fan", "COOLING FAN LOOSE", "Temperature rising; fan out of bay.", "Drag fan into fan bay.", "physical", 5},
	{"ram", "MEMORY MODULE LOOSE", "Cache stability degraded.", "Drag memory into memory slot.", "physical", 5},
	{"ethernet", "LAN CABLE UNPLUGGED", "LAN link down.", "Drag Ethernet plug into LAN socket.", "physical", 4},
	{"module", "LINE MODULE LOOSE", "Expansion interface unavailable.", "Drag line module into expansion bay.", "physical", 2},
	{"maintenance", "HARDWARE SERVICE", "Service kit opened.", "Match loose part to its socket.", "physical", 0},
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
func (p *Pet) InitIncidents() {
	if !validChannel(p.Channel) {
		p.Channel = 6
	}
	if p.Incident != nil {
		if _, ok := faultDef(p.Incident.Kind); !ok {
			p.Incident = nil
		} else {
			if p.Incident.Kind == "maintenance" {
				if _, ok := hardwareParts[p.Incident.Part]; !ok {
					p.Incident.Part = "fan"
				}
			}
			p.Incident.Elapsed = max(0, p.Incident.Elapsed)
			p.Incident.Stolen = max(0, p.Incident.Stolen)
			if !validChannel(p.Incident.BlockedChannel) {
				p.Incident.BlockedChannel = p.Channel
			}
			p.Incident.initRF(rand.New(rand.NewSource(int64(p.Born) + int64(p.Incident.Elapsed))))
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
	p.Incident = &Incident{Kind: kind, BlockedChannel: p.Channel, VLAN: 20 + rand.Intn(80), Gateway: fmt.Sprintf("192.168.%d.1", 10+rand.Intn(200))}
	p.Incident.initRF(rand.New(rand.NewSource(rand.Int63())))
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
	if i.Kind == "maintenance" {
		return ""
	}
	dmg := 5.0
	if initial {
		dmg = 10
	}
	switch i.Kind {
	case "wifi", "army", "appliance", "congestion", "antenna":
		loss := 20.0
		if p.Owned["analyzer"] {
			loss = 8
		}
		p.Mood = clamp(p.Mood - loss)
		if p.Owned["rfshield"] {
			dmg *= .5
		}
		if i.Kind == "army" {
			p.Mood = clamp(p.Mood - 8)
		}
	case "ping", "admin", "dns", "routewrong", "dhcp", "natfault", "vlanfault", "relayfault", "ospffault", "fiberbreak", "opticfault":
		p.Hunger = clamp(p.Hunger - 15)
		p.Mood = clamp(p.Mood - 8)
	case "fan", "dust":
		p.Energy = clamp(p.Energy - 15)
		if p.Owned["thermal"] {
			dmg *= .5
		}
	case "ram":
		p.Clean = clamp(p.Clean - 18)
		if p.Owned["ecc"] {
			dmg *= .5
		}
	case "ethernet", "module":
		p.Hunger = clamp(p.Hunger - 18)
		if p.Owned["lockclip"] {
			dmg *= .5
		}
	case "sfp":
		loss := 20.0
		if p.Owned["spares"] {
			loss = 8
			dmg *= .5
		}
		p.Hunger = clamp(p.Hunger - loss)
	case "power", "psufault", "batteryfault":
		loss := 22.0
		if p.Owned["generator"] {
			loss *= .5
		}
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
	if p.GameMode() == "hardcore" {
		dmg *= 1.5
	}
	if p.GameMode() == "relaxed" {
		dmg *= .5
	}
	if p.Owned["diagnostics"] {
		dmg *= .9
	}
	if p.Owned["opticalmeter"] && (i.Kind == "sfp" || i.Kind == "fiberbreak" || i.Kind == "opticfault") {
		dmg *= .5
	}
	if p.Owned["armor"] && dIsPhysical(i.Kind) {
		dmg *= .75
	}
	p.Health = max(10, p.Health-dmg)
	if i.Kind == "hacker" {
		return fmt.Sprintf("Intrusion: %d coins stolen total.", i.Stolen)
	}
	return "Unresolved fault: health degraded."
}

// Advance only from the live UI timer, never from offline Tick or LoadPet.
func (p *Pet) AdvanceIncident(seconds int, rng *rand.Rand) string {
	if seconds <= 0 || p.Sleeping || p.GameMode() == "work" {
		return ""
	}
	seconds = min(seconds, 5)
	if p.Incident != nil {
		i := p.Incident
		before := i.Elapsed
		i.Elapsed += seconds
		interval := 35
		if p.GameMode() == "relaxed" {
			interval = 70
		}
		if p.GameMode() == "hardcore" {
			interval = 25
		}
		if i.Elapsed/interval > before/interval {
			return p.damageIncident(false)
		}
		return ""
	}
	p.NextIncident -= seconds
	if p.NextIncident > 0 {
		return ""
	}
	if p.CareerIndex() >= 2 || p.GameMode() == "hardcore" {
		if rng.Intn(4) == 0 {
			return p.startIncident(advancedKinds[rng.Intn(len(advancedKinds))])
		}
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
	case "wifi", "army", "appliance", "congestion", "antenna":
		p.Mood = clamp(p.Mood + 30)
	case "ping", "sfp", "admin", "dns", "routewrong", "dhcp", "ethernet", "module", "natfault", "vlanfault", "relayfault", "ospffault", "fiberbreak", "opticfault":
		p.Hunger = clamp(p.Hunger + 25)
	case "power", "fan", "psufault", "batteryfault", "dust":
		p.Energy = clamp(p.Energy + 35)
	case "malware", "hacker", "ram":
		p.Clean = clamp(p.Clean + 35)
	}
	p.Health = clamp(p.Health + 10)
	coins, xp := 5, 12
	if p.GameMode() == "hardcore" {
		coins += 3
		xp += 6
	}
	if p.Owned["toolbox"] && dIsPhysical(i.Kind) {
		coins += 2
	}
	if replacementFor(i.Kind) != "" && p.Stock[replacementFor(i.Kind)] > 0 {
		coins += 3
	}
	if i.Kind == "hacker" {
		coins = 10
		xp = 25
	}
	p.Coins += coins
	p.XP += xp
	p.Resolved++
	p.Incident = nil
	p.NextIncident = 120 + rand.Intn(121)
	if p.GameMode() == "relaxed" {
		p.NextIncident *= 2
	}
	if p.GameMode() == "hardcore" {
		p.NextIncident = p.NextIncident * 2 / 3
	}
	if p.Owned["watchdog"] {
		p.NextIncident += 60
	}
	if p.Owned["stabilizer"] {
		p.NextIncident += 45
	}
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
	if cmd == "repair" || cmd == "heal" || cmd == "reseat sfp" || cmd == "reseat antenna" || cmd == "restore power" {
		if part, ok := p.Hardware(); ok {
			return result("Physical repair required.", "Drag "+part.Name+" into "+part.Socket+" in Home.")
		}
		return result("Physical service only. Use SERVICE KIT in Home if needed.")
	}
	if p.Sleeping && cmd != "show power" && cmd != "diagnose" && cmd != "show faults" && cmd != "ping 8.8.8.8" {
		return result("Device shut down. Type boot.")
	}
	if p.Sleeping && cmd == "ping 8.8.8.8" {
		return result("8.8.8.8: request timed out. Device shut down.")
	}
	if r, ok := p.AdvancedCommand(cmd); ok {
		return r
	}
	if kind == "dhcp" {
		if r, ok := p.DHCPCommand(cmd); ok {
			return r
		}
	}
	if cmd == "show wifi" || cmd == "reseat antenna" || strings.HasPrefix(cmd, "wifi ") || strings.HasPrefix(cmd, "channel ") {
		return p.wifiCommand(cmd)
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
		if p.Sleeping || kind == "ping" || kind == "routewrong" || kind == "admin" || kind == "sfp" || kind == "power" || kind == "psufault" || kind == "fiberbreak" || kind == "opticfault" || kind == "ethernet" || kind == "module" {
			return result("8.8.8.8: request timed out.", "5 probes sent, 0 received.")
		}
		return result("8.8.8.8: reply (simulated) | 0% loss")
	case "reseat sfp":
		if kind == "sfp" {
			return result("Physical repair required.", "Drag the loose fiber plug into the lit SFP socket in Home.")
		}
		return result("No disconnected optical link.")
	case "show interfaces":
		if kind == "ethernet" {
			return result("LAN: DOWN | Ethernet plug disconnected")
		}
		if kind == "module" {
			return result("Expansion interface: unavailable | module loose")
		}
		if kind == "sfp" || kind == "fiberbreak" || kind == "opticfault" {
			return result("SFP: DOWN | LOS detected", "RX optical signal: absent")
		}
		if kind == "admin" && i.Step == 0 {
			return result("Gi0/0: administratively down", "Check show ip interface brief.")
		}
		if kind == "ping" || kind == "routewrong" {
			return result("SFP: UP | WAN: UP", "Check IPv4 routing table.")
		}
		if kind == "power" || kind == "psufault" || p.Sleeping {
			return result("Interfaces unavailable: power offline.")
		}
		return result("SFP: UP | WAN: UP | LAN: UP")
	case "show power":
		if p.Sleeping && kind != "power" && kind != "psufault" {
			return result(fmt.Sprintf("Shutdown | charging | power %d%%", int(p.Energy)))
		}
		if kind == "power" || kind == "psufault" {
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

	if p.Sleeping {
		return result("Boot the device first.")
	}
	if i != nil {
		d, _ := faultDef(kind)
		if d.Fix != "physical" && cmd == d.Fix && kind != "ping" && kind != "admin" && kind != "dns" && kind != "routewrong" && kind != "dhcp" {
			return result(p.resolveIncident())
		}
	}
	return result("No matching fault for that action.")
}

func dIsPhysical(kind string) bool { _, ok := hardwareParts[kind]; return ok }
