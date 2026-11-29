package main

import (
	"fmt"
	"math/rand"
	"time"
)

type SubnetQuestion struct {
	IP          string
	Prefix      int
	Task        string
	Options     [4]string
	Correct     int
	Explanation string
}

func ipv4(v uint32) string { return fmt.Sprintf("%d.%d.%d.%d", v>>24, (v>>16)&255, (v>>8)&255, v&255) }
func subnetQuestion(r *rand.Rand, round int) SubnetQuestion {
	prefixes := []int{24, 25, 26, 27, 28, 29, 30, 23, 22, 21, 20, 19, 18, 17, 16}
	limit := 7 + min(8, round/3)
	p := prefixes[r.Intn(limit)]
	ip := uint32(10)<<24 | uint32(r.Intn(256))<<16 | uint32(r.Intn(256))<<8 | uint32(r.Intn(256))
	mask := ^uint32(0) << (32 - p)
	net := ip & mask
	bc := net | ^mask
	count := uint32(1) << (32 - p)
	q := SubnetQuestion{IP: ipv4(ip), Prefix: p}
	var correct string
	var choices []string
	switch round % 6 {
	case 0:
		q.Task = "Network address"
		correct = ipv4(net)
		choices = []string{ipv4(bc), ipv4(net + 1), ipv4(net + count), ipv4(net - 1)}
	case 1:
		q.Task = "Subnet mask"
		correct = ipv4(mask)
		choices = []string{ipv4(^uint32(0) << (33 - p)), ipv4(^uint32(0) << (31 - p)), ipv4(^mask), ipv4(0xffffff00)}
	case 2:
		q.Task = "Broadcast address"
		correct = ipv4(bc)
		choices = []string{ipv4(net), ipv4(bc - 1), ipv4(bc + 1), ipv4(net + 1)}
	case 3:
		q.Task = "First usable host"
		correct = ipv4(net + 1)
		choices = []string{ipv4(net), ipv4(net + 2), ipv4(bc), ipv4(bc - 1)}
	case 4:
		q.Task = "Last usable host"
		correct = ipv4(bc - 1)
		choices = []string{ipv4(bc), ipv4(net), ipv4(bc + 1), ipv4(bc - 2)}
	case 5:
		q.Task = "Usable host count"
		correct = fmt.Sprint(count - 2)
		choices = []string{fmt.Sprint(count), fmt.Sprint(count - 1), fmt.Sprint(count*2 - 2), fmt.Sprint(count / 2)}
	}
	opts := []string{correct}
	seen := map[string]bool{correct: true}
	for _, v := range choices {
		if !seen[v] {
			opts = append(opts, v)
			seen[v] = true
		}
		if len(opts) == 4 {
			break
		}
	}
	for len(opts) < 4 {
		v := ipv4(r.Uint32())
		if !seen[v] {
			opts = append(opts, v)
			seen[v] = true
		}
	}
	r.Shuffle(4, func(i, j int) { opts[i], opts[j] = opts[j], opts[i] })
	copy(q.Options[:], opts)
	for i, v := range opts {
		if v == correct {
			q.Correct = i
		}
	}
	q.Explanation = correct
	return q
}

type CLIQuestion struct{ Vendor, Task, Text string }

