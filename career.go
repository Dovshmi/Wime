package main

import (
	"fmt"
	"strings"
)

var careerNames = []string{"Trainee", "Technical Support", "Network Technician", "NOC Operator", "NOC Specialist", "Network Engineer", "Senior Engineer", "Network Architect"}
var careerThresholds = []int{0, 100, 300, 600, 1000, 1800, 3000, 5000}

func (p *Pet) CareerXP() int { return p.Resolved*20 + p.Games*10 }
func (p *Pet) CareerIndex() int {
	n := 0
	for i, v := range careerThresholds {
		if p.CareerXP() >= v {
			n = i
		}
	}
	return n
}
func (p *Pet) CareerRank() string { return careerNames[p.CareerIndex()] }
func (p *Pet) GameMode() string {
	switch p.Mode {
	case "relaxed", "hardcore", "work":
		return p.Mode
	}
	return "noc"
}
func (p *Pet) SetMode(s string) string {
	switch s {
	case "relaxed", "noc", "hardcore", "work":
		p.Mode = s
		return "Mode: " + s
	}
	return "Modes: relaxed / noc / hardcore / work"
}
func (p *Pet) Achievements() []string {
	a := []string{}
	if p.Resolved >= 1 {
		a = append(a, "First response")
	}
	if p.Resolved >= 10 {
		a = append(a, "Incident specialist")
	}
	if p.Games >= 5 {
		a = append(a, "Academy regular")
	}
	if p.Level() >= 5 {
		a = append(a, "Access engineer")
	}
	if p.Level() == 11 {
		a = append(a, "Core champion")
	}
	if p.CareerIndex() >= 5 {
		a = append(a, "Network engineer")
	}
	return a
}
func (p *Pet) CareerReport() []string {
	s := []string{fmt.Sprintf("%s | %d career XP", p.CareerRank(), p.CareerXP())}
	if i := p.CareerIndex() + 1; i < len(careerNames) {
		s = append(s, fmt.Sprintf("Next: %s at %d", careerNames[i], careerThresholds[i]))
	}
	a := p.Achievements()
	if len(a) == 0 {
		s = append(s, "No badges yet.")
	} else {
		s = append(s, "Badges: "+strings.Join(a, ", "))
	}
	return s
}
func (p *Pet) Dialogue(ms int64) string {
	if p.Sleeping {
		return "Recharging... zzz"
	}
	if p.Incident != nil {
		if _, ok := p.Hardware(); ok {
			return "My parts need a little help!"
		}
		return "Something's wrong. Can you check?"
	}
	if p.Energy < 35 {
		return "Could we shut down for a bit?"
	}
	if p.Health < 65 {
		return "A healthy network helps me recover."
	}
	if p.Hunger < 40 {
		return "More packets, please!"
	}
	return []string{"All links stable. Nice work!", "One day I'll be a core router!", "Packets make me happy.", "You're my favorite engineer."}[int(ms/18000)%4]
}

type Supply struct {
	ID, Name string
	Price    int
}

var supplies = []Supply{{"fiber", "Spare fiber", 8}, {"psu", "Spare PSU", 12}, {"optic", "Spare SFP", 10}, {"battery", "UPS battery", 10}, {"brush", "Vent brush", 4}}

func supplyFor(id string) (Supply, bool) {
	for _, s := range supplies {
		if s.ID == id {
			return s, true
		}
	}
	return Supply{}, false
}
func (p *Pet) BuySupply(id string) string {
	if p.Incident != nil && p.Incident.Kind == "hacker" {
		return "Management hijacked. Run lockout."
	}
	s, ok := supplyFor(id)
	if !ok {
		return "Unknown supply."
	}
	if p.Coins < s.Price {
		return "Not enough coins."
	}
	if p.Stock == nil {
		p.Stock = map[string]int{}
	}
	if p.Stock[id] >= 99 {
		return "Stock full."
	}
	p.Coins -= s.Price
	p.Stock[id]++
	return fmt.Sprintf("Stored %s | stock %d", s.Name, p.Stock[id])
}
func (p *Pet) Inventory() []string {
	a := []string{"SPARE PARTS / buy <part>"}
	for _, s := range supplies {
		a = append(a, fmt.Sprintf("%s x%d | %dc | %s", s.ID, p.Stock[s.ID], s.Price, s.Name))
	}
	return a
}
func replacementFor(kind string) string {
	return map[string]string{"fiberbreak": "fiber", "psufault": "psu", "opticfault": "optic", "batteryfault": "battery", "dust": "brush"}[kind]
}
func (p *Pet) consumeReplacement(kind string) {
	id := replacementFor(kind)
	if id == "" {
		return
	}
	if p.Stock[id] > 0 {
		p.Stock[id]--
		p.Log("Used spare: " + id)
		return
	}
	p.Log("Recovered workshop spare: " + id)
}

var rankRequirements = map[string]int{"dualwan": 2, "telemetry": 3, "watchdog": 2, "diagnostics": 1, "backupcfg": 1, "generator": 2, "opticalmeter": 1, "toolbox": 0}

func init() {
	extras := []struct {
		id, name, icon, desc string
		price                int
	}{{"dualwan", "Secondary WAN", "signal", "25% slower traffic drain", 65}, {"telemetry", "Telemetry license", "heart", "25% faster health recovery", 75}, {"watchdog", "NOC watchdog", "terminal", "60s more between incidents", 55}, {"diagnostics", "Diagnostics suite", "shield", "10% less incident damage", 50}, {"backupcfg", "Config backup", "port", "25% slower cache drain", 40}, {"generator", "Backup generator", "bolt", "Less outage power loss", 80}, {"opticalmeter", "Optical power meter", "signal", "Less optical damage", 35}, {"toolbox", "Technician toolbox", "port", "Bonus hardware reward", 25}}
	for _, x := range extras {
		Items = append(Items, Item{x.id, x.name, "furniture", x.price})
		shopDetails[x.id] = ShopDetail{"Defense", x.icon, x.desc}
		commandList = append(commandList, "buy "+x.id)
	}
	for _, s := range supplies {
		Items = append(Items, Item{s.ID, s.Name, "supply", s.Price})
		shopDetails[s.ID] = ShopDetail{"Spares", "port", "Consumable replacement"}
	}
	shopCategories = append(shopCategories, "Spares")
}
