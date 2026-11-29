package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"
)

func TestMarketAndUpgrades(t *testing.T) {
	n := time.Now()
	p := NewPet(n)
	p.Coins = 3000
	p.Resolved = 250
	for _, it := range Items {
		if shopDetails[it.ID].Category == "" {
			t.Fatal(it.ID)
		}
		if it.Kind == "supply" {
			continue
		}
		before := p.Coins
		p.Equip(it.ID)
		if !p.Owned[it.ID] {
			t.Fatal(it.ID)
		}
		again := p.Coins
		p.Equip(it.ID)
		if p.Coins != again || before-p.Coins > it.Price {
			t.Fatal("duplicate payment", it.ID)
		}
	}
	if p.Expression != "neonface" || p.Accessory != "crown" || p.Room != "sunset" {
		t.Fatal("equip slots")
	}
	for _, v := range []struct {
		kind  string
		check func(Pet, Pet) bool
	}{{"wifi", func(a, b Pet) bool { return a.Mood > b.Mood }}, {"sfp", func(a, b Pet) bool { return a.Hunger > b.Hunger && a.Health > b.Health }}, {"power", func(a, b Pet) bool { return a.Energy > b.Energy && a.Health > b.Health }}, {"malware", func(a, b Pet) bool { return a.Clean > b.Clean }}, {"hacker", func(a, b Pet) bool { return a.Incident.Stolen == 2 && b.Incident.Stolen == 4 }}} {
		a, b := p, NewPet(n)
		a.startIncident(v.kind)
		b.startIncident(v.kind)
		if !v.check(a, b) {
			t.Fatal(v.kind)
		}
	}
	a, b := p, NewPet(n)
	a.Tick(n.Add(time.Hour))
	b.Tick(n.Add(time.Hour))
	if a.Energy <= b.Energy || a.Clean <= b.Clean {
		t.Fatal("decay modifiers")
	}
}
func TestMissionPersistenceAndRollover(t *testing.T) {
	n := time.Date(2026, 11, 29, 8, 0, 0, 0, time.Local)
	p := NewPet(n)
	if strings.Contains(p.ClaimMission(n), "COMPLETE") {
		t.Fatal("early reward")
	}
	p.Resolved += 3
	p.Games += 2
	p.Actions += 5
	coins, xp := p.Coins, p.XP
	if !strings.Contains(p.ClaimMission(n), "COMPLETE") || p.Coins != coins+25 || p.XP != xp+30 {
		t.Fatal(p)
	}
	path := t.TempDir() + "/save.json"
	if e := p.Save(path); e != nil {
		t.Fatal(e)
	}
	q, e := LoadPet(path, n)
	if e != nil || !q.Mission.Claimed {
		t.Fatal(q, e)
	}
	q.ClaimMission(n)
	if q.Coins != p.Coins {
		t.Fatal("duplicate reward")
	}
	q.RefreshMission(n.Add(24 * time.Hour))
	r, g, c := q.MissionProgress()
	if r+g+c != 0 || q.Mission.Claimed {
		t.Fatal("rollover")
	}
	b, _ := json.Marshal(p)
	var old map[string]any
	json.Unmarshal(b, &old)
	delete(old, "mission")
	b, _ = json.Marshal(old)
	os.WriteFile(path, b, 0600)
	q, e = LoadPet(path, n)
	r, g, c = q.MissionProgress()
	if e != nil || r+g+c != 0 {
		t.Fatal("legacy baseline", q, e)
	}
}
