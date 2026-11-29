package main

import (
	"math/rand"
	"time"
)

type Game struct {
	kind                                               string
	start, deadline, next, showUntil, flash            time.Time
	score, level, combo, lives, target, lastHit, input int
	seq, runes                                         []int
	runeTarget                                         int
	pos, hazard, reward                                int
	hazardAt                                           time.Time
	resolved                                           bool
	rng                                                *rand.Rand
	subnet                                             SubnetQuestion
	cli                                                CLIQuestion
	cliOrder                                           []int
	trainingRound, mistakes                            int
	feedback                                           string
	ccna                                               CCNAQuestion
	ccnaOrder                                          []int
	ccnaAnswer                                         int
}

func NewGame(kind string, n time.Time) *Game {
	q := &Game{kind: kind, start: n, deadline: n.Add(30 * time.Second), next: n.Add(1400 * time.Millisecond), level: 1, lives: 3, lastHit: -1, target: rand.Intn(9), pos: 2, hazard: -1, reward: -1}
	if isCCNA(kind) {
		q.ccnaInit(n)
		return q
	}
	switch kind {
	case "subnet", "typing", "exam":
		q.trainingInit(n)
	case "memory":
		q.seq = []int{rand.Intn(4), rand.Intn(4), rand.Intn(4)}
		q.preview(n)
	case "hunt":
		q.deadline = n.Add(35 * time.Second)
		q.newRune()
	case "dodge":
		q.deadline = n.Add(30 * time.Second)
		q.next = n.Add(1200 * time.Millisecond)
		q.wave(n)
	}
	return q
}
func (q *Game) preview(n time.Time) {
	q.showUntil = n.Add(time.Duration(len(q.seq)) * 650 * time.Millisecond)
	q.deadline = q.showUntil.Add(10 * time.Second)
	q.input = 0
}
func (q *Game) newRune() { q.runeTarget = rand.Intn(6); q.runes = rand.Perm(6) }
func (q *Game) wave(n time.Time) {
	q.hazard = rand.Intn(5)
	q.reward = (q.hazard + 1 + rand.Intn(4)) % 5
	q.hazardAt = n.Add(time.Duration(max(550, 850-(q.level-1)*80)) * time.Millisecond)
	q.resolved = false
	q.next = n.Add(time.Duration(max(850, 1250-(q.level-1)*100)) * time.Millisecond)
}
func (q *Game) done(n time.Time) bool {
	return (q.lives <= 0 && (!isCCNA(q.kind) || !n.Before(q.next))) || !n.Before(q.deadline) || q.level > 8
}
func (q *Game) Tick(n time.Time) {
	if q.done(n) {
		return
	}
	if isCCNA(q.kind) {
		q.ccnaNext(n)
		return
	}
	switch q.kind {
	case "catch":
		if !n.Before(q.next) {
			q.target = (q.target + 1 + rand.Intn(8)) % 9
			q.lastHit = -1
			q.combo = 0
			q.lives--
			q.next = n.Add(time.Duration(max(420, 1400-q.score*18)) * time.Millisecond)
		}
	case "dodge":
		if !q.resolved && !n.Before(q.hazardAt) {
			q.resolved = true
			if q.pos == q.hazard {
				q.lives--
				q.combo = 0
				q.flash = n.Add(250 * time.Millisecond)
			} else if q.pos == q.reward {
				q.score += 2
				q.combo++
			} else {
				q.score++
			}
			q.level = 1 + int(n.Sub(q.start).Seconds())/8
		}
		if !n.Before(q.next) && !q.done(n) {
			q.wave(n)
		}
	}
}
func (q *Game) Hit(i int, n time.Time) {
	if q.done(n) {
		return
	}
	q.Tick(n)
	if q.done(n) {
		return
	}
	if isCCNA(q.kind) {
		q.ccnaHit(i, n)
		return
	}
	switch q.kind {
	case "subnet":
		q.subnetHit(i, n)
	case "catch":
		if i < 0 || i >= 9 {
			return
		}
		if i == q.target && q.lastHit != i {
			q.combo++
			q.score += 1
			if q.combo%5 == 0 {
				q.score += 2
			}
			q.lastHit = i
			q.flash = n.Add(180 * time.Millisecond)
			q.target = (i + 1 + rand.Intn(8)) % 9
			q.next = n.Add(time.Duration(max(420, 1400-q.score*18)) * time.Millisecond)
		} else if i != q.lastHit {
			q.combo = 0
			q.lives--
		}
	case "hunt":
		if i < 0 || i >= 6 {
			return
		}
		if q.runes[i] == q.runeTarget {
			q.combo++
			q.score += 1
			if q.combo%4 == 0 {
				q.score += 2
			}
			q.flash = n.Add(180 * time.Millisecond)
			q.lastHit = i
			q.newRune()
		} else {
			q.combo = 0
			q.lives--
			q.deadline = q.deadline.Add(-2 * time.Second)
		}
	case "memory":
		if i < 0 || i >= 4 || n.Before(q.showUntil) {
			return
		}
		if i != q.seq[q.input] {
			q.lives--
			q.combo = 0
			if q.lives > 0 {
				q.preview(n)
			}
			return
		}
		q.input++
		q.flash = n.Add(200 * time.Millisecond)
		q.lastHit = i
		if q.input == len(q.seq) {
			q.score += q.level * 2
			q.level++
			if q.level <= 8 {
				q.seq = append(q.seq, rand.Intn(4))
				q.preview(n)
			}
		}
	case "dodge":
		if i >= 0 && i < 5 {
			q.pos = i
		}
	}
}
