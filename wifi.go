package main

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"
)

var wifiChannels = [3]int{1, 6, 11}

const minWiFiQuality = 65

type WiFiReading struct{ Channel, Noise, Quality int }

func isRF(kind string) bool {
	switch kind {
	case "wifi", "army", "appliance", "congestion", "antenna":
		return true
	}
	return false
}
func channelIndex(c int) int {
	for i, ch := range wifiChannels {
		if c == ch {
			return i
		}
	}
	return 0
}
func (p *Pet) rfFault() bool { return p.Incident != nil && isRF(p.Incident.Kind) }
func (p *Pet) wifiAvailable() bool {
	return !p.Sleeping && (p.Incident == nil || p.Incident.Kind != "power")
}

// Each incident has a persisted RF fingerprint. At least one channel is usable,
// except for an antenna fault which requires a physical repair.
func (i *Incident) initRF(rng *rand.Rand) {
	if !isRF(i.Kind) || i.RFNoise != [3]int{} {
		return
	}
	for j := range wifiChannels {
		i.RFNoise[j] = 8 + rng.Intn(8)
	}
	k := channelIndex(i.BlockedChannel)
	i.RFNoise[k] = 76 + rng.Intn(19)
	other := (k + 1 + rng.Intn(2)) % 3
	switch i.Kind {
	case "army", "appliance", "congestion":
		i.RFNoise[other] = 43 + rng.Intn(27)
	case "wifi":
		i.RFNoise[other] = 25 + rng.Intn(35)
	case "antenna":
		for j := range i.RFNoise {
			i.RFNoise[j] = 8 + rng.Intn(8)
		}
	}
}
func (p *Pet) WiFiReading(c int) WiFiReading {
	r := WiFiReading{Channel: c}
	if !validChannel(c) || !p.wifiAvailable() {
		return r
	}
	k := channelIndex(c)
	// A stable background environment, independent of the selected channel.
	r.Noise = 8 + int((uint64(p.Born)/17+uint64(k*13))%17)
	if p.rfFault() {
		r.Noise = p.Incident.RFNoise[k]
		if r.Noise == 0 {
			if c == p.Incident.BlockedChannel {
				r.Noise = 85
			} else {
				r.Noise = 12
			}
		}
	}
	signal := 95 - int((100-p.Mood)*.15)
	if p.Owned["antenna"] {
		signal += 8
	}
	if p.Owned["rfshield"] {
		r.Noise = max(0, r.Noise-6)
	}
	r.Quality = max(0, min(100, signal-r.Noise))
	// Switching cannot cure a damaged antenna, even with installed upgrades.
	if p.rfFault() && p.Incident.Kind == "antenna" && !p.Incident.AntennaFixed {
		r.Quality = min(r.Quality, 24)
	}
	return r
}
func (p *Pet) WiFiQuality(c int) int { return p.WiFiReading(c).Quality }
func (p *Pet) BestWiFi() WiFiReading {
	best := p.WiFiReading(p.Channel)
	for _, c := range wifiChannels {
		r := p.WiFiReading(c)
		if r.Quality > best.Quality {
			best = r
		}
	}
	return best
}
func (p *Pet) WiFiSource() string {
	if !p.wifiAvailable() {
		return "Radio offline"
	}
	if p.rfFault() {
		return map[string]string{"wifi": "Nearby access points", "army": "External RF activity", "appliance": "Appliance RF noise", "congestion": "Busy office airtime", "antenna": "Weak antenna connection"}[p.Incident.Kind]
	}
	return "Normal background RF"
}
func (p *Pet) wifiCommand(cmd string) []string {
	r := func(s ...string) []string { return s }
	switch cmd {
	case "show wifi", "wifi scan", "wifi status", "wifi inspect":
		if !p.wifiAvailable() {
			return r("Radio offline. Restore power / boot.")
		}
		active := p.WiFiReading(p.Channel)
		lines := r(fmt.Sprintf("2.4 GHz | CH %d | quality %d%%", p.Channel, active.Quality), "RF: "+p.WiFiSource())
		if cmd == "wifi status" {
			return lines
		}
		for _, c := range wifiChannels {
			a := p.WiFiReading(c)
			lines = append(lines, fmt.Sprintf("CH %2d  noise %2d%% | link %2d%%", c, a.Noise, a.Quality))
		}
		if p.Owned["analyzer"] {
			b := p.BestWiFi()
			if b.Quality >= minWiFiQuality {
				lines = append(lines, fmt.Sprintf("Analyzer: CH %d recommended", b.Channel))
			} else {
				lines = append(lines, "Analyzer: no usable channel. Inspect antenna.")
			}
		} else {
			lines = append(lines, "Target: link quality >=65%.")
		}
		return lines
	}
	if p.Incident != nil && p.Incident.Kind == "hacker" {
		return r("Management hijacked. Run lockout.")
	}
	if !p.wifiAvailable() {
		return r("Restore power / boot before switching.")
	}
	if cmd == "reseat antenna" {
		if !p.rfFault() || p.Incident.Kind != "antenna" {
			return r("Antenna connection is normal.")
		}
		p.Incident.AntennaFixed = true
		return r("Antenna reseated. Run wifi scan, then wifi set <channel>.")
	}
	c := 0
	if cmd == "wifi auto" {
		if !p.Owned["autochannel"] {
			return r("Smart auto-channel module required. Buy autochannel.")
		}
		b := p.BestWiFi()
		if b.Quality < minWiFiQuality {
			return r("No usable channel. Inspect antenna.")
		}
		c = b.Channel
	} else if cmd == "wifi reset" {
		c = 6
	} else {
		s := strings.TrimPrefix(strings.TrimPrefix(cmd, "wifi set "), "channel ")
		v, e := strconv.Atoi(s)
		if e != nil || !validChannel(v) {
			return r("Usage: wifi set 1|6|11")
		}
		c = v
	}
	p.Channel = c
	q := p.WiFiQuality(c)
	lines := r(fmt.Sprintf("CH %d selected | quality %d%%", c, q))
	if p.rfFault() {
		if q < minWiFiQuality {
			return append(lines, "Link degraded. Scan for a cleaner channel.")
		}
		return append(lines, p.resolveIncident())
	}
	return lines
}
