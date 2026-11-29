package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"time"
)

type Pet struct {
	Mode         string          `json:"game_mode,omitempty"`
	Stock        map[string]int  `json:"stock,omitempty"`
	Expression   string          `json:"expression,omitempty"`
	Mission      Mission         `json:"mission"`
	Channel      int             `json:"channel"`
	Incident     *Incident       `json:"incident,omitempty"`
	NextIncident int             `json:"next_incident"`
	Resolved     int             `json:"resolved"`
	Version      int             `json:"version"`
	Born         int64           `json:"born"`
	Updated      int64           `json:"updated"`
	Hunger       float64         `json:"fullness"`
	Mood         float64         `json:"mood"`
	Energy       float64         `json:"energy"`
	Clean        float64         `json:"cleanliness"`
	Health       float64         `json:"health"`
	Coins        int             `json:"coins"`
	XP           int             `json:"xp"`
	Sleeping     bool            `json:"sleeping"`
	Owned        map[string]bool `json:"owned"`
	Room         string          `json:"room"`
	Accessory    string          `json:"accessory"`
	Actions      int             `json:"actions"`
	Games        int             `json:"games"`
	CCNABests    map[string]int  `json:"ccna_bests,omitempty"`
	SubnetBest   int             `json:"subnet_best,omitempty"`
	TypingBest   int             `json:"typing_best,omitempty"`
	Best         int             `json:"best"`
	MemoryBest   int             `json:"memory_best"`
	DodgeBest    int             `json:"dodge_best,omitempty"`
	HuntBest     int             `json:"hunt_best,omitempty"`
	Days         int             `json:"days"`
	LastDay      string          `json:"last_day"`
	LastPet      int64           `json:"last_pet"`
	Events       []string        `json:"events"`
}

