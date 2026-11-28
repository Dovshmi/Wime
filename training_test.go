package main

import (
	"fmt"
	"math/rand"
	"net/netip"
	"strings"
	"testing"
	"time"
)

func solveLab(p *Pet, kind string) {
	p.NetworkCommand("configure terminal")
	switch kind {
	case "routewrong":
		p.NetworkCommand("no ip route 0.0.0.0 0.0.0.0 " + p.wrongGateway())
		p.NetworkCommand("ip route 0.0.0.0 0.0.0.0 " + p.gateway())
	case "dhcp":
		p.NetworkCommand("ip dhcp pool bagir")
		p.NetworkCommand("network 10.0.0.0 255.255.255.0")
		p.NetworkCommand("default-router 10.0.0.1")
	case "ping":
		p.NetworkCommand("ip route 0.0.0.0 0.0.0.0 " + p.gateway())
	case "admin":
		p.NetworkCommand("interface gigabitethernet0/0")
		p.NetworkCommand("no shutdown")
	case "dns":
		p.NetworkCommand("ip name-server 8.8.8.8")
	}
	p.NetworkCommand("end")
	if kind == "dhcp" {
		p.NetworkCommand("renew client")
	} else if kind == "dns" {
		p.NetworkCommand("ping example.com")
	} else {
		p.NetworkCommand("ping 8.8.8.8")
	}
}
func TestLabSequence(t *testing.T) {
	p := NewPet(time.Now())
	p.startIncident("ping")
	gw := p.gateway()
	p.NetworkCommand("renew wan")
	p.NetworkCommand("ip route 0.0.0.0 0.0.0.0 " + gw)
	if p.Incident.Step != 0 {
		t.Fatal("mode bypass")
	}
	p.NetworkCommand("conf t")
	p.NetworkCommand("ip route 0.0.0.0 0.0.0.0 1.2.3.4")
	if p.Incident.Step != 0 {
		t.Fatal("wrong gateway")
	}
	p.NetworkCommand("ip route 0.0.0.0 0.0.0.0 " + gw)
	if p.Incident.Step != 1 {
		t.Fatal("route not installed")
	}
	p.NetworkCommand("ping 8.8.8.8")
	if p.Incident == nil {
		t.Fatal("mode bypass")
	}
	p.NetworkCommand("end")
	p.NetworkCommand("ping 8.8.8.8")
	if p.Incident != nil || p.Resolved != 1 {
		t.Fatal("not resolved")
	}
}
func TestSubnetQuestions(t *testing.T) {
	r := rand.New(rand.NewSource(7))
	for j := 0; j < 10000; j++ {
		q := subnetQuestion(r, j)
		p := netip.MustParsePrefix(fmt.Sprintf("%s/%d", q.IP, q.Prefix))
		net := p.Masked().Addr().As4()
		n := uint32(net[0])<<24 | uint32(net[1])<<16 | uint32(net[2])<<8 | uint32(net[3])
		count := uint32(1) << (32 - q.Prefix)
		want := []string{ipv4(n), ipv4(^uint32(0) << (32 - q.Prefix)), ipv4(n + count - 1), ipv4(n + 1), ipv4(n + count - 2), fmt.Sprint(count - 2)}[j%6]
		if q.Options[q.Correct] != want {
			t.Fatal(q, want)
		}
		seen := map[string]bool{}
		for _, v := range q.Options {
			if seen[v] {
				t.Fatal("duplicate", q)
			}
			seen[v] = true
		}
	}
}
func TestTrainingGames(t *testing.T) {
	n := time.Now()
	q := NewGame("subnet", n)
	q.Hit(q.subnet.Correct, n)
	if q.score != 2 || q.trainingRound != 1 {
		t.Fatal(q)
	}
	q.Hit((q.subnet.Correct+1)%4, n)
	if q.lives != 2 {
		t.Fatal(q)
	}
	q = NewGame("typing", n)
	q.typeAnswer("wrong", n)
	if q.score != 0 || q.mistakes != 1 {
		t.Fatal(q)
	}
	q.typeAnswer(strings.ToUpper(q.cli.Text), n)
	if q.score != 2 || q.trainingRound != 1 {
		t.Fatal(q)
	}
	q.skipCLI(n)
	if q.trainingRound != 2 || q.score != 2 {
		t.Fatal(q)
	}
	q.typeAnswer(q.cli.Text, n.Add(61*time.Second))
	if q.score != 2 {
		t.Fatal("late reward")
	}
	for _, s := range []string{"play subnet", "play typing", "show ip route", "ip route 0.0.0.0 0.0.0.0 192.168.1.1"} {
		if parseCommand(s).Kind == "unknown" {
			t.Fatal(s)
		}
	}
}
func TestFaces(t *testing.T) {
	p := NewPet(time.Now())
	if p.Face("win", 0) != "excited" {
		t.Fatal()
	}
	p.startIncident("hacker")
	if p.Face("", 0) != "scared" {
		t.Fatal()
	}
}

func TestConfigurationSave(t *testing.T) {
	n := time.Now()
	p := NewPet(n)
	p.startIncident("ping")
	gw := p.gateway()
	p.NetworkCommand("configure terminal")
	p.NetworkCommand("ip route 0.0.0.0 0.0.0.0 " + gw)
	path := t.TempDir() + "/save.json"
	if e := p.Save(path); e != nil {
		t.Fatal(e)
	}
	q, e := LoadPet(path, n)
	if e != nil || q.Incident.Mode != "config" || q.Incident.Step != 1 || q.gateway() != gw {
		t.Fatal(q, e)
	}
	q.NetworkCommand("end")
	q.NetworkCommand("ping 8.8.8.8")
	if q.Incident != nil {
		t.Fatal("configuration not recovered")
	}
}
