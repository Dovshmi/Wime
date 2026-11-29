package main

// Mood priority: power, security, fault, active feedback, needs and idle.
func (p *Pet) Face(anim string, ms int64) string {
	if p.Sleeping {
		return "sleep"
	}
	if p.Incident != nil {
		switch p.Incident.Kind {
		case "power", "psufault":
			return "panicked"
		case "hacker":
			return "scared"
		case "malware":
			return "hurt"
		case "wifi", "army", "appliance", "congestion":
			return "angry"
		case "antenna", "fan", "ram", "module", "ethernet", "fiberbreak", "opticfault", "batteryfault", "dust":
			return "frustrated"
		default:
			if p.Health < 25 {
				return "critical"
			}
			return "worried"
		}
	}
	switch anim {
	case "win":
		return "excited"
	case "snack", "meal":
		return "eating"
	case "wash":
		return "smug"
	case "heal":
		return "relieved"
	case "pet":
		return "love"
	case "sleep":
		return "boot"
	case "thinking":
		return "thinking"
	case "lose":
		return "disappointed"
	}
	if p.Health < 25 {
		return "critical"
	}
	if p.Health < 40 {
		return "hurt"
	}
	if p.Energy < 30 {
		return "tired"
	}
	if p.Hunger < 30 {
		return "hungry"
	}
	if p.Mood < 35 {
		return "sad"
	}
	if p.Clean < 30 {
		return "annoyed"
	}
	if p.Expression == "expressive" && ms%14000 > 12500 {
		return "wink"
	}
	if ms%19000 > 17200 {
		return "smug"
	}
	if ms%9600 > 8700 {
		return "curious"
	}
	return "happy"
}
