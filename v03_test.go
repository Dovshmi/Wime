package main

import (
	"strings"
	"testing"
	"time"
)

func TestWrongRouteAndDHCP(t *testing.T) {
	p := NewPet(time.Now())
	p.startIncident("routewrong")
	if !strings.Contains(strings.Join(p.NetworkCommand("sh ip route"), " "), p.wrongGateway()) {
		t.Fatal("missing incorrect route")
	}
	p.NetworkCommand("conf t")
	p.NetworkCommand("ip route 0.0.0.0 0.0.0.0 " + p.gateway())
	if p.Incident.Step != 0 {
		t.Fatal("route replacement bypass")
	}
	p.NetworkCommand("no ip route 0.0.0.0 0.0.0.0 " + p.wrongGateway())
	p.NetworkCommand("ip route 0.0.0.0 0.0.0.0 " + p.gateway())
	p.NetworkCommand("end")
	p.NetworkCommand("ping 8.8.8.8")
	if p.Incident != nil {
		t.Fatal("route not restored")
	}
	p.startIncident("dhcp")
	p.NetworkCommand("renew client")
	p.NetworkCommand("conf t")
	p.NetworkCommand("ip dhcp pool bagir")
	p.NetworkCommand("default-router 10.0.0.1")
	if p.Incident.Step != 0 {
		t.Fatal("pool without network")
	}
	p.NetworkCommand("network 10.0.0.0 255.255.255.0")
	p.NetworkCommand("default-router 10.0.0.1")
	p.NetworkCommand("renew client")
	if p.Incident == nil {
		t.Fatal("mode bypass")
	}
	p.NetworkCommand("end")
	p.NetworkCommand("renew client")
	if p.Incident != nil {
		t.Fatal("lease not restored")
	}
}
func TestFaceAndConsole(t *testing.T) {
	for _, f := range []string{"happy", "scared", "sick", "worried", "sleep", "excited"} {
		for ms := int64(0); ms < 10000; ms += 20 {
			p := facePose(f, ms)
			if p.Height < 3 || p.Height > 19 || p.Mouth == "" {
				t.Fatal(f, p)
			}
		}
	}
	if facePose("worried", 100).Height != 3 || !facePose("worried", 1000).Worried {
		t.Fatal("fault blink")
	}
	for _, s := range wrapConsole("Bagir# ip route 0.0.0.0 0.0.0.0 192.168.100.1", 20) {
		if len(s) > 20 {
			t.Fatal(s)
		}
	}
	sum := 0
	for _, f := range Faults {
		sum += f.Weight
	}
	if sum != 100 {
		t.Fatal(sum)
	}
}

func TestNewConfigurationSave(t *testing.T) {
	n := time.Now()
	p := NewPet(n)
	p.startIncident("dhcp")
	p.NetworkCommand("conf t")
	p.NetworkCommand("ip dhcp pool bagir")
	p.NetworkCommand("network 10.0.0.0 255.255.255.0")
	path := t.TempDir() + "/network.json"
	if err := p.Save(path); err != nil {
		t.Fatal(err)
	}
	q, err := LoadPet(path, n)
	if err != nil || q.Incident == nil || !q.Incident.DHCPNetwork || q.Prompt() != "B(dhcp-config)#" {
		t.Fatal(q, err)
	}
	q.NetworkCommand("default-router 10.0.0.1")
	q.NetworkCommand("end")
	q.NetworkCommand("renew client")
	if q.Incident != nil {
		t.Fatal("dhcp migration")
	}
}
