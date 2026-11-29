package main

import (
	"fmt"
	"math/rand"
	"time"
)

type CCNAQuestion struct {
	Prompt, Diagram string
	Choices         [4]string
	Correct         int
	Explain         string
}
type ccnaCard struct{ prompt, diagram, correct, wrong1, wrong2, wrong3, explain string }

var ccnaBanks = map[string][]ccnaCard{
	"switching": {
		{"PC A and PC B are in different VLANs. What enables communication?", "PC A -- SW -- PC B", "Layer 3 routing", "Access port only", "PortFast", "MAC learning", "Inter-VLAN traffic needs a Layer 3 gateway."},
		{"Which port carries VLANs 10 and 20 between switches?", "SW1 ===== SW2", "802.1Q trunk", "Access port", "Routed port", "Console port", "A trunk carries multiple VLANs using tags."},
		{"Switch receives a frame for an unknown unicast MAC. Action?", "PC -- SW -- ?", "Flood within VLAN", "Drop all frames", "Send to router only", "Flood every VLAN", "Unknown unicast floods eligible ports in the same VLAN."},
		{"How does a switch learn its MAC table?", "PC --> SW", "Source MAC + ingress port", "Destination IP", "Destination MAC only", "TCP port", "The source MAC is learned on the incoming port."},
		{"Which switch is STP root?", "SW1 BID 4096 | SW2 BID 8192", "SW1", "SW2", "Both", "Neither", "The lowest bridge ID wins root election."},
		{"A host-facing port should forward immediately. Feature?", "PC -- SW", "PortFast", "Root guard", "Trunking", "VTP pruning", "PortFast is for edge ports, not switch-to-switch links."},
		{"An unexpected BPDU arrives on a protected edge port. Feature?", "PC port receives BPDU", "BPDU Guard", "DHCP relay", "NAT overload", "LACP passive", "BPDU Guard protects edge ports from unexpected BPDUs."},
		{"Which LACP pairing forms a bundle?", "SW1 == SW2", "Active + passive", "Passive + passive", "On + passive", "Access + routed", "At least one LACP side must actively initiate."},
		{"On an 802.1Q trunk, which VLAN is normally untagged?", "SW1 ===== SW2", "Native VLAN", "Voice VLAN always", "VLAN 10 always", "Every VLAN", "The native VLAN is normally sent untagged."},
		{"Two PCs share VLAN 10 and subnet. How is traffic forwarded?", "PC1 -- SW -- PC2", "Layer 2 switching", "Default route", "NAT", "OSPF", "Same-subnet hosts communicate at Layer 2."},
	},
	"routing": {
		{"Which route wins for 10.1.2.7?", "10/8 | 10.1/16 | 10.1.2/24", "10.1.2.0/24", "10.1.0.0/16", "10.0.0.0/8", "0.0.0.0/0", "Longest prefix match is checked first."},
		{"Same prefix: static AD 1 vs OSPF AD 110. Winner?", "R1: static + OSPF", "Static", "OSPF", "Both always", "Default route", "Lower administrative distance wins for same prefix."},
		{"Which OSPF metric is used?", "R1 -- R2 -- R3", "Cost", "Hop count", "MAC address", "TCP port", "OSPF uses interface cost to compute shortest paths."},
		{"What is the IPv4 default route prefix?", "R1 --> Internet", "0.0.0.0/0", "255.255.255.255/32", "127.0.0.0/8", "224.0.0.0/4", "A /0 matches any IPv4 destination if no longer match."},
		{"Host sends to an IP outside its subnet. Next L2 destination?", "PC -- R1 -- Remote", "Default gateway MAC", "Remote host MAC", "DNS server MAC", "Broadcast always", "The frame targets the next-hop router; IP stays remote."},
		{"Router decrements which field on forwarding IPv4?", "R1 --> R2", "TTL", "TCP window", "Source port", "VLAN ID", "TTL prevents endless routing loops."},
		{"What address type is FE80::/10?", "IPv6 interface", "Link-local", "Global unicast", "Multicast", "Loopback", "IPv6 link-local addresses are valid on the local link."},
		{"Which IPv6 protocol replaces ARP?", "IPv6 PC -- R1", "Neighbor Discovery", "DHCPv4", "STP", "NAT64", "ICMPv6 Neighbor Discovery resolves link-layer addresses."},
		{"What is required for OSPF neighbors on a shared link?", "R1 -- R2", "Compatible area and timers", "Identical router IDs", "Identical IP addresses", "Different subnet masks always", "Area, hello/dead timers and other parameters must match."},
		{"What does a connected route represent?", "R1 Gi0/0 up/up", "Directly attached subnet", "DNS cache", "MAC table", "Remote static route", "An addressed up/up interface installs its connected network."},
	},
	"services": {
		{"Put the initial DHCP exchange in order.", "Client <--> DHCP server", "Discover Offer Request ACK", "Offer Discover ACK Request", "Request ACK Discover Offer", "ACK Offer Request Discover", "DORA is the initial DHCP lease sequence."},
		{"DHCP server on another subnet. What is needed?", "PC -- R1 -- DHCP", "DHCP relay", "STP root", "PAT only", "DNS CNAME", "A relay forwards DHCP messages across routed boundaries."},
		{"DNS A record returns what?", "PC --> DNS", "IPv4 address", "IPv6 address", "MAC address", "VLAN ID", "A records map names to IPv4 addresses."},
		{"What does PAT use to share a public IP?", "LAN -- NAT -- WAN", "Transport port numbers", "VLAN tags", "MAC aging", "OSPF areas", "PAT distinguishes sessions with address and port mappings."},
		{"Which service synchronizes clocks?", "R1 --> Server", "NTP", "SNMP", "TFTP", "ARP", "NTP synchronizes device clocks."},
		{"Which protocol uses UDP 161 by default for polling?", "NMS --> Router", "SNMP", "SSH", "HTTP", "DHCP", "SNMP polling typically uses UDP 161."},
		{"Which service collects device log messages?", "Router --> Collector", "Syslog", "DHCP", "ARP", "LACP", "Syslog transports event messages to a collector."},
		{"Which protocol resolves a local IPv4 address to a MAC?", "PC -- LAN", "ARP", "DNS", "NTP", "OSPF", "ARP maps IPv4 next-hop addresses to MAC addresses."},
		{"Which secure protocol is preferred for remote CLI?", "Admin --> Router", "SSH", "Telnet", "FTP", "TFTP", "SSH encrypts remote administrative sessions."},
		{"Client has 169.254.x.x after DHCP timeout. Likely issue?", "PC -- SW -- DHCP", "DHCP lease failed", "OSPF root elected", "NAT complete", "DNS resolved", "IPv4 link-local address can indicate DHCP failure."},
	},
	"security": {
		{"ACL denies TCP destination port 23. Which service is blocked?", "Client --> ACL --> Server", "Telnet", "SSH", "HTTPS", "DNS", "Telnet commonly uses TCP 23."},
		{"Standard IPv4 ACL primarily matches which field?", "Packet --> ACL", "Source IPv4 address", "Destination TCP port", "Destination MAC", "VLAN ID", "Standard IPv4 ACLs match source IP addresses."},
		{"Which ACL rule is evaluated first?", "ACL line 10, 20, 30", "First matching rule", "Last matching rule", "Most specific always", "Random rule", "ACLs are processed top-down, first match wins."},
		{"What happens if no IPv4 ACL entry matches?", "Packet --> ACL", "Implicit deny", "Implicit permit", "OSPF lookup", "Flood all ports", "An implicit deny exists at the end of the ACL."},
		{"Which control limits learned MAC addresses on an access port?", "PC -- SW", "Port security", "NTP", "DNSSEC", "PAT", "Port security restricts source MAC addresses."},
		{"Which feature blocks rogue DHCP server messages?", "Rogue server -- SW", "DHCP snooping", "PortFast", "Static routing", "NAT overload", "DHCP snooping filters server messages on untrusted ports."},
		{"Which feature validates ARP using DHCP snooping bindings?", "PC -- SW", "Dynamic ARP Inspection", "LACP", "OSPF", "Syslog", "DAI can validate ARP against trusted bindings."},
		{"Which Wi-Fi security option is strongest here?", "Client -- AP", "WPA3-Personal", "WEP", "Open network", "WPA-TKIP", "WPA3 is preferred over legacy insecure alternatives."},
		{"Which management protocol encrypts CLI traffic?", "Admin --> Router", "SSH", "Telnet", "TFTP", "HTTP", "SSH protects the remote management session."},
		{"What wildcard mask matches a /24 subnet in an IOS ACL?", "ACL 192.168.1.0 /24", "0.0.0.255", "255.255.255.0", "0.0.255.255", "255.255.255.255", "Wildcard bits invert the /24 subnet mask."},
	},
}

