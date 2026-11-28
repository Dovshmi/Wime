package main

import "math"

// Rounded warning expressions, independently animated gaze, eyelids and mouth.
type FacePose struct {
	Height, Gaze, Highlight         int
	Wink, Crescent, Sleepy, Worried bool
	Mouth                           string
	Warning, Angry                  bool
	MouthHeight, Tilt               int
}

func facePose(face string, ms int64) FacePose {
	p := FacePose{Height: 17, Mouth: "smile"}
	switch face {
	case "sleep":
		p.Height = 3
		p.Sleepy = true
		p.Mouth = "tiny"
	case "tired", "dizzy":
		p.Height = 8
		p.Sleepy = true
		p.Mouth = "soft"
	case "angry", "frustrated", "annoyed":
		p.Warning = true
		p.Angry = true
		p.Height = 12
		p.Mouth = "pout"
		p.Tilt = 2
		if face == "frustrated" {
			p.Height = 9
			p.Tilt = 1
		}
	case "scared", "panicked":
		p.Warning = true
		p.Worried = true
		p.Height = 19
		p.Mouth = "surprise"
		p.MouthHeight = 7 + int(2*math.Sin(float64(ms)/145))
		if face == "panicked" {
			p.MouthHeight = 8 + int(2*math.Sin(float64(ms)/85))
		}
	case "hurt", "sick", "critical":
		p.Warning = true
		p.Worried = true
		p.Height = 10
		p.Mouth = "soft"
		if face == "critical" {
			p.Height = 7
		}
	case "worried", "sad", "disappointed":
		p.Height = 14
		p.Worried = true
		p.Mouth = "soft"
	case "curious", "thinking":
		p.Height = 19
		p.Mouth = "tiny"
	case "excited", "relieved", "love":
		p.Crescent = true
		p.Mouth = "open"
	case "eating", "hungry":
		p.Mouth = "open"
		if ms/160%2 == 0 {
			p.Mouth = "tiny"
		}
	case "wink":
		p.Wink = true
	case "smug":
		p.Height = 11
	case "boot":
		p.Height = 12
		p.Mouth = "open"
	}
	if face == "worried" {
		p.Warning = true
		p.Mouth = "soft"
	}
	if !p.Sleepy && !p.Crescent {
		p.Gaze = int(math.Round(2 * math.Sin(float64(ms)/650)))
		p.Highlight = p.Gaze / 2
	}
	// Short close/hold/open animation, even during faults.
	period := int64(4200)
	if face == "panicked" {
		period = 2200
	}
	if face == "critical" {
		period = 6200
	}
	phase := ms % period
	if face != "sleep" && phase < 240 {
		switch {
		case phase < 55:
			p.Height = min(p.Height, 10)
		case phase < 155:
			p.Height = 3
		case phase < 205:
			p.Height = min(p.Height, 8)
		default:
			p.Height = min(p.Height, 13)
		}
	}
	if p.Mouth == "open" {
		p.MouthHeight = 7 + int(2*math.Sin(float64(ms)/100))
	}
	if face == "blink" {
		p.Height = 3
	}
	return p
}
