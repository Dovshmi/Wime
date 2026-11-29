package main

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestRFProfiles(t *testing.T) {
	for _, kind := range []string{"wifi", "army", "appliance", "congestion", "antenna"} {
		for j := 0; j < 200; j++ {
			p := NewPet(time.Now())
			p.Mood = float64(j % 101)
			p.Channel = wifiChannels[j%3]
			p.startIncident(kind)
			initial := p.Incident.RFNoise
			c := p.Channel
			p.NetworkCommand(fmt.Sprintf("wifi set %d", c))
			if p.Incident == nil {
				t.Fatal("bad channel resolved", kind)
			}
			if kind == "antenna" {
				if p.BestWiFi().Quality >= minWiFiQuality {
					t.Fatal("antenna bypass")
				}
				p.NetworkCommand("reseat antenna")
				if p.Incident == nil {
					t.Fatal("CLI bypass")
				}
				p.InstallPart("antenna", "RF mount")
				if p.Incident != nil {
					t.Fatal("physical repair failed")
				}
				continue
			}
			b := p.BestWiFi()
			if b.Quality < minWiFiQuality {
				t.Fatal("unfixable", kind, b, initial, p.Mood)
			}
			path := t.TempDir() + "/save.json"
			if err := p.Save(path); err != nil {
				t.Fatal(err)
			}
			q, e := LoadPet(path, time.Now())
			if e != nil || q.Incident.RFNoise != initial {
				t.Fatal("profile lost", e)
			}
			q.NetworkCommand(fmt.Sprintf("wifi set %d", b.Channel))
			if q.Incident != nil || q.Resolved != 1 {
				t.Fatal("not resolved", kind)
			}
		}
	}
}
func TestWiFiTools(t *testing.T) {
	p := NewPet(time.Now())
	p.startIncident("army")
	if strings.Contains(strings.Join(p.NetworkCommand("wifi scan"), " "), "recommended") {
		t.Fatal("free analyzer")
	}
	if !strings.Contains(p.NetworkCommand("wifi auto")[0], "required") {
		t.Fatal("ungated auto")
	}
	p.Owned["analyzer"] = true
	p.Owned["autochannel"] = true
	if !strings.Contains(strings.Join(p.NetworkCommand("wifi scan"), " "), "recommended") {
		t.Fatal("no hint")
	}
	p.NetworkCommand("wifi auto")
	if p.Incident != nil {
		t.Fatal("auto did not resolve")
	}
	p.startIncident("antenna")
	p.NetworkCommand("wifi auto")
	if p.Incident == nil {
		t.Fatal("hardware bypass")
	}
	p.Incident = nil
	p.startIncident("power")
	if p.WiFiQuality(1) != 0 {
		t.Fatal("offline quality")
	}
	old := p.Channel
	p.NetworkCommand("wifi set 1")
	if p.Channel != old {
		t.Fatal("offline channel changed")
	}
	p.Incident = nil
	p.startIncident("hacker")
	ch := p.Channel
	p.NetworkCommand("wifi reset")
	if p.Channel != ch {
		t.Fatal("hacker bypass")
	}
}
func TestWarningFaces(t *testing.T) {
	for _, f := range []string{"angry", "scared", "panicked", "hurt", "critical", "frustrated"} {
		for ms := int64(0); ms < 5000; ms += 33 {
			p := facePose(f, ms)
			if !p.Warning || p.Height < 3 || p.Height > 19 || p.Mouth == "" {
				t.Fatal(f, p)
			}
		}
	}
}