var cliBank = []CLIQuestion{
	{"CISCO IOS", "Spanning tree status", "show spanning-tree"}, {"CISCO IOS", "EtherChannel summary", "show etherchannel summary"}, {"CISCO IOS", "MAC address table", "show mac address-table"}, {"CISCO IOS", "IPv6 routing table", "show ipv6 route"}, {"CISCO IOS", "DHCP bindings", "show ip dhcp binding"}, {"CISCO IOS", "NAT translations", "show ip nat translations"}, {"CISCO IOS", "IPv4 ACLs", "show ip access-lists"}, {"CISCO IOS", "CDP neighbors", "show cdp neighbors"},
	{"CISCO IOS", "IPv4 routing table", "show ip route"}, {"CISCO IOS", "Interface summary", "show ip interface brief"}, {"CISCO IOS", "ARP table", "show ip arp"}, {"CISCO IOS", "OSPF neighbors", "show ip ospf neighbor"}, {"CISCO IOS", "BGP summary", "show ip bgp summary"}, {"CISCO IOS", "VLAN summary (switch)", "show vlan brief"}, {"CISCO IOS", "Trunk ports (switch)", "show interfaces trunk"}, {"CISCO IOS", "Running configuration", "show running-config"},
	{"JUNIPER JUNOS", "Interface summary", "show interfaces terse"}, {"JUNIPER JUNOS", "Routing table", "show route"}, {"JUNIPER JUNOS", "BGP summary", "show bgp summary"}, {"JUNIPER JUNOS", "OSPF neighbors", "show ospf neighbor"}, {"JUNIPER JUNOS", "Hardware inventory", "show chassis hardware"}, {"JUNIPER JUNOS", "ARP table", "show arp"}, {"JUNIPER JUNOS", "Configuration as set commands", "show configuration | display set"},
	{"ALCATEL / NOKIA SR OS", "Routing table", "show router route-table"}, {"ALCATEL / NOKIA SR OS", "Ports", "show port"}, {"ALCATEL / NOKIA SR OS", "Router interfaces", "show router interface"}, {"ALCATEL / NOKIA SR OS", "ARP table", "show router arp"}, {"ALCATEL / NOKIA SR OS", "BGP summary", "show router bgp summary"}, {"ALCATEL / NOKIA SR OS", "Service summary", "show service service-using"},
	{"ALCATEL OMNISWITCH AOS", "IP interfaces", "show ip interface"}, {"ALCATEL OMNISWITCH AOS", "VLANs", "show vlan"}, {"ALCATEL OMNISWITCH AOS", "Routing table", "show ip routes"}, {"ALCATEL OMNISWITCH AOS", "Learned MAC addresses", "show mac-learning"},
	{"FORTIGATE FORTIOS", "Routing table", "get router info routing-table all"}, {"FORTIGATE FORTIOS", "System status", "get system status"}, {"FORTIGATE FORTIOS", "Session list", "diagnose sys session list"}, {"FORTIGATE FORTIOS", "Interface summary", "get system interface"}, {"FORTIGATE FORTIOS", "Ping test", "execute ping 8.8.8.8"}, {"FORTIGATE FORTIOS", "Kernel routes", "diagnose ip route list"}, {"FORTIGATE FORTIOS", "OSPF status", "get router info ospf status"},
}

func (q *Game) trainingInit(n time.Time) {
	q.deadline = n.Add(60 * time.Second)
	q.rng = rand.New(rand.NewSource(rand.Int63()))
	q.lives = 3
	q.trainingRound = 0
	if q.kind == "subnet" {
		q.subnet = subnetQuestion(q.rng, 0)
	} else {
		q.cliOrder = q.rng.Perm(len(cliBank))
		q.cli = cliBank[q.cliOrder[0]]
	}
}
func (q *Game) nextTraining() {
	q.trainingRound++
	if q.kind == "subnet" {
		q.subnet = subnetQuestion(q.rng, q.trainingRound)
	} else {
		if q.trainingRound%len(q.cliOrder) == 0 {
			q.cliOrder = q.rng.Perm(len(cliBank))
		}
		q.cli = cliBank[q.cliOrder[q.trainingRound%len(q.cliOrder)]]
	}
}
func (q *Game) subnetHit(i int, n time.Time) {
	if q.done(n) || i < 0 || i > 3 {
		return
	}
	if i == q.subnet.Correct {
		q.combo++
		q.score += 2
		if q.combo%3 == 0 {
			q.score++
		}
		q.feedback = "Correct: " + q.subnet.Explanation
	} else {
		q.combo = 0
		q.lives--
		q.feedback = "Answer: " + q.subnet.Explanation
	}
	q.nextTraining()
}
func (q *Game) typeAnswer(s string, n time.Time) {
	if q.done(n) {
		return
	}
	if normalize(s) == normalize(q.cli.Text) {
		q.combo++
		q.score += 2
		if q.combo%3 == 0 {
			q.score++
		}
		q.feedback = "Correct! Keep typing."
		q.nextTraining()
	} else {
		q.combo = 0
		q.mistakes++
		q.feedback = "Typo - retry or type skip."
	}
}
func (q *Game) skipCLI(n time.Time) {
	if q.done(n) {
		return
	}
	q.combo = 0
	q.mistakes++
	q.feedback = "Skipped: " + q.cli.Text
	q.nextTraining()
}
