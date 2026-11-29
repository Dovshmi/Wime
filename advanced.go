package main

import (
	"fmt"
	"strings"
)

type AdvancedFault struct {
	Diagnostic, Verify, Hint string
	Steps                    []string
	Evidence                 []string
	Fixed                    string
}

var advancedKinds = []string{"natfault", "vlanfault", "relayfault", "ospffault"}

func (p *Pet) advancedFault() (AdvancedFault, bool) {
	if p.Incident == nil {
		return AdvancedFault{}, false
	}
	i := p.Incident
	v := i.VLAN
	if v < 10 {
		v = 20
	}
	gw := p.gateway()
	server := strings.TrimSuffix(gw, "1") + "50"
	vstr := fmt.Sprint(v)
	switch i.Kind {
	case "natfault":
		return AdvancedFault{"show ip nat statistics", "ping client 8.8.8.8", "Inspect NAT inside/outside and overload rule.", []string{"interface gigabitethernet0/1", "ip nat inside", "exit", "interface gigabitethernet0/0", "ip nat outside", "exit", "ip nat inside source list 1 interface gigabitethernet0/0 overload"}, []string{"Inside interfaces: none", "Outside interfaces: none", "ACL 1 permits 10.0.0.0/24", "Dynamic mappings: none"}, "NAT overload configured"}, true
	case "vlanfault":
		return AdvancedFault{"show interfaces trunk", "ping client", "Check allowed VLANs on Gi0/1.", []string{"interface gigabitethernet0/1", "switchport trunk allowed vlan add " + vstr}, []string{"Gi0/1 trunking | 802.1Q", "Allowed VLANs: 1,10", "Affected customer VLAN: " + vstr}, "Customer VLAN allowed"}, true
	case "relayfault":
		return AdvancedFault{"show ip interface gigabitethernet0/1", "renew client", "Check DHCP helper on the client-facing interface.", []string{"interface gigabitethernet0/1", "ip helper-address " + server}, []string{"Gi0/1 10.0.0.1/24 up/up", "Helper address is not set", "DHCP server: " + server}, "DHCP relay installed"}, true
	case "ospffault":
		return AdvancedFault{"show ip ospf interface gigabitethernet0/0", "show ip ospf neighbor", "Inspect area mismatch on Gi0/0.", []string{"interface gigabitethernet0/0", "ip ospf 1 area 0"}, []string{"Gi0/0 up/up | Process 1 | Area 1", "Peer " + gw + " advertises Area 0", "Neighbor state: DOWN (area mismatch)"}, "OSPF area corrected"}, true
	}
	return AdvancedFault{}, false
}
func advancedCommand(c string) bool {
	for _, x := range []string{"show ip nat statistics", "show interfaces trunk", "show ip interface gigabitethernet0/1", "show ip ospf interface gigabitethernet0/0", "show ip ospf neighbor", "ping client", "ping client 8.8.8.8", "renew client", "interface gigabitethernet0/1", "ip nat inside", "ip nat outside"} {
		if c == x {
			return true
		}
	}
	for _, x := range []string{"ip nat inside source ", "switchport trunk allowed vlan add ", "ip helper-address ", "ip ospf "} {
		if strings.HasPrefix(c, x) {
			return true
		}
	}
	return false
}
func (p *Pet) AdvancedCommand(c string) ([]string, bool) {
	d, ok := p.advancedFault()
	if !ok {
		return nil, false
	}
	i := p.Incident
	r := func(s ...string) ([]string, bool) { return s, true }
	if c == "hint" {
		if i.Step >= len(d.Steps) {
			return r("Return to EXEC: end; then " + d.Verify)
		}
		if i.Mode == "" {
			return r(d.Hint, "Start with configure terminal.")
		}
		return r(d.Steps[i.Step])
	}
	if c == d.Diagnostic {
		if i.Step >= len(d.Steps) {
			return r(d.Fixed, "Verify: "+d.Verify)
		}
		return d.Evidence, true
	}
	if c == d.Verify {
		if i.Mode != "" {
			return r("Return to EXEC mode: end")
		}
		if i.Step < len(d.Steps) {
			return r("Verification failed. Inspect diagnostics.")
		}
		return r("Verification successful.", p.resolveIncident())
	}
	if c == "show ip route" && i.Kind == "natfault" {
		return r("S* 0.0.0.0/0 via "+p.gateway(), "Default route present.")
	}
	if c == "ping 8.8.8.8" {
		if i.Kind == "ospffault" && i.Step < len(d.Steps) {
			return r("Request timed out: no learned route.")
		}
		return r("Router WAN ping: !!!!! (simulated)")
	}
	if c == "configure terminal" || c == "conf t" {
		if i.Mode != "" {
			return r("Already in configuration mode.")
		}
		i.Mode = "config"
		return r("Enter configuration commands.")
	}
	if c == "end" {
		i.Mode = ""
		return r("Bagir#")
	}
	if c == "exit" && (i.Step >= len(d.Steps) || d.Steps[i.Step] != "exit") {
		if i.Mode == "interface" {
			i.Mode = "config"
		} else {
			i.Mode = ""
		}
		return r("Exited configuration level.")
	}
	if i.Step >= len(d.Steps) {
		if isLabCommand(c) || advancedCommand(c) {
			return r("Configuration complete. Verify: " + d.Verify)
		}
		return nil, false
	}
	expected := d.Steps[i.Step]
	if c == "interface g0/0" {
		c = "interface gigabitethernet0/0"
	}
	if c != expected && strings.HasPrefix(c, "interface ") && i.Mode == "config" {
		for j := i.Step - 1; j >= 0; j-- {
			if strings.HasPrefix(d.Steps[j], "interface ") {
				if d.Steps[j] == c {
					i.Mode = "interface"
					return r("Interface selected again.")
				}
				break
			}
		}
	}
	if c == expected {
		switch {
		case strings.HasPrefix(c, "interface "):
			if i.Mode != "config" {
				return r("Enter global config first.")
			}
			i.Mode = "interface"
		case c == "exit":
			if i.Mode != "interface" {
				return r("Select the interface first.")
			}
			i.Mode = "config"
		case strings.HasPrefix(c, "ip nat inside source "):
			if i.Mode != "config" {
				return r("Use global configuration mode.")
			}
		default:
			if i.Mode != "interface" {
				return r("Select the correct interface first.")
			}
		}
		i.Step++
		if i.Step == len(d.Steps) {
			return r(d.Fixed, "Return to EXEC and verify.")
		}
		return r("Configuration accepted.")
	}
	if isLabCommand(c) || advancedCommand(c) {
		return r("% Command does not match this configuration stage.", "Inspect the fault; type hint if needed.")
	}
	return nil, false
}

