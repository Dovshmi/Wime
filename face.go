package main

// Mood priority: power, security, fault, active feedback, needs and idle.
func (p *Pet) Face(anim string, ms int64) string {
	if p.Sleeping {
		return "sleep"
	}
	if p.Incident != nil {
		switch p.Incident.Kind {
		case "power":
			return "dizzy"
		case "hacker":
			return "scared"
		case "malware":
			return "sick"
		case "wifi", "army":
			return "annoyed"
		default:
			return "worried"
		}
	}
	switch anim {
	case "win":
		return "excited"
	case "snack", "meal":
		return "eating"
	case "wash":
		return "happy"
	case "heal":
		return "relieved"
	case "pet":
		return "happy"
	}
	if p.Health < 40 {
		return "sick"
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
	if ms%9600 > 8700 {
		return "curious"
	}
	if ms%3700 < 140 {
		return "blink"
	}
	return "happy"
}