func isCCNA(k string) bool { _, ok := ccnaBanks[k]; return ok }
func modernGame(k string) string {
	if v, ok := map[string]string{"catch": "switching", "memory": "services", "hunt": "routing", "dodge": "security"}[k]; ok {
		return v
	}
	return k
}
func ccnaName(k string) string {
	return map[string]string{"switching": "Switching Lab", "routing": "Routing Lab", "services": "IP Services", "security": "Security Lab", "packet": "Packet Journey", "acl": "Firewall Defender", "cable": "Cable Master", "vlan": "VLAN Builder"}[k]
}
func ccnaQuestion(k string, idx int, r *rand.Rand) CCNAQuestion {
	c := ccnaBanks[k][idx]
	if idx == 0 || k == "packet" || k == "acl" || k == "vlan" {
		c = dynamicCCNA(k, r)
	}
	q := CCNAQuestion{Prompt: c.prompt, Diagram: c.diagram, Choices: [4]string{c.correct, c.wrong1, c.wrong2, c.wrong3}, Explain: c.explain}
	r.Shuffle(4, func(i, j int) { q.Choices[i], q.Choices[j] = q.Choices[j], q.Choices[i] })
	for i, v := range q.Choices {
		if v == c.correct {
			q.Correct = i
		}
	}
	return q
}
func (q *Game) ccnaInit(n time.Time) {
	q.deadline = n.Add(90 * time.Second)
	q.rng = rand.New(rand.NewSource(rand.Int63()))
	q.ccnaOrder = q.rng.Perm(len(ccnaBanks[q.kind]))
	q.ccna = ccnaQuestion(q.kind, q.ccnaOrder[0], q.rng)
	q.ccnaAnswer = -1
}
func (q *Game) ccnaHit(i int, n time.Time) {
	if q.done(n) || q.ccnaAnswer >= 0 || i < 0 || i > 3 {
		return
	}
	q.ccnaAnswer = i
	if i == q.ccna.Correct {
		q.combo++
		q.score += 2
		if q.combo%3 == 0 {
			q.score++
		}
		q.feedback = "Correct! " + q.ccna.Explain
	} else {
		q.lives--
		q.combo = 0
		q.feedback = "Review: " + q.ccna.Explain
	}
	q.next = n.Add(3400 * time.Millisecond)
	q.trainingRound++
}
func (q *Game) ccnaNext(n time.Time) {
	if q.ccnaAnswer < 0 || n.Before(q.next) {
		return
	}
	if q.trainingRound >= len(q.ccnaOrder) {
		q.level = 9
		return
	}
	q.ccna = ccnaQuestion(q.kind, q.ccnaOrder[q.trainingRound], q.rng)
	q.ccnaAnswer = -1
	q.feedback = ""
}
func (p *Pet) ccnaBest(k string) int { return p.CCNABests[k] }
func (p *Pet) ccnaRecord(k string, score int) {
	if isCCNA(k) || k == "exam" {
		if p.CCNABests == nil {
			p.CCNABests = map[string]int{}
		}
		if score > p.CCNABests[k] {
			p.CCNABests[k] = score
		}
	}
}
func (q *Game) ccnaProgress() string {
	return fmt.Sprintf("%d/%d · streak %d", min(q.trainingRound+1-boolInt(q.ccnaAnswer >= 0), len(q.ccnaOrder)), len(q.ccnaOrder), q.combo)
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
func dynamicCCNA(k string, r *rand.Rand) ccnaCard {
	a := 10 + r.Intn(190)
	b := 1 + r.Intn(200)
	v := 10 + r.Intn(90)
	switch k {
	case "packet", "acl", "vlan":
		return practicalCard(k, r)
	case "routing":
		return ccnaCard{fmt.Sprintf("Longest-prefix match for 10.%d.%d.7?", a, b), fmt.Sprintf("R1: /8 | /16 | /24 | default"), fmt.Sprintf("10.%d.%d.0/24", a, b), fmt.Sprintf("10.%d.0.0/16", a), "10.0.0.0/8", "0.0.0.0/0", "The /24 is the most specific matching route."}
	case "switching":
		return ccnaCard{fmt.Sprintf("VLAN %d cannot cross trunk. Which change fixes it?", v), fmt.Sprintf("SW1 == trunk allows VLAN %d == SW2", v+1), fmt.Sprintf("Allow VLAN %d on trunk", v), "Enable PortFast on trunk", "Change management IP", "Disable MAC learning", "Both trunk ends must allow the required VLAN."}
	case "services":
		return ccnaCard{fmt.Sprintf("What gateway belongs in DHCP for this LAN?"), fmt.Sprintf("R1 LAN 10.%d.%d.1/24", a, b), fmt.Sprintf("10.%d.%d.1", a, b), fmt.Sprintf("10.%d.%d.0", a, b), fmt.Sprintf("10.%d.%d.255", a, b), "8.8.8.8", "Use the router LAN address, not network or broadcast."}
	case "security":
		port := []int{22, 23, 80, 443}[b%4]
		right, wrong := "Permit", "Deny"
		if port == 22 {
			right, wrong = wrong, right
		}
		return ccnaCard{fmt.Sprintf("ACL denies TCP dst %d, then permits IP. SSH?", port), "PC --> ACL --> TCP 22", right, wrong, "Flood", "Change source IP", "SSH uses TCP 22; the first matching rule decides."}
	}
	return ccnaBanks[k][0]
}
