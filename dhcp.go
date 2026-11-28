package main

import "strings"

func isDHCPCommand(c string) bool {
	return c == "show ip dhcp pool" || c == "show ip dhcp binding" || c == "renew client" || strings.HasPrefix(c, "ip dhcp pool ") || strings.HasPrefix(c, "network ") || strings.HasPrefix(c, "default-router ")
}
func (p *Pet) dhcpHint() string {
	i := p.Incident
	switch i.Mode {
	case "":
		if i.Step > 0 {
			return "renew client (simulated client lease request)"
		}
		return "show ip dhcp pool; configure terminal"
	case "config":
		return "ip dhcp pool BAGIR"
	case "dhcp":
		if !i.DHCPNetwork {
			return "network 10.0.0.0 255.255.255.0"
		}
		if i.Step == 0 {
			return "default-router 10.0.0.1"
		}
		return "end"
	}
	return "end"
}
func (p *Pet) DHCPCommand(c string) ([]string, bool) {
	i := p.Incident
	r := func(s ...string) ([]string, bool) { return s, true }
	switch c {
	case "configure terminal", "conf t":
		i.Mode = "config"
		return r("Enter configuration commands.")
	case "end":
		i.Mode = ""
		return r("Bagir#")
	case "exit":
		if i.Mode == "dhcp" {
			i.Mode = "config"
		} else {
			i.Mode = ""
		}
		return r("Exited configuration level.")
	case "show ip dhcp pool":
		if i.Step > 0 {
			return r("Pool BAGIR | 10.0.0.0/24", "Default router: 10.0.0.1")
		}
		return r("No complete DHCP pool configured.", "LAN: 10.0.0.1/24")
	case "show ip dhcp binding":
		return r("No active client lease. Request a renewal.")
	case "renew client":
		if i.Mode != "" {
			return r("Return to EXEC mode: end")
		}
		if i.Step == 0 {
			return r("DHCPDISCOVER: no DHCPOFFER received.")
		}
		return r("DHCPACK: 10.0.0.10/24", p.resolveIncident())
	case "ip dhcp pool bagir":
		if i.Mode != "config" {
			return r("Enter configure terminal first.")
		}
		i.Mode = "dhcp"
		return r("Pool BAGIR selected.")
	case "network 10.0.0.0 255.255.255.0":
		if i.Mode != "dhcp" {
			return r("Select a DHCP pool first.")
		}
		i.DHCPNetwork = true
		return r("Pool network configured.")
	case "default-router 10.0.0.1":
		if i.Mode != "dhcp" || !i.DHCPNetwork {
			return r("Configure the pool network first.")
		}
		i.Step = 1
		return r("Default gateway configured. Verify the lease.")
	case "show running-config":
		out := []string{"interface Gi0/1", " ip address 10.0.0.1 255.255.255.0"}
		if i.DHCPNetwork {
			out = append(out, "ip dhcp pool BAGIR", " network 10.0.0.0 255.255.255.0")
		}
		if i.Step > 0 {
			out = append(out, " default-router 10.0.0.1")
		}
		return r(out...)
	}
	if isDHCPCommand(c) {
		return r("% Invalid DHCP pool, network or gateway.")
	}
	return nil, false
}
