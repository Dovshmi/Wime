package main

import (
	"path/filepath"
	"testing"
	"time"
)

func TestEvolutionPath(t *testing.T) {
	p := NewPet(time.Now())
	want := []int{1, 2, 3, 4, 5, 6, 6, 6, 7, 8, 9, 10, 11}
	for i, d := range Devices {
		p.XP = d.XP
		if p.DeviceIndex() != i || p.Level() != want[i] || p.Stage() != d.Name {
			t.Fatal(i, p.Device())
		}
		if i > 0 {
			p.XP = d.XP - 1
			if p.DeviceIndex() != i-1 {
				t.Fatal(i, p.Device())
			}
		}
	}
	p.XP = 99999
	if p.Level() != 11 {
		t.Fatal(p.Level())
	}
	x, y := p.Progress()
	if x != y {
		t.Fatal(x, y)
	}
}
func TestNetworkCommands(t *testing.T) {
	for _, v := range []struct{ in, kind, arg string }{{"send burst", "care", "meal"}, {"ping", "care", "pet"}, {"flush", "care", "wash"}, {"repair", "network", "repair"}, {"shutdown -h now", "sleep", ""}, {"standby", "sleep", ""}, {"boot", "wake", ""}, {"show levels", "levels", ""}, {"show version", "status", ""}, {"play firewall", "play", "dodge"}, {"buy patch", "equip", "shelf"}} {
		c := parseCommand(v.in)
		if c.Kind != v.kind || c.Arg != v.arg {
			t.Fatal(v, c)
		}
	}
}
func TestNetworkPersistence(t *testing.T) {
	n := time.Now()
	p := NewPet(n)
	p.XP = 690
	path := filepath.Join(t.TempDir(), "network.json")
	if err := p.Save(path); err != nil {
		t.Fatal(err)
	}
	q, err := LoadPet(path, n)
	if err != nil || q.Stage() != "CHECK POINT 1600" || q.Level() != 6 {
		t.Fatal(q, err)
	}
}
