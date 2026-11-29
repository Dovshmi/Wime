package main

import "strings"

type Command struct{ Kind, Arg string }

var commandList = []string{"help", "send", "send burst", "ping", "flush", "shutdown -h now", "boot", "show version", "show status", "show levels", "levels", "upgrade", "play packets", "play sequence", "play route", "play firewall", "buy patch", "buy cables", "buy ups", "feed", "feed meal", "shower", "pet", "sleep", "wake", "play", "play catch", "play memory", "play hunt", "play dodge", "use bed", "use tree", "use bowl", "use rug", "use window", "use scratch", "use toy", "use shelf", "use tunnel", "buy shelf", "buy tunnel", "buy lamp", "furniture", "shop", "buy scarf", "buy crown", "buy forest", "buy void", "equip none", "equip loft", "equip scarf", "equip crown", "equip forest", "equip void", "status", "log", "home", "clear", "stop", "diagnose", "show faults", "show wifi", "channel 1", "channel 6", "channel 11", "ping 8.8.8.8", "show interfaces", "renew wan", "show power", "scan", "show security", "quarantine", "lockout", "play subnet", "play typing", "show ip route", "show ip interface brief", "show running-config", "show hosts", "show ip dns", "configure terminal", "interface gigabitethernet0/0", "no shutdown", "end", "ip route 0.0.0.0 0.0.0.0", "ip name-server 8.8.8.8", "ping gateway", "ping example.com", "hint"}

func init() {
	for _, it := range Items {
		commandList = append(commandList, "buy "+it.ID)
	}
	commandList = append(commandList, "play switching", "play routing", "play services", "play security", "mission", "claim", "lab", "face stock", "show ip dhcp pool", "show ip dhcp binding", "ip dhcp pool bagir", "renew client", "no ip route 0.0.0.0 0.0.0.0", "conf t", "int gi0/0", "exit", "wifi scan", "wifi status", "wifi inspect", "wifi set 1", "wifi set 6", "wifi set 11", "wifi auto", "wifi reset")
}
func normalize(s string) string {
	return strings.Join(strings.Fields(strings.TrimPrefix(strings.TrimSpace(strings.ToLower(s)), "/")), " ")
}
func parseCommand(s string) Command {
	f := strings.Fields(normalize(s))
	if len(f) == 0 {
		return Command{}
	}
	arg := strings.Join(f[1:], " ")
	k := f[0]
	switch normalize(s) {
	case "shutdown -h now":
		return Command{"sleep", ""}
	case "repair", "heal":
		return Command{"network", normalize(s)}
	case "diagnose", "show faults", "show wifi", "ping 8.8.8.8", "show interfaces", "renew wan", "reseat sfp", "show power", "restore power", "scan", "show security", "quarantine", "lockout":
		return Command{"network", normalize(s)}
	}
	if isLabCommand(normalize(s)) || advancedCommand(normalize(s)) {
		return Command{"network", canonicalLab(s)}
	}
	if k == "channel" || k == "wifi" || normalize(s) == "reseat antenna" {
		return Command{"network", normalize(s)}
	}
	switch k {
	case "send":
		if arg == "" || arg == "packet" {
			return Command{"care", "snack"}
		}
		if arg == "burst" {
			return Command{"care", "meal"}
		}
	case "ping", "flush":
		if arg == "" {
			return Command{"care", map[string]string{"ping": "pet", "flush": "wash"}[k]}
		}
	case "standby", "boot":
		if arg == "" {
			return Command{map[string]string{"standby": "sleep", "boot": "wake"}[k], ""}
		}
	case "levels", "upgrade":
		if arg == "" {
			return Command{"levels", ""}
		}
	case "show":
		switch arg {
		case "version", "status":
			return Command{"status", ""}
		case "levels":
			return Command{"levels", ""}
		}

	case "feed":
		if arg == "" || arg == "snack" {
			return Command{"care", "snack"}
		}
		if arg == "meal" {
			return Command{"care", "meal"}
		}
	case "snack", "meal", "pet", "heal":
		if arg == "" {
			return Command{"care", k}
		}
	case "wash", "shower", "bath":
		if arg == "" {
			return Command{"care", "wash"}
		}
	case "sleep", "wake":
		if arg == "" {
			return Command{k, ""}
		}
	case "mode":
		return Command{"mode", arg}
	case "career", "inventory", "achievements":
		if arg == "" {
			return Command{k, ""}
		}
	case "play", "game":
		if alias, ok := map[string]string{"packets": "catch", "sequence": "memory", "route": "hunt", "firewall": "dodge"}[arg]; ok {
			return Command{"play", alias}
		}
		if arg == "exam" || isCCNA(arg) || arg == "" || arg == "catch" || arg == "memory" || arg == "hunt" || arg == "dodge" || arg == "subnet" || arg == "typing" {
			return Command{"play", arg}
		}
		if arg == "star" {
			return Command{"play", "catch"}
		}
	case "buy", "equip":
		if _, ok := supplyFor(arg); ok {
			return Command{"equip", arg}
		}
		if alias, ok := map[string]string{"patch": "shelf", "cables": "tunnel", "ups": "lamp", "red": "scarf", "gold": "crown"}[arg]; ok {
			arg = alias
		}
		for _, i := range Items {
			if i.ID == arg {
				return Command{"equip", arg}
			}
		}
	case "room":
		if arg != "" {
			return parseCommand("equip " + arg)
		}
		return Command{"shop", ""}
	case "use", "go":
		if _, ok := spot(arg); ok {
			return Command{"use", arg}
		}
	case "furniture":
		if arg == "" {
			return Command{"furniture", ""}
		}
	case "help", "shop", "status", "log", "home", "clear", "stop", "mission", "claim", "lab":
		if arg == "" {
			return Command{k, ""}
		}
	case "face":
		if arg == "stock" {
			return Command{"face", "stock"}
		}
	case "?":
		return Command{"help", ""}
	}
	return Command{"unknown", normalize(s)}
}
func completion(s string) string {
	s = normalize(s)
	if s == "" {
		return ""
	}
	for _, c := range commandList {
		if strings.HasPrefix(c, s) && c != s {
			return c
		}
	}
	return ""
}
