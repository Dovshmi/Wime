package main

import (
	"fmt"
	"net/netip"
	"strings"
)

// An IOS-style sandbox for configuration practice, independent of the pet model.
// Never opens sockets, launches commands, or changes the host configuration.
func isLabCommand(c string) bool {
	switch c {
	case "show ip route", "show ip interface brief", "show running-config", "show ip dns", "show hosts", "configure terminal", "conf t", "end", "exit", "interface gigabitethernet0/0", "interface g0/0", "no shutdown", "no shut", "ping gateway", "ping example.com", "hint":
		return true
	}
	if strings.HasPrefix(c, "ping ") && c != "ping 8.8.8.8" {
		a, e := netip.ParseAddr(strings.TrimPrefix(c, "ping "))
		return e == nil && a.Is4()
	}
	return strings.HasPrefix(c, "ip route ") || strings.HasPrefix(c, "ip name-server ")
}
func (p *Pet) gateway() string {
	if p.Incident != nil && p.Incident.Gateway != "" {
		return p.Incident.Gateway
	}
	return "192.168.10.1"
}
func (p *Pet) labHint() string {
	i := p.Incident
	if i == nil {
		return "No active incident."
	}
	gw := p.gateway()
	switch i.Kind {
	case "ping":
		if i.Step == 0 {
			if i.Mode == "interface" {
				return "exit (return to global config)"
			}
			if i.Mode == "" {
				return "Check show ip route; configure terminal"
			}
			return "ip route 0.0.0.0 0.0.0.0 " + gw
		}
		if i.Mode != "" {
			return "end"
		}
		return "ping 8.8.8.8 to verify"
	case "admin":
		if i.Step == 0 {
			switch i.Mode {
			case "":
				return "show ip interface brief; configure terminal"
			case "config":
				return "interface gigabitethernet0/0"
			default:
				return "no shutdown"
			}
		}
		if i.Mode != "" {
			return "end"
		}
		return "ping 8.8.8.8 to verify"
	case "dns":
		if i.Step == 0 {
			if i.Mode == "interface" {
				return "exit (return to global config)"
			}
			if i.Mode == "" {
				return "show hosts; configure terminal"
			}
			return "ip name-server 8.8.8.8"
		}
		if i.Mode != "" {
			return "end"
		}
		return "ping example.com to verify"
	default:
		d, _ := faultDef(i.Kind)
		return d.Hint
	}
}
func (p *Pet) LabCommand(c string) []string {
	i := p.Incident
	kind := ""
	if i != nil {
		kind = i.Kind
	}
	gw := p.gateway()
	mode := ""
	fixed := false
	if i != nil {
		mode = i.Mode
		fixed = i.Step > 0
	}
	r := func(s ...string) []string { return s }
	if c == "hint" {
		return r(p.labHint())
	}
	if p.Sleeping || kind == "power" {
		return r("Console offline. Restore power / boot.")
	}
	if kind == "hacker" {
		return r("Management hijacked. Run lockout.")
	}
	if c == "show ip route" {
		connected := "C " + strings.TrimSuffix(gw, "1") + "0/24 via Gi0/0"
		if kind == "sfp" || kind == "admin" && !fixed {
			return r("C 10.0.0.0/24 via Gi0/1", "Gateway of last resort is not set")
		}
		if kind == "ping" && !fixed {
			return r(connected, "Gateway of last resort is not set", "WAN next hop: "+gw)
		}
		return r(connected, "S* 0.0.0.0/0 via "+gw)
	}
	if c == "show ip interface brief" {
		state := "up / up"
		if kind == "admin" && !fixed {
			state = "administratively down / down"
		}
		if kind == "sfp" {
			state = "down / down"
		}
		return r("Gi0/0: "+state, "Gi0/1: up / up")
	}
	if c == "show ip dns" || c == "show hosts" {
		if kind == "dns" && !fixed {
			return r("No name server configured.", "Numeric IP connectivity available.")
		}
		return r("Name server: 8.8.8.8")
	}
	if c == "show running-config" {
		out := []string{"interface GigabitEthernet0/0"}
		if kind == "admin" && !fixed {
			out = append(out, " shutdown")
		} else {
			out = append(out, " no shutdown")
		}
		if kind != "ping" || fixed {
			out = append(out, "ip route 0.0.0.0 0.0.0.0 "+gw)
		}
		if kind != "dns" || fixed {
			out = append(out, "ip name-server 8.8.8.8")
		}
		return out
	}
	if c == "ping gateway" || c == "ping "+gw {
		if kind == "admin" && !fixed || kind == "sfp" {
			return r("Gateway: request timed out.")
		}
		return r("Gateway " + gw + ": !!!!! (0% loss)")
	}
	if c == "ping example.com" {
		if kind == "dns" && !fixed {
			return r("% Unknown host / DNS lookup failed.")
		}
		if kind == "dns" && fixed {
			if mode != "" {
				return r("Return to EXEC mode: end")
			}
			return r("example.com: !!!!!", p.resolveIncident())
		}
		if kind == "ping" && !fixed || kind == "admin" && !fixed || kind == "sfp" {
			return r("Request timed out.")
		}
		return r("example.com: !!!!! (simulated)")
	}
	if strings.HasPrefix(c, "ping ") {
		return r("No simulated host at that address.")
	}
	if kind != "ping" && kind != "admin" && kind != "dns" {
		return r("No active configuration lab. Type diagnose.")
	}
	switch c {
	case "configure terminal", "conf t":
		i.Mode = "config"
		return r("Enter configuration commands.", "Bagir(config)#")
	case "end":
		i.Mode = ""
		return r("Bagir#")
	case "exit":
		if mode == "interface" {
			i.Mode = "config"
		} else {
			i.Mode = ""
		}
		return r("Exited configuration level.")
	case "interface gigabitethernet0/0", "interface g0/0":
		if mode != "config" {
			return r("Enter configure terminal first.")
		}
		i.Mode = "interface"
		return r("Bagir(config-if)#")
	case "no shutdown", "no shut":
		if mode != "interface" {
			return r("Select interface GigabitEthernet0/0 first.")
		}
		if kind != "admin" {
			return r("Interface already enabled.")
		}
		i.Step = 1
		return r("%LINK-3-UPDOWN: Gi0/0 up", "Run end, then verify connectivity.")
	}
	if strings.HasPrefix(c, "ip route ") {
		if mode != "config" {
			return r("Enter configure terminal first.")
		}
		if kind != "ping" {
			return r("Existing default route is correct.")
		}
		if c != "ip route 0.0.0.0 0.0.0.0 "+gw {
			return r("% Invalid route or next hop.", "Check show ip route and gateway.")
		}
		i.Step = 1
		return r("Static default route installed.", "Run end, then verify connectivity.")
	}
	if strings.HasPrefix(c, "ip name-server ") {
		if mode != "config" {
			return r("Enter configure terminal first.")
		}
		if kind != "dns" {
			return r("DNS already configured.")
		}
		if c != "ip name-server 8.8.8.8" {
			return r("Lab requires resolver 8.8.8.8.")
		}
		i.Step = 1
		return r("Name server configured.", "Run end, then ping example.com.")
	}
	return r(fmt.Sprintf("Unknown lab command: %s", c))
}
