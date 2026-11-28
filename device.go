package main

// Device models are fictional pixel-art interpretations, not hardware specifications.
type Device struct {
	Name           string
	Level, XP, Sub int
	Color          uint32
	Ports          int
	Shape          string
}

var Devices = []Device{
	{"HT ROUTER", 1, 0, 0, 0xd5d9e1, 4, "home"},
	{"TG ROUTER", 2, 60, 0, 0xaebdd4, 4, "tower"},
	{"ADB ROUTER", 3, 140, 0, 0xe0d7ca, 4, "home"},
	{"M500", 4, 240, 0, 0x8c9da9, 5, "desktop"},
	{"ALCATEL", 5, 360, 0, 0xa1a8c2, 8, "switch"},
	{"CHECK POINT 700", 6, 500, 1, 0xc9cbd1, 6, "firewall"},
	{"CHECK POINT 1500", 6, 590, 2, 0xb9c0cc, 8, "firewall"},
	{"CHECK POINT 1600", 6, 690, 3, 0x8796b2, 10, "firewall"},
	{"FORTIGATE", 7, 810, 0, 0xd8dbe0, 8, "forti"},
	{"MSAG", 8, 960, 0, 0x9aabc1, 12, "chassis"},
	{"MT", 9, 1140, 0, 0x92aeb6, 12, "switch"},
	{"PE JUNIPER", 10, 1350, 0, 0x71899d, 12, "chassis"},
	{"PE JAFFO", 11, 1600, 0, 0x7e90bc, 16, "core"},
}

func (p *Pet) DeviceIndex() int {
	for i := len(Devices) - 1; i > 0; i-- {
		if p.XP >= Devices[i].XP {
			return i
		}
	}
	return 0
}
func (p *Pet) Device() Device { return Devices[p.DeviceIndex()] }
func (p *Pet) Progress() (int, int) {
	i := p.DeviceIndex()
	if i == len(Devices)-1 {
		return 1, 1
	}
	return max(0, p.XP-Devices[i].XP), Devices[i+1].XP - Devices[i].XP
}
func (p *Pet) NextDevice() (Device, bool) {
	i := p.DeviceIndex() + 1
	if i >= len(Devices) {
		return Device{}, false
	}
	return Devices[i], true
}
