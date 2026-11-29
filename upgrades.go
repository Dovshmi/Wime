package main

import (
	"fmt"
	"time"
)

type ShopDetail struct{ Category, Icon, Description string }

var shopDetails = map[string]ShopDetail{
	"charger":    {"Lab gear", "bolt", "50% faster shutdown charge"},
	"supercap":   {"Lab gear", "bolt", "25% faster shutdown charge"},
	"buffer":     {"Lab gear", "packet", "25% slower traffic drain"},
	"scrubber":   {"Lab gear", "shield", "25% slower cache drain"},
	"efficient":  {"Lab gear", "bolt", "25% slower power drain"},
	"healthmon":  {"Lab gear", "heart", "50% faster passive healing"},
	"workbench":  {"Lab gear", "port", "Service kit restores +10 HP"},
	"thermal":    {"Defense", "spark", "Halves fan fault heart loss"},
	"ecc":        {"Defense", "shield", "Halves memory fault HP loss"},
	"lockclip":   {"Defense", "port", "Half LAN/module fault HP loss"},
	"armor":      {"Defense", "shield", "25% less hardware HP loss"},
	"stabilizer": {"Defense", "signal", "45s more between incidents"},
	"filter":     {"Defense", "signal", "25% slower signal drain"},

	"loft": {"Themes", "house", "Classic access lab"}, "void": {"Themes", "moon", "Violet neon atmosphere"}, "forest": {"Themes", "tree", "Deep green core lab"}, "ice": {"Themes", "drop", "Glacier blue rack room"}, "sunset": {"Themes", "star", "Warm amber atmosphere"},
	"none": {"Face & LEDs", "heart", "Factory mint LEDs"}, "scarf": {"Face & LEDs", "heart", "Crimson LEDs"}, "crown": {"Face & LEDs", "crown", "Golden LEDs"}, "expressive": {"Face & LEDs", "spark", "Extra playful idle reactions"}, "neonface": {"Face & LEDs", "gem", "Violet display glow"},
	"shelf": {"Lab gear", "port", "Patch panel on the wall"}, "tunnel": {"Lab gear", "packet", "Animated cable tray"}, "lamp": {"Lab gear", "bolt", "UPS: smaller power loss"}, "fan": {"Lab gear", "snow", "25% slower cache drain"}, "monitor": {"Lab gear", "terminal", "Live diagnostic wall screen"}, "beacon": {"Lab gear", "signal", "Animated alarm beacon"}, "plant": {"Lab gear", "tree", "A tiny plant for your rack"},
	"antenna": {"Defense", "signal", "+8 link quality"}, "autochannel": {"Defense", "signal", "Unlocks wifi auto"}, "rfshield": {"Defense", "shield", "Less noise and RF heart loss"}, "analyzer": {"Defense", "signal", "Best-channel hint; less damage"}, "spares": {"Defense", "port", "Less damage from SFP faults"}, "shield": {"Defense", "shield", "Hacker theft capped at 8c"}, "scanner": {"Defense", "spark", "Reduced malware cache loss"}, "cooling": {"Defense", "drop", "25% slower power drain"}, "backup": {"Defense", "bolt", "Reduce outage heart damage"},
}
var shopCategories = []string{"Themes", "Lab gear", "Defense", "Face & LEDs"}

func (p *Pet) Equipped(id string) bool {
	return p.Room == id || p.Accessory == id || (p.Expression == id && id != "")
}

type Mission struct {
	Day                      string `json:"day"`
	Resolved, Games, Actions int
	Claimed                  bool
}

func (p *Pet) RefreshMission(now time.Time) {
	day := now.Format("2006-01-02")
	if p.Mission.Day != day {
		p.Mission = Mission{Day: day, Resolved: p.Resolved, Games: p.Games, Actions: p.Actions}
	}
}
func (p *Pet) MissionProgress() (int, int, int) {
	return min(3, max(0, p.Resolved-p.Mission.Resolved)), min(2, max(0, p.Games-p.Mission.Games)), min(5, max(0, p.Actions-p.Mission.Actions))
}
func (p *Pet) ClaimMission(now time.Time) string {
	p.RefreshMission(now)
	if p.Incident != nil && p.Incident.Kind == "hacker" {
		return "Management hijacked. Run lockout."
	}
	if p.Mission.Claimed {
		return "Daily mission already claimed."
	}
	r, g, c := p.MissionProgress()
	if r < 3 || g < 2 || c < 5 {
		return fmt.Sprintf("Daily: fixes %d/3 | games %d/2 | care %d/5", r, g, c)
	}
	p.Mission.Claimed = true
	p.Coins += 25
	p.XP += 30
	p.Log("Daily mission complete")
	return "MISSION COMPLETE: +25 coins / +30 XP"
}
