package main

import (
	"math/rand"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPhysicalSFP(t *testing.T) {
	p := NewPet(time.Now())
	p.startIncident("sfp")
	xp := p.XP
	if !strings.Contains(p.NetworkCommand("reseat sfp")[0], "Physical") || p.Incident == nil {
		t.Fatal("CLI bypass")
	}
	if !strings.Contains(p.NetworkCommand("show interfaces")[0], "DOWN") {
		t.Fatal("link not down")
	}
	if nearCable(cablePoint{0, 0}, cablePoint{20, 20}, 19) || !nearCable(cablePoint{20, 20}, cablePoint{30, 30}, 19) {
		t.Fatal("hit geometry")
	}
	p.ConnectSFP()
	if p.Incident != nil || p.XP != xp+12 {
		t.Fatal("repair failed")
	}
	p.ConnectSFP()
	if p.XP != xp+12 {
		t.Fatal("duplicate reward")
	}
}
func TestCCNAGames(t *testing.T) {
	n := time.Now()
	for k, bank := range ccnaBanks {
		r := rand.New(rand.NewSource(3))
		for j := 0; j < 100; j++ {
			for idx := range bank {
				q := ccnaQuestion(k, idx, r)
				seen := map[string]bool{}
				for _, v := range q.Choices {
					if v == "" || seen[v] {
						t.Fatal(k, q)
					}
					seen[v] = true
				}
				if q.Correct < 0 || q.Correct > 3 || q.Explain == "" {
					t.Fatal(k, q)
				}
			}
		}
		q := NewGame(k, n)
		for j := 0; j < len(bank); j++ {
			q.Hit(q.ccna.Correct, n)
			score := q.score
			q.Hit(q.ccna.Correct, n)
			if score != q.score {
				t.Fatal("double click")
			}
			n = n.Add(4 * time.Second)
			q.Tick(n)
		}
		expected := 2*len(bank) + len(bank)/3
		if q.score != expected || !q.done(n) {
			t.Fatal(k, q.score, q.done(n))
		}
		p := NewPet(n)
		p.Reward(k, q.score)
		path := filepath.Join(t.TempDir(), "pet.json")
		if e := p.Save(path); e != nil {
			t.Fatal(e)
		}
		loaded, e := LoadPet(path, n)
		if e != nil || loaded.ccnaBest(k) != expected {
			t.Fatal(e, loaded.ccnaBest(k))
		}
		if parseCommand("play "+k).Kind != "play" {
			t.Fatal(k)
		}
	}
}
func TestCCNAWrongAnswers(t *testing.T) {
	n := time.Now()
	q := NewGame("routing", n)
	for i := 0; i < 3; i++ {
		q.Hit((q.ccna.Correct+1)%4, n)
		if q.feedback == "" {
			t.Fatal("missing explanation")
		}
		n = n.Add(4 * time.Second)
		q.Tick(n)
	}
	if !q.done(n) || q.lives != 0 || q.score != 0 {
		t.Fatal(q)
	}
}
