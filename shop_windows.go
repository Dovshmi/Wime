//go:build windows

package main

import (
	"fmt"
	"time"
)

func (a *App) missionStrip(dc uintptr, y int) {
	card(dc, 12, y, 336, 44)
	a.pet.RefreshMission(time.Now())
	r, g, c := a.pet.MissionProgress()
	label(dc, 20, y+2, 240, 17, "DAILY OBJECTIVE", "mono", gold, 0)
	msg := fmt.Sprintf("FIX %d/3  GAME %d/2  CARE %d/5", r, g, c)
	if a.pet.Mission.Claimed {
		msg = "COMPLETE / NEW MISSION TOMORROW"
	}
	label(dc, 20, y+20, 245, 19, msg, "tiny", muted, 0)
	if !a.pet.Mission.Claimed && r == 3 && g == 2 && c == 5 {
		a.button(dc, 263, y+6, 77, 31, "CLAIM", "", mint, true, func() {
			before := a.pet.DeviceIndex()
			a.say(a.pet.ClaimMission(time.Now()), "win")
			a.checkEvolution(before)
			a.save()
		})
	}
}
func (a *App) shopScene(dc uintptr) {
	card(dc, 12, 48, 336, 294)
	label(dc, 20, 51, 318, 25, "Lab market", "head", ink, 0)
	for i, cat := range shopCategories {
		x := 18 + i*65
		idx := i
		c := muted
		if i == a.shopCategory {
			c = mint
		}
		a.button(dc, x, 78, 63, 25, map[string]string{"Themes": "Themes", "Lab gear": "Gear", "Defense": "Defense", "Face & LEDs": "Faces", "Spares": "Spares"}[cat], "", c, true, func() { a.shopCategory = idx; a.shopPage = 0 })
	}
	var list []Item
	for _, it := range Items {
		if shopDetails[it.ID].Category == shopCategories[a.shopCategory] {
			list = append(list, it)
		}
	}
	pages := max(1, (len(list)+3)/4)
	a.shopPage = min(a.shopPage, pages-1)
	for j, it := range list[a.shopPage*4 : min(len(list), a.shopPage*4+4)] {
		y := 110 + j*49
		id := it.ID
		d := shopDetails[id]
		c := purple
		status := fmt.Sprintf("%dc", it.Price)
		if it.Kind == "supply" {
			status = fmt.Sprintf("%dc x%d", it.Price, a.pet.Stock[id])
		}
		if a.pet.CareerIndex() < rankRequirements[id] && !a.pet.Owned[id] {
			status = "LOCKED"
			d.Description = "Rank: " + careerNames[rankRequirements[id]]
		}
		if a.pet.Owned[id] {
			c = mint
			status = "OWNED"
		}
		if a.pet.Equipped(id) {
			status = "ACTIVE"
		}
		if it.Kind == "furniture" && a.pet.Owned[id] {
			status = "ACTIVE"
		}
		card(dc, 19, y, 322, 45)
		icon := d.Icon
		if icon == "snow" {
			icon = "spark"
		}
		pixelIcon(dc, icon, 27, y+10, 3, c)
		label(dc, 57, y+2, 202, 19, it.Name, "bold", ink, 0)
		label(dc, 57, y+22, 202, 18, d.Description, "tiny", muted, 0)
		label(dc, 265, y+2, 69, 19, status, "mono", c, 2)
		label(dc, 265, y+22, 69, 17, map[bool]string{true: "EQUIP", false: "BUY"}[a.pet.Owned[id]], "tiny", c, 2)
		if !a.pet.Owned[id] || it.Kind != "furniture" {
			a.hits = append(a.hits, hit{19, y, 322, 45, func() { a.say(a.pet.Equip(id), "pet"); a.save() }})
		}
	}
	label(dc, 101, 309, 158, 25, fmt.Sprintf("PAGE %d / %d", a.shopPage+1, pages), "mono", muted, 1)
	a.button(dc, 20, 310, 76, 25, "< PREV", "", purple, a.shopPage > 0, func() { a.shopPage-- })
	a.button(dc, 265, 310, 76, 25, "NEXT >", "", purple, a.shopPage+1 < pages, func() { a.shopPage++ })
}
func (a *App) store(dc uintptr) {
	card(dc, 12, 380, 336, 94)
	label(dc, 20, 383, 320, 19, "BUILD YOUR OWN NETWORK LAB", "mono", gold, 0)
	count := 0
	for _, it := range Items {
		if a.pet.Owned[it.ID] || a.pet.Stock[it.ID] > 0 {
			count++
		}
	}
	label(dc, 20, 405, 320, 18, fmt.Sprintf("%d / %d items unlocked | click to buy", count, len(Items)), "small", ink, 0)
	if a.status != "" && time.Now().Before(a.statusUntil) {
		label(dc, 20, 426, 320, 20, a.status, "mono", mint, 0)
	} else {
		label(dc, 20, 426, 320, 20, "Gear and defense modules work automatically.", "tiny", muted, 0)
	}
	label(dc, 20, 450, 320, 18, "CLI: buy <item> | equip <item> | face stock", "tiny", muted, 0)
}
