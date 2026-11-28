package main

import (
	"math"
	"math/rand"
	"time"
)

type Spot struct {
	ID, Pose string
	X, Y     float64
}

var spots = []Spot{{"bed", "curl", 292, 187}, {"tree", "perch", 47, 143}, {"rug", "sit", 172, 202}, {"bowl", "eat", 90, 201}, {"window", "watch", 221, 177}, {"scratch", "scratch", 52, 193}, {"toy", "pounce", 233, 201}, {"shelf", "perch", 133, 145}, {"tunnel", "hide", 259, 201}}

func spot(id string) (Spot, bool) {
	for _, s := range spots {
		if s.ID == id {
			return s, true
		}
	}
	return Spot{}, false
}

type CatMotion struct {
	X, Y                 float64
	Face                 int
	Pose                 string
	Target               Spot
	Until, Last          time.Time
	Moving               bool
	Initialized          bool
	Forced               bool
	Jumping              bool
	JumpFromX, JumpFromY float64
	JumpStart            time.Time
}

func (m *CatMotion) Go(s Spot, n time.Time, forced bool) {
	m.Jumping = false
	m.Target = s
	m.Moving = true
	m.Forced = forced
	m.Until = n.Add(4 * time.Second)
}
func (m *CatMotion) Tick(p *Pet, n time.Time) {
	if !m.Initialized {
		m.X = 160
		m.Y = 202
		m.Face = 1
		m.Pose = "sit"
		m.Until = n.Add(2 * time.Second)
		m.Last = n
		m.Initialized = true
	}
	dt := math.Min(.12, math.Max(0, n.Sub(m.Last).Seconds()))
	m.Last = n
	if p.Sleeping && m.Target.ID != "bed" {
		s, _ := spot("bed")
		m.Go(s, n, true)
	}
	if !p.Sleeping && !m.Moving && !n.Before(m.Until) {
		ids := []string{"rug", "tree", "window", "scratch", "toy", "rug"}
		if p.Owned["shelf"] {
			ids = append(ids, "shelf")
		}
		if p.Owned["tunnel"] {
			ids = append(ids, "tunnel")
		}
		if p.Hunger < 35 {
			ids = append(ids, "bowl", "bowl")
		}
		if p.Energy < 35 {
			ids = append(ids, "bed")
		}
		s, _ := spot(ids[rand.Intn(len(ids))])
		if s.ID == "rug" {
			s.Pose = []string{"sit", "groom", "stretch", "loaf"}[rand.Intn(4)]
			s.X += float64(rand.Intn(44) - 22)
		}
		m.Go(s, n, false)
	}
	if m.Moving {
		dx, dy := m.Target.X-m.X, m.Target.Y-m.Y
		if math.Abs(dx) > 2 {
			m.Face = 1
			if dx < 0 {
				m.Face = -1
			}
		}
		speed := 48.
		if m.Target.Pose == "pounce" {
			speed = 83
		}
		// Walk toward a piece of furniture, then jump in a short arc onto it.
		if m.Jumping {
			t := math.Min(1, n.Sub(m.JumpStart).Seconds()/.48)
			m.X = m.JumpFromX + (m.Target.X-m.JumpFromX)*t
			m.Y = m.JumpFromY + (m.Target.Y-m.JumpFromY)*t - 15*math.Sin(math.Pi*t)
			m.Pose = "jump"
			if t >= 1 {
				m.arrive(n)
			}
		} else if math.Abs(dy) > 8 && (m.Y < 190 || math.Abs(dx) < 24) {
			// For dismounts, land near the current perch, then continue walking.
			if m.Y < 190 && math.Abs(dx) > 30 {
				m.Pose = "jump"
				m.X += math.Copysign(math.Min(math.Abs(dx), speed*dt), dx)
				m.Y += math.Min(202-m.Y, 115*dt)
			} else {
				m.Jumping = true
				m.JumpStart = n
				m.JumpFromX = m.X
				m.JumpFromY = m.Y
				m.Pose = "jump"
			}
		} else if math.Abs(dx) > 2 {
			m.Pose = "walk"
			m.X += math.Copysign(math.Min(math.Abs(dx), speed*dt), dx)
		} else if math.Abs(dy) > 2 {
			m.Pose = "jump"
			m.Y += math.Copysign(math.Min(math.Abs(dy), 95*dt), dy)
		} else {
			m.arrive(n)
		}

	}
	if p.Sleeping && !m.Moving {
		m.Pose = "curl"
	}
}

func (m *CatMotion) arrive(n time.Time) {
	m.X = m.Target.X
	m.Y = m.Target.Y
	m.Moving = false
	m.Jumping = false
	m.Pose = m.Target.Pose
	m.Until = n.Add(time.Duration(3+rand.Intn(6)) * time.Second)
	m.Forced = false
}
