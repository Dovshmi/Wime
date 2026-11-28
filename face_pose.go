package main

// Pure animation model. Blink is independent of emotion; eyes never turn red,
// become crosses, or take a threatening shape even during a security incident.
type FacePose struct {
	Height, Gaze, Highlight         int
	Wink, Crescent, Sleepy, Worried bool
	Mouth                           string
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
	case "scared", "sick", "annoyed", "worried", "sad", "disappointed":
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
	if !p.Sleepy && !p.Crescent {
		switch (ms / 1700) % 5 {
		case 1:
			p.Gaze = -2
			p.Highlight = -1
		case 3:
			p.Gaze = 2
			p.Highlight = 2
		}
	}
	// Short close/hold/open animation, even during faults.
	phase := ms % 4200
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
	if face == "blink" {
		p.Height = 3
	}
	return p
}
