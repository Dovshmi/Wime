package main

import "strings"

// Wrap terminal output without losing words or long addresses/commands.
func wrapConsole(s string, limit int) []string {
	if limit < 1 {
		return []string{s}
	}
	if s == "" {
		return []string{""}
	}
	var out []string
	for len([]rune(s)) > limit {
		r := []rune(s)
		cut := limit
		for j := limit; j > 0; j-- {
			if r[j] == ' ' {
				cut = j
				break
			}
		}
		out = append(out, string(r[:cut]))
		s = strings.TrimLeft(string(r[cut:]), " ")
	}
	return append(out, s)
}
func (p *Pet) Prompt() string {
	if p.Incident != nil {
		switch p.Incident.Mode {
		case "config":
			return "B(config)#"
		case "interface":
			return "B(config-if)#"
		case "dhcp":
			return "B(dhcp-config)#"
		}
	}
	return "Bagir#"
}
func (p *Pet) IncidentStage() string {
	if p.Incident == nil {
		return "All systems operational"
	}
	if d, ok := p.advancedFault(); ok {
		if p.Incident.Step >= len(d.Steps) {
			return "Verify the repair"
		}
		if p.Incident.Mode != "" {
			return "Configure the device"
		}
		return "Inspect the symptoms"
	}
	if p.Incident.Step > 0 {
		return "Verify the repair"
	}
	if p.Incident.Mode != "" {
		return "Configure the device"
	}
	return "Inspect the symptoms"
}
