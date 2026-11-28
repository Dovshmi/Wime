package main

import "testing"

func TestCommands(t *testing.T) {
	for _, v := range []struct{ in, k, a string }{{" /FEED  meal ", "care", "meal"}, {"shower", "care", "wash"}, {"wake", "wake", ""}, {"play memory", "play", "memory"}, {"buy scarf", "equip", "scarf"}, {"room forest", "equip", "forest"}, {"feed nonsense", "unknown", "feed nonsense"}, {"sleep now", "unknown", "sleep now"}, {"", "", ""}} {
		c := parseCommand(v.in)
		if c.Kind != v.k || c.Arg != v.a {
			t.Fatalf("%s: %+v", v.in, c)
		}
	}
	if completion("sho") != "show version" || completion("showe") != "shower" || completion("play m") != "play memory" {
		t.Fatal("completion")
	}
}