func NewPet(now time.Time) Pet {
	return Pet{Mission: Mission{Day: now.Format("2006-01-02")}, Channel: 6, NextIncident: 90, Version: 1, Born: now.Unix(), Updated: now.Unix(), Hunger: 85, Mood: 85, Energy: 90, Clean: 90, Health: 100, Coins: 30, Owned: map[string]bool{"loft": true, "none": true}, Room: "loft", Accessory: "none", Days: 1, LastDay: now.Format("2006-01-02"), Events: []string{"HT router booted. Welcome to the lab!"}}
}
func clamp(v float64) float64 { return math.Max(0, math.Min(100, v)) }
func (p *Pet) Level() int     { return p.Device().Level }
func (p *Pet) Stage() string  { return p.Device().Name }
func (p *Pet) State() string {
	if p.Sleeping {
		return "shutdown"
	}
	if p.Health < 40 {
		return "fault"
	}
	if p.Hunger < 30 {
		return "low traffic"
	}
	if p.Energy < 25 {
		return "low power"
	}
	if p.Clean < 30 {
		return "cache full"
	}
	if p.Mood < 35 {
		return "weak signal"
	}
	if p.Mood > 80 {
		return "online"
	}
	return "idle"
}
func (p *Pet) Log(s string) {
	p.Events = append([]string{s}, p.Events...)
	if len(p.Events) > 8 {
		p.Events = p.Events[:8]
	}
}
func (p *Pet) Tick(now time.Time) {
	if p.Updated <= 0 {
		p.Updated = now.Unix()
		return
	}
	elapsed := now.Unix() - p.Updated
	if elapsed <= 0 {
		return
	}
	p.Updated = now.Unix()
	hours := math.Min(float64(elapsed)/3600, 24) // offline safety cap
	for hours > 0 {
		h := math.Min(hours, 0.25)
		hours -= h
		if p.Sleeping {
			if p.Incident == nil || (p.Incident.Kind != "power" && p.Incident.Kind != "psufault") {
				rate := 1800.0 // +1% every 2 seconds; battery upgrades accelerate charging
				if p.Owned["charger"] {
					rate *= 1.5
				}
				if p.Owned["supercap"] {
					rate *= 1.25
				}
				p.Energy = clamp(p.Energy + rate*h)
			}
			continue
		}
		factor := 1.0
		switch p.GameMode() {
		case "relaxed":
			factor = .5
		case "work":
			factor = .15
		case "hardcore":
			factor = 1.5
		}
		trafficRate := 3.5 * factor
		if p.Owned["dualwan"] {
			trafficRate *= .75
		}
		if p.Owned["buffer"] {
			trafficRate *= .75
		}
		p.Hunger = clamp(p.Hunger - trafficRate*h)
		cacheRate := 2.5 * factor
		if p.Owned["backupcfg"] {
			cacheRate *= .75
		}
		if p.Owned["scrubber"] {
			cacheRate *= .75
		}
		if p.Owned["fan"] {
			cacheRate *= .75
		}
		p.Clean = clamp(p.Clean - cacheRate*h)
		powerRate := 3.0 * factor
		if p.Owned["cooling"] {
			powerRate *= .75
		}
		if p.Owned["efficient"] {
			powerRate *= .75
		}
		p.Energy = clamp(p.Energy - powerRate*h)
		signalRate := 3.0 * factor
		if p.Owned["filter"] {
			signalRate *= .75
		}
		p.Mood = clamp(p.Mood - signalRate*h)
		if p.Hunger < 20 || p.Clean < 20 || p.Energy < 12 {
			p.Health = math.Max(10, p.Health-5*h)
		} else if p.Recovering() {
			rate := 600.0 // one heart per minute
			if p.Owned["telemetry"] {
				rate *= 1.25
			}
			if p.Owned["healthmon"] {
				rate *= 1.5
			}
			p.Health = clamp(p.Health + rate*h)
		}
	}
	p.RefreshMission(now)
	day := now.Format("2006-01-02")
	if day != p.LastDay {
		p.LastDay = day
		p.Days++
		p.Coins += 8
		p.Log("Daily gift: +8 coins")
	}
}
func (p *Pet) Act(action string, now time.Time) string {
	p.Tick(now)
	if p.Incident != nil && p.Incident.Kind == "hacker" {
		return "Management hijacked. Run lockout."
	}
	if action == "sleep" {
		p.Sleeping = !p.Sleeping
		if p.Sleeping {
			p.Log("Device shut down")
			return "Shutdown complete. Charging while off."
		}
		return "Boot complete. Device online."
	}
	if p.Sleeping {
		return "Boot the device first."
	}
	switch action {
	case "snack":
		if p.Hunger >= 95 {
			return "Packet buffer is full."
		}
		p.Hunger = clamp(p.Hunger + 12)
		p.Mood = clamp(p.Mood + 2)
		p.XP += 1
	case "meal":
		if p.Hunger >= 90 {
			return "Packet buffer is full."
		}
		if p.Coins < 5 {
			return "Not enough coins."
		}
		p.Coins -= 5
		p.Hunger = clamp(p.Hunger + 35)
		p.Mood = clamp(p.Mood + 5)
		p.XP += 5
	case "wash":
		if p.Clean >= 95 {
			return "Cache is already clear."
		}
		p.Clean = clamp(p.Clean + 45)
		p.Mood = clamp(p.Mood + 4)
		p.XP += 4
	case "pet":
		if p.Incident != nil && (p.Incident.Kind == "ping" || p.Incident.Kind == "sfp" || p.Incident.Kind == "power" || isRF(p.Incident.Kind)) {
			return "Link fault. Run diagnose."
		}
		if p.Mood >= 99 {
			return "Signal is already optimal."
		}
		if now.Unix()-p.LastPet < 20 {
			return "Wait 20s before another ping."
		}
		p.LastPet = now.Unix()
		p.Mood = clamp(p.Mood + 12)
		p.XP += 2
	case "heal":
		return "Physical service only. Click SERVICE KIT in Home."
	default:
		return "Unknown action."
	}
	p.Actions++
	switch action {
	case "snack":
		return "Packet received. Buffer replenished."
	case "meal":
		return "Traffic burst received."
	case "wash":
		return "Cache flushed."
	case "pet":
		return "PING reply: signal improved."
	}
	return "Done."
}
func (p *Pet) CanPlay() bool {
	return !p.Sleeping && (p.Incident == nil || (p.Incident.Kind != "hacker" && p.Incident.Kind != "power" && p.Incident.Kind != "psufault")) && p.Energy >= 15 && p.Hunger >= 15 && p.Health >= 20
}
func (p *Pet) Reward(game string, score int) string {
	p.Energy = clamp(p.Energy - 12)
	p.Hunger = clamp(p.Hunger - 8)
	p.Mood = clamp(p.Mood + 18)
	p.Clean = clamp(p.Clean - 5)
	p.Games++
	p.ccnaRecord(game, score)
	coins := 2 + score
	xp := 4 + score
	p.Coins += coins
	p.XP += xp
	if game == "catch" && score > p.Best {
		p.Best = score
	}
	if game == "memory" && score > p.MemoryBest {
		p.MemoryBest = score
	}
	if game == "dodge" && score > p.DodgeBest {
		p.DodgeBest = score
	}
	if game == "hunt" && score > p.HuntBest {
		p.HuntBest = score
	}
	if game == "subnet" && score > p.SubnetBest {
		p.SubnetBest = score
	}
	if game == "typing" && score > p.TypingBest {
		p.TypingBest = score
	}
	s := fmt.Sprintf("Score %d  |  +%d coins  +%d XP", score, coins, xp)
	p.Log(s)
	return s
}

