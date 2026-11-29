package main

import (
	"fmt"
	"math/rand"
)

func isTyping(k string) bool { return k == "typing" || k == "exam" }
func practicalCard(k string, r *rand.Rand) ccnaCard {
	a := 1 + r.Intn(250)
	b := 1 + r.Intn(250)
	v := 20 + r.Intn(200)
	switch k {
	case "packet":
		dst := fmt.Sprintf("10.%d.%d.7", a, b)
		if r.Intn(2) == 0 {
			return ccnaCard{"Choose next hop for " + dst, fmt.Sprintf("10/8>A | 10.%d/16>B | 10.%d.%d/24>C", a, a, b), "C: /24", "B: /16", "A: /8", "Drop", "The /24 matches the destination most precisely."}
		}
		return ccnaCard{"Packet to " + dst, "10/8>A | 0/0>B | 172/8>C", "A: /8", "B: /0", "C: 172/8", "Drop", "The /8 is the longest matching prefix."}
	case "acl":
		port := []int{22, 23, 80, 443}[r.Intn(4)]
		deny := []int{22, 23, 80, 443}[r.Intn(4)]
		good, bad := "Permit", "Deny"
		if port == deny {
			good, bad = bad, good
		}
		return ccnaCard{fmt.Sprintf("Packet TCP dst %d: action?", port), fmt.Sprintf("10 deny TCP/%d | 20 permit IP", deny), good, bad, "Rewrite port", "Route around ACL", "First matching rule wins; then permit IP."}
	case "vlan":
		return ccnaCard{fmt.Sprintf("Connect PC to VLAN %d. Select port config.", v), fmt.Sprintf("PC -> SW1 -> trunk VLAN %d", v), fmt.Sprintf("access vlan %d", v), fmt.Sprintf("access vlan %d", v+1), "routed port", "native VLAN 1", "An access port assigns untagged frames to its VLAN."}
	}
	return ccnaBanks[k][0]
}
func init() {
	for _, k := range []string{"packet", "acl", "vlan"} {
		ccnaBanks[k] = make([]ccnaCard, 10)
	}
	ccnaBanks["cable"] = []ccnaCard{{"Connect PC NIC to switch RJ45.", "PC [RJ45]  ---- SW [RJ45]", "Copper Ethernet", "LC fiber", "Console cable", "Coaxial", "Both interfaces use copper Ethernet."}, {"Connect two 1000BASE-SX optical ports.", "SW1 [SX]  ---- SW2 [SX]", "Multimode fiber", "RJ45 copper", "Single-mode LX only", "Console cable", "1000BASE-SX uses multimode optical fiber."}, {"Connect to local serial console.", "Laptop ---- router CONSOLE", "Console cable", "LC fiber", "SFP DAC", "Coaxial", "Use a compatible console cable."}, {"Connect two 10GBASE-LR ports.", "R1 [LR] ---- R2 [LR]", "Single-mode fiber", "Multimode SX", "RJ45 copper", "Console cable", "10GBASE-LR uses single-mode fiber."}}
}
