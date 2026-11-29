package main

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestAllIncidents(t *testing.T) {
	for _, d := range Faults {
		if d.Weight == 0 {
			continue
		}
		t.Run(d.Kind, func(t *testing.T) {
			p := NewPet(time.Now())
			p.startIncident(d.Kind)
			if p.Hearts() != 9 || p.Incident == nil {
				t.Fatal(p)
			}
			p.NetworkCommand("diagnose")
			if p.Incident == nil {
				t.Fatal("diagnostics cleared fault")
			}
			p.NetworkCommand("repair")
			if p.Incident == nil {
				t.Fatal("wrong repair")
			}
			fix := d.Fix
			if fix == "channel" {
				p.NetworkCommand("channel 6")
				if p.Incident == nil || p.WiFiQuality(6) >= minWiFiQuality {
					t.Fatal("same channel fixed")
				}
				fix = "channel " + fmt.Sprint(p.BestWiFi().Channel)
			}
			if d.Kind == "ping" || d.Kind == "admin" || d.Kind == "dns" || d.Kind == "routewrong" || d.Kind == "dhcp" {
				solveLab(&p, d.Kind)
			} else if part, ok := p.Hardware(); ok {
				p.InstallPart(part.ID, part.Socket)
			} else {
				p.NetworkCommand(fix)
			}
			if p.Incident != nil || p.Resolved != 1 || p.Hearts() != 10 || p.XP < 12 {
				t.Fatal(p)
			}
			xp := p.XP
			p.NetworkCommand(fix)
			if p.XP != xp {
				t.Fatal("repeat reward")
			}
		})
	}
}
func TestIncidentTimerAndCoinCap(t *testing.T) {
	p := NewPet(time.Now())
	r := rand.New(rand.NewSource(1))
	p.NextIncident = 1
	p.AdvanceIncident(1, r)
	if p.Incident == nil {
		t.Fatal("no event")
	}
	p.Incident = nil
	p.Coins = 100
	p.startIncident("hacker")
	for i := 0; i < 200; i++ {
		p.AdvanceIncident(5, r)
	}
	if p.Coins != 84 || p.Incident.Stolen != 16 || p.Hearts() != 1 {
		t.Fatal(p)
	}
	p.NetworkCommand("lockout")
	if p.Coins != 94 || p.Incident != nil {
		t.Fatal(p)
	}
}
func TestIncidentSaveAndOffline(t *testing.T) {
	n := time.Now()
	p := NewPet(n)
	p.startIncident("hacker")
	p.Channel = 11
	p.Incident.Elapsed = 30
	path := filepath.Join(t.TempDir(), "network.json")
	if err := p.Save(path); err != nil {
		t.Fatal(err)
	}
	q, err := LoadPet(path, n.Add(time.Hour))
	if err != nil || q.Incident == nil || q.Incident.Elapsed != 30 || q.Incident.Stolen != 4 || q.Channel != 11 || q.Coins != p.Coins && q.Coins != p.Coins+8 {
		t.Fatal(q, err)
	}
	r := rand.New(rand.NewSource(1))
	q.AdvanceIncident(5, r)
	if q.Incident.Stolen != 8 {
		t.Fatal(q)
	}
}
func TestLegacyIncidentMigration(t *testing.T) {
	n := time.Now()
	p := NewPet(n)
	p.XP = 690
	p.Coins = 75
	path := filepath.Join(t.TempDir(), "network.json")
	if err := p.Save(path); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(path)
	s := strings.ReplaceAll(string(b), `"channel": 6,`, "")
	s = strings.ReplaceAll(s, `"next_incident": 90,`, "")
	os.WriteFile(path, []byte(s), 0600)
	q, e := LoadPet(path, n)
	if e != nil || q.Channel != 6 || q.NextIncident != 90 || q.XP != 690 || q.Coins != 75 {
		t.Fatal(q, e)
	}
}
func TestNetworkDiagnostics(t *testing.T) {
	p := NewPet(time.Now())
	for _, kind := range []string{"ping", "sfp", "power"} {
		p.startIncident(kind)
		if !strings.Contains(p.NetworkCommand("ping 8.8.8.8")[0], "timed out") {
			t.Fatal(kind)
		}
		d, _ := faultDef(kind)
		if kind == "ping" {
			solveLab(&p, kind)
		} else if part, ok := p.Hardware(); ok {
			p.InstallPart(part.ID, part.Socket)
		} else {
			p.NetworkCommand(d.Fix)
		}
		if !strings.Contains(p.NetworkCommand("ping 8.8.8.8")[0], "reply") {
			t.Fatal(kind)
		}
	}
	for _, cmd := range []string{"diagnose", "channel 11", "show wifi", "show security", "lockout", "reseat sfp", "renew wan", "restore power", "quarantine"} {
		if parseCommand(cmd).Kind != "network" {
			t.Fatal(cmd)
		}
	}
}
func TestHijackedManagement(t *testing.T) {
	p := NewPet(time.Now())
	p.startIncident("hacker")
	if !strings.Contains(p.Act("wash", time.Now()), "hijacked") || p.CanPlay() || !strings.Contains(p.Equip("scarf"), "hijacked") {
		t.Fatal("management not blocked")
	}
	p.NetworkCommand("lockout")
	if !p.CanPlay() {
		t.Fatal("still blocked")
	}
}
