package main

import (
	"math/rand"
	"strings"
	"testing"
	"time"
)

func TestAdvancedWorkflow(t *testing.T) {
	for _, k := range advancedKinds {
		p := NewPet(time.Now())
		p.startIncident(k)
		d, _ := p.advancedFault()
		if parseCommand(d.Diagnostic).Kind != "network" || parseCommand(d.Verify).Kind != "network" {
			t.Fatal(k, d)
		}
		p.NetworkCommand(d.Verify)
		if p.Incident == nil {
			t.Fatal(k, "early verify")
		}
		p.NetworkCommand(d.Steps[0])
		if p.Incident.Step != 0 {
			t.Fatal(k, "mode bypass")
		}
		p.NetworkCommand("conf t")
		for _, c := range d.Steps {
			if parseCommand(c).Kind != "network" {
				t.Fatal(k, c, "parser")
			}
			p.NetworkCommand(c)
		}
		if p.Incident.Step != len(d.Steps) {
			t.Fatal(k, p.Incident.Step, len(d.Steps))
		}
		p.NetworkCommand(d.Verify)
		if p.Incident == nil {
			t.Fatal(k, "verify in config")
		}
		p.NetworkCommand("end")
		p.NetworkCommand(d.Verify)
		if p.Incident != nil || p.Resolved != 1 {
			t.Fatal(k, "not fixed")
		}
	}
}
func TestCareerStockMode(t *testing.T) {
	n := time.Now()
	p := NewPet(n)
	p.Coins = 500
	if !strings.Contains(p.Equip("dualwan"), "Requires") {
		t.Fatal("rank gate")
	}
	p.Resolved = 15
	if p.CareerIndex() != 2 {
		t.Fatal(p.CareerRank())
	}
	p.Equip("dualwan")
	if !p.Owned["dualwan"] {
		t.Fatal("purchase")
	}
	p.Equip("fiber")
	p.Equip("fiber")
	if p.Stock["fiber"] != 2 {
		t.Fatal(p.Stock)
	}
	p.startIncident("fiberbreak")
	part, _ := p.Hardware()
	p.InstallPart(part.ID, "bad")
	if p.Stock["fiber"] != 2 {
		t.Fatal("wrong drop consumed spare")
	}
	p.InstallPart(part.ID, part.Socket)
	if p.Stock["fiber"] != 1 {
		t.Fatal("not consumed")
	}
	p.SetMode("work")
	p.NextIncident = 1
	r := rand.New(rand.NewSource(1))
	p.AdvanceIncident(5, r)
	if p.Incident != nil || p.NextIncident != 1 {
		t.Fatal("work mode")
	}
	path := t.TempDir() + "/save.json"
	p.Save(path)
	q, e := LoadPet(path, n)
	if e != nil || q.GameMode() != "work" || q.Stock["fiber"] != 1 || q.CareerXP() != 320 {
		t.Fatal(q, e)
	}
	q.SetMode("noc")
	q.AdvanceIncident(1, r)
	if q.Incident == nil {
		t.Fatal("resume")
	}
}
func TestExam(t *testing.T) {
	n := time.Now()
	q := NewGame("exam", n)
	if q.cli.Text == "" {
		t.Fatal("no prompt")
	}
	q.typeAnswer(q.cli.Text, n)
	if q.score != 2 {
		t.Fatal(q.score)
	}
	p := NewPet(n)
	p.Reward("exam", q.score)
	if p.ccnaBest("exam") != 2 {
		t.Fatal("score")
	}
}
