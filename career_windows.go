//go:build windows

package main

import "fmt"

func (a *App) careerScene(dc uintptr) {
	card(dc, 12, 48, 336, 294)
	label(dc, 22, 53, 315, 27, "Engineer career", "head", ink, 0)
	label(dc, 22, 81, 315, 19, fmt.Sprintf("%s  |  %d XP", a.pet.CareerRank(), a.pet.CareerXP()), "small", mint, 0)
	for i, n := range careerNames {
		y := 107 + i*26
		c := muted
		if i <= a.pet.CareerIndex() {
			c = mint
		}
		if i == a.pet.CareerIndex() {
			rounded(dc, 19, y, 322, 24, 7, 0x25453f)
			c = gold
		}
		pixelIcon(dc, "star", 25, y+6, 1, c)
		label(dc, 43, y, 222, 24, n, "small", c, 0)
		label(dc, 263, y, 70, 24, fmt.Sprint(careerThresholds[i]), "mono", c, 2)
	}
	label(dc, 22, 317, 314, 18, fmt.Sprintf("%d badges | %d faults fixed | %d games", len(a.pet.Achievements()), a.pet.Resolved, a.pet.Games), "tiny", muted, 0)
}
func (a *App) careerPanel(dc uintptr) {
	card(dc, 12, 380, 336, 94)
	label(dc, 20, 383, 320, 19, "GAME MODE", "mono", gold, 0)
	for i, m := range []string{"relaxed", "noc", "hardcore", "work"} {
		mode := m
		c := muted
		if a.pet.GameMode() == m {
			c = mint
		}
		a.button(dc, 20+i*80, 406, 77, 24, m, "", c, true, func() { a.say(a.pet.SetMode(mode), ""); a.save() })
	}
	desc := map[string]string{"relaxed": "Gentle decay and fewer faults.", "noc": "Standard incidents and rewards.", "hardcore": "Faster damage; advanced faults and bonus XP.", "work": "Incidents paused; very slow stat decay."}[a.pet.GameMode()]
	label(dc, 20, 438, 320, 19, desc, "tiny", ink, 0)
}
