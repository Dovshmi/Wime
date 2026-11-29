package main

import (
	"math/rand"
	"strings"
	"testing"
	"time"
)

func TestShutdownChargeAndPassiveHealing(t *testing.T) {
	n := time.Now()
	p := NewPet(n)
	p.Energy = 20
	p.Health = 50
	if parseCommand("shutdown -h now").Kind != "sleep" {
		t.Fatal("shutdown parser")
	}
	p.Act("sleep", n)
	p.Tick(n.Add(60 * time.Second))
	if !p.Sleeping || p.Energy != 50 || p.Hunger != 85 || p.Health != 50 {
		t.Fatal(p)
	}
	p.Tick(n.Add(160 * time.Second))
	if p.Energy != 100 {
		t.Fatal(p.Energy)
	}
	p.Act("sleep", n.Add(160*time.Second))
	p.Tick(n.Add(220 * time.Second))
	if p.Health < 59.99 {
		t.Fatal("no passive healing", p.Health)
	}
	p.Hunger = 30
	h := p.Health
	p.Tick(n.Add(280 * time.Second))
	if p.Health != h {
		t.Fatal("heals with low stats")
	}
	p.startIncident("power")
	p.Act("sleep", n.Add(280*time.Second))
	e := p.Energy
	p.Tick(n.Add(400 * time.Second))
	if p.Energy != e {
		t.Fatal("charge without AC")
	}
	p.InstallPart("power", "UPS input")
	p.Tick(n.Add(600 * time.Second))
	if p.Energy != 100 {
		t.Fatal("no charge after reconnection")
	}
}
func TestHardwareOnlyAndService(t *testing.T) {
	n := time.Now()
	for id, part := range hardwareParts {
		p := NewPet(n)
		p.startIncident(id)
		xp := p.XP
		for _, cmd := range []string{"repair", "heal", "restore power", "reseat sfp", "reseat antenna", "physical", "wifi set 11"} {
			p.NetworkCommand(cmd)
			if p.Incident == nil {
				t.Fatal(id, cmd)
			}
		}
		p.InstallPart(id, "wrong socket")
		if p.Incident == nil {
			t.Fatal(id, "wrong drop")
		}
		p.InstallPart(id, part.Socket)
		if p.Incident != nil || p.XP != xp+12 {
			t.Fatal(id, p)
		}
		p.InstallPart(id, part.Socket)
		if p.XP != xp+12 {
			t.Fatal("duplicate reward")
		}
	}
	p := NewPet(n)
	p.Health = 40
	p.Coins = 30
	if !strings.Contains(p.StartMaintenance(n, rand.New(rand.NewSource(1))), "SERVICE:") {
		t.Fatal(p)
	}
	part, ok := p.Hardware()
	if !ok {
		t.Fatal("no part")
	}
	path := t.TempDir() + "/save.json"
	if e := p.Save(path); e != nil {
		t.Fatal(e)
	}
	q, e := LoadPet(path, n)
	if e != nil {
		t.Fatal(e)
	}
	restored, _ := q.Hardware()
	if restored != part {
		t.Fatal("part lost")
	}
	q.InstallPart(part.ID, part.Socket)
	if q.Health != 65 || q.Coins != 22 || q.XP != 0 || q.Incident != nil {
		t.Fatal(q)
	}
}
func TestNewShopRecovery(t *testing.T) {
	n := time.Now()
	a, b := NewPet(n), NewPet(n)
	a.Owned["charger"] = true
	a.Owned["supercap"] = true
	a.Energy = 10
	b.Energy = 10
	a.Sleeping = true
	b.Sleeping = true
	a.Tick(n.Add(time.Minute))
	b.Tick(n.Add(time.Minute))
	if a.Energy <= b.Energy {
		t.Fatal("charger")
	}
	a, b = NewPet(n), NewPet(n)
	a.Health = 40
	b.Health = 40
	a.Owned["healthmon"] = true
	a.Tick(n.Add(time.Minute))
	b.Tick(n.Add(time.Minute))
	if a.Health <= b.Health {
		t.Fatal("monitor")
	}
}
