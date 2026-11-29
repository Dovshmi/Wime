package main

import (
	"path/filepath"
	"testing"
	"time"
)

func TestCareAndSave(t *testing.T) {
	n := time.Date(2026, 11, 29, 0, 0, 0, 0, time.Local)
	p := NewPet(n)
	p.Tick(n.Add(10 * time.Hour))
	if p.Hunger >= 85 {
		t.Fatal("decay")
	}
	p.Act("meal", n.Add(10*time.Hour))
	if p.Hunger < 80 || p.Coins != 25 {
		t.Fatal(p)
	}
	p.Act("sleep", n.Add(10*time.Hour))
	p.Tick(n.Add(13 * time.Hour))
	if p.Energy != 100 {
		t.Fatal(p.Energy)
	}
	p.Act("sleep", n.Add(13*time.Hour))
	p.Reward("catch", 6)
	p.Equip("scarf")
	path := filepath.Join(t.TempDir(), "pet.json")
	if e := p.Save(path); e != nil {
		t.Fatal(e)
	}
	q, e := LoadPet(path, n.Add(13*time.Hour))
	if e != nil || q.Accessory != "scarf" || q.Best != 6 || q.Sleeping {
		t.Fatal(q, e)
	}
	if e = p.Save(path); e != nil {
		t.Fatal(e)
	}
}
func TestOfflineCap(t *testing.T) {
	n := time.Now()
	p := NewPet(n)
	p.Tick(n.Add(20 * 24 * time.Hour))
	if p.Health < 10 || p.Energy < 0 || p.Hunger < 0 {
		t.Fatal(p)
	}
	if p.Days != 2 {
		t.Fatal(p.Days)
	}
}

func TestEconomyAndHealth(t *testing.T) {
	n := time.Now()
	p := NewPet(n)
	p.Coins = 0
	p.Hunger = 30
	if s := p.Act("meal", n); s != "Not enough coins." || p.Hunger != 30 {
		t.Fatal(s, p.Hunger)
	}
	p.Act("snack", n)
	if p.Hunger != 42 {
		t.Fatal(p.Hunger)
	}
	if s := p.Equip("crown"); s != "Not enough coins." || p.Owned["crown"] {
		t.Fatal(s)
	}
	p.Coins = 35
	p.Equip("crown")
	p.Equip("none")
	p.Equip("crown")
	if p.Coins != 0 || p.Accessory != "crown" {
		t.Fatal(p)
	}
	p.Hunger = 0
	p.Clean = 0
	p.Tick(n.Add(24 * time.Hour))
	if p.Health != 10 {
		t.Fatal(p.Health)
	}
	p.Hunger = 70
	p.Clean = 70
	p.Energy = 80
	p.Mood = 100
	p.Tick(n.Add(25 * time.Hour))
	if p.Health <= 10 {
		t.Fatal(p.Health)
	}
}

func TestHuntRecordAndCompatibility(t *testing.T) {
	n := time.Now()
	p := NewPet(n)
	p.Reward("hunt", 7)
	p.Reward("hunt", 2)
	if p.HuntBest != 7 || p.Games != 2 || p.Coins != 43 {
		t.Fatal(p)
	}
	path := filepath.Join(t.TempDir(), "pet.json")
	if e := p.Save(path); e != nil {
		t.Fatal(e)
	}
	q, e := LoadPet(path, n)
	if e != nil || q.HuntBest != 7 {
		t.Fatal(q, e)
	}
	// Original v1 saves omit hunt_best; loading must initialize it safely.
	old := NewPet(n)
	old.XP = 80
	old.Coins = 77
	old.Best = 5
	if e := old.Save(path); e != nil {
		t.Fatal(e)
	}
	q, e = LoadPet(path, n)
	if e != nil || q.HuntBest != 0 || q.XP != 80 || q.Coins != 77 || q.Best != 5 {
		t.Fatal(q, e)
	}
}