func init() {
	// Keep original weighted distribution at 100, reserving ten points for new physical faults.
	for j := range Faults {
		switch Faults[j].Kind {
		case "wifi", "ping", "sfp", "power", "admin":
			Faults[j].Weight -= 2
		}
	}
	Faults = append(Faults, FaultDef{"natfault", "WAN UNREACHABLE", "LAN clients have no internet.", "show ip nat statistics", "advanced", 0}, FaultDef{"vlanfault", "CUSTOMER DISCONNECTED", "A customer VLAN cannot cross the uplink.", "show interfaces trunk", "advanced", 0}, FaultDef{"relayfault", "CLIENT ADDRESS FAILURE", "Clients cannot lease addresses from remote DHCP.", "show ip interface gigabitethernet0/1", "advanced", 0}, FaultDef{"ospffault", "WAN UNREACHABLE", "Remote routes are missing.", "show ip ospf interface gigabitethernet0/0", "advanced", 0})
	for _, f := range []struct{ kind, name, part, socket, symptom string }{{"fiberbreak", "BROKEN FIBER", "Replacement fiber", "SFP socket", "Optical cable damaged."}, {"opticfault", "FAILED OPTIC", "Spare transceiver", "SFP socket", "Optical transceiver failed."}, {"psufault", "PSU FAILURE", "Power supply", "PSU bay", "Power supply failed."}, {"batteryfault", "UPS BATTERY FAILURE", "UPS battery", "Battery bay", "Backup battery failing."}, {"dust", "DUST BUILDUP", "Vent brush", "Cooling vent", "Cooling vents obstructed."}} {
		hardwareParts[f.kind] = HardwarePart{f.kind, f.part, f.socket}
		Faults = append(Faults, FaultDef{f.kind, f.name, f.symptom, "Drag the workshop part to its socket.", "physical", 2})
	}
	commandList = append(commandList, "career", "inventory", "achievements", "mode noc", "mode work", "mode relaxed", "mode hardcore", "play exam", "play packet", "play acl", "play cable", "play vlan", "ping client 8.8.8.8", "show ip nat statistics", "show interfaces trunk", "show ip ospf neighbor", "show ip interface gigabitethernet0/1", "show ip ospf interface gigabitethernet0/0")
	for _, s := range supplies {
		commandList = append(commandList, "buy "+s.ID)
	}
}