type Item struct {
	ID, Name, Kind string
	Price          int
}

var Items = []Item{{"loft", "Access lab", "room", 0}, {"void", "Neon NOC", "room", 22}, {"forest", "Core lab", "room", 28}, {"none", "Stock chassis", "accessory", 0}, {"scarf", "Crimson LED", "accessory", 18}, {"crown", "Gold LED", "accessory", 35}, {"shelf", "Patch panel", "furniture", 24}, {"tunnel", "Cable tray", "furniture", 32}, {"lamp", "UPS module", "furniture", 20},
	{"ice", "Glacier lab", "room", 35}, {"sunset", "Amber lab", "room", 38},
	{"fan", "Cooling fan", "furniture", 25}, {"monitor", "NOC monitor", "furniture", 30}, {"beacon", "Alarm beacon", "furniture", 18}, {"plant", "Rack plant", "furniture", 12},
	{"analyzer", "RF analyzer", "furniture", 42}, {"spares", "Spare optics", "furniture", 32}, {"shield", "Security module", "furniture", 60}, {"scanner", "Malware scanner", "furniture", 45}, {"cooling", "Precision cooling", "furniture", 40}, {"backup", "Battery bank", "furniture", 55},
	{"antenna", "High-gain antenna", "furniture", 35}, {"autochannel", "Smart channel module", "furniture", 55}, {"rfshield", "RF shielding", "furniture", 45},
	{"expressive", "Playful face", "expression", 28}, {"neonface", "Neon face", "expression", 32},
	{"charger", "Fast charger", "furniture", 42},
	{"supercap", "Supercapacitor", "furniture", 65},
	{"buffer", "Packet buffer", "furniture", 30},
	{"scrubber", "Cache scrubber", "furniture", 38},
	{"efficient", "Efficient PSU", "furniture", 48},
	{"healthmon", "Health monitor", "furniture", 45},
	{"workbench", "Service bench", "furniture", 50},
	{"thermal", "Thermal sensor", "furniture", 35},
	{"ecc", "ECC memory", "furniture", 45},
	{"lockclip", "Locking connectors", "furniture", 32},
	{"armor", "Rugged chassis", "furniture", 75},
	{"stabilizer", "Link stabilizer", "furniture", 60},
	{"filter", "RF filter", "furniture", 40}}

func (p *Pet) Equip(id string) string {
	if p.Incident != nil && p.Incident.Kind == "hacker" {
		return "Management hijacked. Run lockout."
	}
	if _, ok := supplyFor(id); ok {
		return p.BuySupply(id)
	}
	for _, i := range Items {
		if i.ID != id {
			continue
		}
		if !p.Owned[id] {
			if req := rankRequirements[id]; p.CareerIndex() < req {
				return "Requires " + careerNames[req]
			}
			if p.Coins < i.Price {
				return "Not enough coins."
			}
			p.Coins -= i.Price
			p.Owned[id] = true
			p.Log("Unlocked: " + i.Name)
		}
		if i.Kind == "room" {
			p.Room = id
		} else if i.Kind == "expression" {
			p.Expression = id
		} else if i.Kind == "furniture" {
			return "Placed: " + i.Name
		} else {
			p.Accessory = id
		}
		return "Equipped: " + i.Name
	}
	return "Unknown item."
}
func SavePath() string {
	base, err := os.UserConfigDir()
	if err != nil || base == "" {
		base = "."
	}
	return filepath.Join(base, "Bagir", "network.json")
}
func LoadPet(path string, now time.Time) (Pet, error) {
	p := NewPet(now)
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return p, nil
	}
	if err != nil {
		return p, err
	}
	p.Mission = Mission{} // old saves must start with current counter baselines
	if err = json.Unmarshal(b, &p); err != nil {
		return NewPet(now), err
	}
	if p.Version != 1 || p.Born <= 0 || p.Updated <= 0 {
		return NewPet(now), fmt.Errorf("unsupported save")
	}
	if p.Owned == nil {
		p.Owned = map[string]bool{}
	}
	p.RefreshMission(now)
	p.Owned["loft"] = true
	p.Owned["none"] = true
	for _, v := range []*float64{&p.Hunger, &p.Mood, &p.Energy, &p.Clean, &p.Health} {
		*v = clamp(*v)
	}
	p.InitIncidents()
	p.Tick(now)
	return p, nil
}
func (p *Pet) Save(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err = os.WriteFile(tmp, b, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
