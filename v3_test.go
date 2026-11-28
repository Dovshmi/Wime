package main

import (
	"path/filepath"
	"testing"
	"time"
)

func TestFurniturePersistence(t *testing.T) {
	n := time.Now()
	p := NewPet(n)
	p.Coins = 70
	if p.Equip("shelf") != "Placed: Patch panel" || p.Coins != 46 || p.Accessory != "none" {
		t.Fatal(p)
	}
	p.Equip("shelf")
	p.Equip("tunnel")
	if p.Coins != 14 || !p.Owned["tunnel"] {
		t.Fatal(p)
	}
	if p.Equip("lamp") != "Not enough coins." {
		t.Fatal(p)
	}
	p.Reward("dodge", 6)
	path := filepath.Join(t.TempDir(), "pet.json")
	if err := p.Save(path); err != nil {
		t.Fatal(err)
	}
	q, err := LoadPet(path, n)
	if err != nil || !q.Owned["shelf"] || q.DodgeBest != 6 {
		t.Fatal(q, err)
	}
}
func TestMotionVisitsFurniture(t *testing.T) {
	n := time.Now()
	p := NewPet(n)
	var m CatMotion
	m.Tick(&p, n)
	s, _ := spot("tree")
	m.Go(s, n, true)
	for i := 1; i < 200 && m.Moving; i++ {
		m.Tick(&p, n.Add(time.Duration(i)*33*time.Millisecond))
	}
	if m.Moving || m.Pose != "perch" || m.Y != s.Y {
		t.Fatal(m)
	}
	p.Sleeping = true
	for i := 200; i < 500; i++ {
		m.Tick(&p, n.Add(time.Duration(i)*33*time.Millisecond))
	}
	if m.Pose != "curl" || m.X != 292 || m.Moving {
		t.Fatal(m)
	}
}
func TestStarRush(t *testing.T) {
	n := time.Now()
	q := NewGame("catch", n)
	for i := 0; i < 5; i++ {
		q.Hit(q.target, n.Add(time.Duration(i)*100*time.Millisecond))
	}
	if q.score != 7 || q.combo != 5 {
		t.Fatal(q)
	}
	q.Tick(n.Add(3 * time.Second))
	if q.combo != 0 || q.lives != 2 {
		t.Fatal(q)
	}
}
func TestRuneQuest(t *testing.T) {
	n := time.Now()
	q := NewGame("hunt", n)
	for i := 0; i < 4; i++ {
		for j, r := range q.runes {
			if r == q.runeTarget {
				q.Hit(j, n)
				break
			}
		}
	}
	if q.score != 6 || q.combo != 4 {
		t.Fatal(q)
	}
	for j, r := range q.runes {
		if r != q.runeTarget {
			q.Hit(j, n)
			break
		}
	}
	if q.lives != 2 || q.combo != 0 {
		t.Fatal(q)
	}
}
func TestEchoRun(t *testing.T) {
	n := time.Now()
	q := NewGame("memory", n)
	q.Hit(q.seq[0], n)
	if q.input != 0 {
		t.Fatal(q)
	}
	n = q.showUntil
	seq := append([]int(nil), q.seq...)
	for _, i := range seq {
		q.Hit(i, n)
	}
	if q.level != 2 || q.score != 2 || len(q.seq) != 4 {
		t.Fatal(q)
	}
	q.Hit((q.seq[0]+1)%4, q.showUntil)
	if q.lives != 2 || q.input != 0 {
		t.Fatal(q)
	}
}
func TestMeteorDash(t *testing.T) {
	n := time.Now()
	q := NewGame("dodge", n)
	q.Hit(q.reward, n)
	q.Tick(q.hazardAt)
	if q.score != 2 || q.lives != 3 {
		t.Fatal(q)
	}
	q.Tick(q.next)
	q.Hit(q.hazard, q.next.Add(-time.Second))
	q.Tick(q.hazardAt)
	if q.lives != 2 {
		t.Fatal(q)
	}
}
func TestNewCommands(t *testing.T) {
	for _, v := range []struct{ in, k, a string }{{"use tree", "use", "tree"}, {"go tunnel", "use", "tunnel"}, {"play dodge", "play", "dodge"}, {"buy lamp", "equip", "lamp"}, {"furniture", "furniture", ""}} {
		if c := parseCommand(v.in); c.Kind != v.k || c.Arg != v.a {
			t.Fatal(c)
		}
	}
}
