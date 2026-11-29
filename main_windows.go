//go:build windows

package main

import (
	"fmt"
	"math/rand"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

const W = 360
const H = 540

var user = syscall.NewLazyDLL("user32.dll")
var gdi = syscall.NewLazyDLL("gdi32.dll")
var kernel = syscall.NewLazyDLL("kernel32.dll")

func u(n string) *syscall.LazyProc { return user.NewProc(n) }
func g(n string) *syscall.LazyProc { return gdi.NewProc(n) }

var (
	register   = u("RegisterClassExW")
	create     = u("CreateWindowExW")
	def        = u("DefWindowProcW")
	show       = u("ShowWindow")
	update     = u("UpdateWindow")
	getmsg     = u("GetMessageW")
	translate  = u("TranslateMessage")
	dispatch   = u("DispatchMessageW")
	quit       = u("PostQuitMessage")
	begin      = u("BeginPaint")
	end        = u("EndPaint")
	invalidate = u("InvalidateRect")
	timer      = u("SetTimer")
	killtimer  = u("KillTimer")
	client     = u("GetClientRect")
	adjust     = u("AdjustWindowRectEx")
	cursor     = u("LoadCursorW")
	setDPI     = u("SetProcessDPIAware")
	msgbox     = u("MessageBoxW")
	memdc      = g("CreateCompatibleDC")
	bitmap     = g("CreateCompatibleBitmap")
	selectobj  = g("SelectObject")
	delobj     = g("DeleteObject")
	deldc      = g("DeleteDC")
	blt        = g("StretchBlt")
	stock      = g("GetStockObject")
	brushcolor = g("SetDCBrushColor")
	fillrect   = u("FillRect")
	fontproc   = g("CreateFontW")
	textcolor  = g("SetTextColor")
	bkmode     = g("SetBkMode")
	drawtext   = u("DrawTextW")
)

type rect struct{ L, T, R, B int32 }
type point struct{ X, Y int32 }
type msg struct {
	Hwnd           uintptr
	Message        uint32
	WParam, LParam uintptr
	Time           uint32
	Pt             point
	Private        uint32
}
type paint struct {
	DC                 uintptr
	Erase              int32
	R                  rect
	Restore, IncUpdate int32
	Reserved           [32]byte
}
type wc struct {
	Size, Style                                             uint32
	Proc                                                    uintptr
	ClsExtra, WndExtra                                      int32
	Instance, Icon, Cursor, Background, Menu, Class, IconSm uintptr
}

func ptr(p unsafe.Pointer) uintptr { return uintptr(p) }
func wide(s string) *uint16        { v, _ := syscall.UTF16PtrFromString(s); return v }
func rgb(v uint32) uintptr         { return uintptr((v>>16)&255 | v&0xff00 | (v&255)<<16) }

var fonts map[string]uintptr

func initFonts() {
	fonts = map[string]uintptr{}
	for _, f := range []struct {
		k, face      string
		size, weight int
	}{{"tiny", "Segoe UI", 11, 500}, {"small", "Segoe UI", 12, 500}, {"body", "Segoe UI", 14, 500}, {"bold", "Segoe UI", 14, 700}, {"head", "Segoe UI", 21, 700}, {"mono", "Consolas", 12, 700}, {"big", "Segoe UI", 26, 700}} {
		p := wide(f.face)
		h, _, _ := fontproc.Call(uintptr(int32(-f.size)), 0, 0, 0, uintptr(f.weight), 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(p)))
		fonts[f.k] = h
	}
}

const bg uint32 = 0x0d1420
const panel uint32 = 0x182333
const edge uint32 = 0x2a3b50
const ink uint32 = 0xece8f9
const muted uint32 = 0x9ba2bb
const mint uint32 = 0x83f1c8
const purple uint32 = 0xb6a0ff
const pink uint32 = 0xf79ab8
const gold uint32 = 0xffcf83

func fill(dc uintptr, x, y, w, h int, c uint32) {
	if w <= 0 || h <= 0 {
		return
	}
	r := rect{int32(x), int32(y), int32(x + w), int32(y + h)}
	b, _, _ := stock.Call(18)
	brushcolor.Call(dc, rgb(c))
	fillrect.Call(dc, uintptr(unsafe.Pointer(&r)), b)
}
func frame(dc uintptr, x, y, w, h int, c uint32) {
	fill(dc, x, y, w, 1, c)
	fill(dc, x, y+h-1, w, 1, c)
	fill(dc, x, y, 1, h, c)
	fill(dc, x+w-1, y, 1, h, c)
}
func label(dc uintptr, x, y, w, h int, s, f string, c uint32, align int) {
	r := rect{int32(x), int32(y), int32(x + w), int32(y + h)}
	old, _, _ := selectobj.Call(dc, fonts[f])
	bkmode.Call(dc, 1)
	textcolor.Call(dc, rgb(c))
	p := wide(s)
	drawtext.Call(dc, uintptr(unsafe.Pointer(p)), ^uintptr(0), uintptr(unsafe.Pointer(&r)), uintptr(0x20|4|0x800|0x8000|align))
	selectobj.Call(dc, old)
}

// Rounded native GDI surfaces; stock objects are restored after each call.
var roundRect = g("RoundRect")
var ellipseProc = g("Ellipse")

func rounded(dc uintptr, x, y, w, h, r int, c uint32) {
	if w <= 0 || h <= 0 {
		return
	}
	b, _, _ := stock.Call(18)
	pen, _, _ := stock.Call(8)
	oldB, _, _ := selectobj.Call(dc, b)
	oldP, _, _ := selectobj.Call(dc, pen)
	brushcolor.Call(dc, rgb(c))
	roundRect.Call(dc, uintptr(x), uintptr(y), uintptr(x+w), uintptr(y+h), uintptr(r), uintptr(r))
	selectobj.Call(dc, oldP)
	selectobj.Call(dc, oldB)
}
func oval(dc uintptr, x, y, w, h int, c uint32) {
	if w <= 0 || h <= 0 {
		return
	}
	b, _, _ := stock.Call(18)
	pen, _, _ := stock.Call(8)
	oldB, _, _ := selectobj.Call(dc, b)
	oldP, _, _ := selectobj.Call(dc, pen)
	brushcolor.Call(dc, rgb(c))
	ellipseProc.Call(dc, uintptr(x), uintptr(y), uintptr(x+w), uintptr(y+h))
	selectobj.Call(dc, oldP)
	selectobj.Call(dc, oldB)
}
func card(dc uintptr, x, y, w, h int) {
	rounded(dc, x, y, w, h, 12, edge)
	rounded(dc, x+1, y+1, w-2, h-2, 11, panel)
}

type hit struct {
	x, y, w, h int
	fn         func()
}
type App struct {
	incidentClock                   time.Time
	incidentRNG                     *rand.Rand
	pet                             Pet
	motion                          CatMotion
	shopCategory                    int
	shopPage                        int
	arcadePage                      int
	path                            string
	tab                             int
	hits                            []hit
	status                          string
	statusUntil                     time.Time
	anim                            string
	animUntil                       time.Time
	game                            *Game
	saveErr                         bool
	lastSave                        time.Time
	hwnd                            uintptr
	loadErr                         bool
	input                           string
	history                         []string
	histIndex                       int
	lines                           []string
	help                            bool
	expanded                        bool
	wifiView                        bool
	scroll                          int
	cableDrag                       bool
	cableEnd, cablePort, cableLoose cablePoint
	cableVisible                    bool
	cableFlash                      time.Time
}

var a App

func (a *App) say(s, anim string) {
	a.status = s
	a.statusUntil = time.Now().Add(4 * time.Second)
	a.anim = anim
	a.animUntil = time.Now().Add(2600 * time.Millisecond)
	if s != "" {
		a.addLine(s)
	}
}
func (a *App) save() {
	if a.loadErr {
		return
	}
	a.saveErr = a.pet.Save(a.path) != nil
	a.lastSave = time.Now()
}
func (a *App) act(s string) {
	deviceBefore := a.pet.DeviceIndex()
	before := a.pet.Actions
	sleeping := a.pet.Sleeping
	msg := a.pet.Act(s, time.Now())
	anim := ""
	if before != a.pet.Actions || sleeping != a.pet.Sleeping {
		anim = s
	}
	a.say(msg, anim)
	a.checkEvolution(deviceBefore)
	a.save()
}
func (a *App) checkEvolution(before int) {
	if a.pet.DeviceIndex() > before {
		s := "UPGRADED: " + a.pet.Stage()
		a.pet.Log(s)
		a.say(s, "win")
		a.animUntil = time.Now().Add(5 * time.Second)
	}
}
func (a *App) click(x, y int) {
	for i := len(a.hits) - 1; i >= 0; i-- {
		h := a.hits[i]
		if x >= h.x && x < h.x+h.w && y >= h.y && y < h.y+h.h {
			h.fn()
			return
		}
	}
}
func (a *App) button(dc uintptr, x, y, w, h int, s, sub string, accent uint32, enabled bool, fn func()) {
	c := edge
	if enabled {
		c = accent
	}
	rounded(dc, x, y, w, h, 10, c)
	rounded(dc, x+1, y+1, w-2, h-2, 9, 0x202e40)
	if sub == "" {
		label(dc, x+4, y, w-8, h, s, "bold", c, 1)
	} else {
		label(dc, x+7, y+3, w-14, 19, s, "bold", c, 0)
		label(dc, x+7, y+22, w-14, h-24, sub, "tiny", muted, 0)
	}
	if enabled {
		a.hits = append(a.hits, hit{x, y, w, h, fn})
	}
}
func (a *App) draw(dc uintptr) {
	a.hits = nil
	a.cableVisible = false
	fill(dc, 0, 0, W, H, bg)
	rounded(dc, 12, 7, 32, 32, 10, 0x284b4b)
	oval(dc, 18, 16, 5, 8, mint)
	oval(dc, 30, 16, 5, 8, mint)
	rounded(dc, 24, 26, 5, 3, 3, mint)
	label(dc, 52, 3, 186, 24, "Bagir", "head", ink, 0)
	label(dc, 53, 26, 188, 14, "v0.7 / "+a.pet.GameMode()+" / "+a.pet.CareerRank(), "tiny", muted, 0)
	a.hits = append(a.hits, hit{12, 7, 228, 32, func() { a.setTab(5) }})

	card(dc, 250, 6, 98, 34)
	pixelIcon(dc, "coin", 259, 15, 2, gold)
	label(dc, 278, 6, 64, 34, fmt.Sprintf("%d", a.pet.Coins), "bold", gold, 2)
	if a.tab == 5 {
		a.careerScene(dc)
	} else if a.tab == 4 {
		a.evolutionScene(dc)
	} else if a.tab == 2 {
		a.shopScene(dc)
	} else if a.tab == 1 && a.game == nil {
		a.arcadeHub(dc)
	} else {
		if a.game != nil && a.tab == 1 {
			a.gameScene(dc)
			if !isCCNA(a.game.kind) {
				a.missionStrip(dc, 239)
			}
		} else {
			a.scene(dc)
		}
		a.stats(dc)
	}
	tabs := []struct{ name, icon string }{{"Home", "house"}, {"Arcade", "game"}, {"Shop", "bag"}, {"Levels", "book"}}
	for i, t := range tabs {
		x := 12 + i*85
		ii := i
		if ii == 3 {
			ii = 4
		}
		c := muted
		if a.tab == i || (a.tab == 4 && i == 3) {
			c = mint
			rounded(dc, x, 348, 80, 25, 10, 0x25453f)
		}
		pixelIcon(dc, t.icon, x+7, 356, 1, c)
		label(dc, x+21, 348, 57, 25, t.name, "small", c, 0)
		a.hits = append(a.hits, hit{x, 348, 80, 25, func() {
			a.setTab(ii)
			if ii == 0 {
				a.expanded = false
				a.wifiView = false
				a.scroll = 0
			}
		}})
	}
	switch a.tab {
	case 0:
		a.shell(dc)
	case 1:
		a.arcade(dc)
	case 2:
		a.store(dc)
	case 3:
		a.logPanel(dc)
	case 4:
		a.levelPanel(dc)
	case 5:
		a.careerPanel(dc)
	}
	a.prompt(dc)
	if a.saveErr || a.loadErr {
		label(dc, 12, 39, 336, 12, "SAVE UNAVAILABLE - check Bagir folder", "tiny", pink, 0)
	}
}
func (a *App) startGame(kind string) {
	if a.game != nil {
		a.say("A game is already running.", "")
		return
	}
	if !a.pet.CanPlay() {
		a.say("Device unavailable. Check diagnose.", "")
		return
	}
	a.tab = 1
	a.input = ""
	kind = modernGame(kind)
	a.game = NewGame(kind, time.Now())
	a.addLine("Arcade: " + kind)
}
func (a *App) finishGame() {
	if a.game == nil {
		return
	}
	q := a.game
	a.game = nil
	a.input = ""
	if isTyping(q.kind) || q.kind == "subnet" || isCCNA(q.kind) {
		a.tab = 0
		if q.feedback != "" {
			a.addLine(q.feedback)
		}
		a.addLine(fmt.Sprintf("%d rounds advanced | %d score", q.trainingRound, q.score))
	}
	if q.score == 0 {
		a.say("No points this time. Try again!", "lose")
		return
	}
	before := a.pet.DeviceIndex()
	a.say(a.pet.Reward(q.kind, q.score), "win")
	a.checkEvolution(before)
	a.save()
}
func (a *App) gameTick(n time.Time) {
	if a.game == nil {
		return
	}
	a.game.Tick(n)
	if a.game.done(n) {
		a.finishGame()
	}
}
func (a *App) gameHit(i int) {
	if a.game == nil {
		return
	}
	n := time.Now()
	a.game.Hit(i, n)
	if a.game.done(n) {
		a.finishGame()
	}
}
func redraw(hwnd uintptr) { invalidate.Call(hwnd, 0, 0) }
func wndProc(hwnd uintptr, m uint32, wp, lp uintptr) uintptr {
	switch m {
	case 0x000F:
		var ps paint
		dc, _, _ := begin.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		if dc != 0 {
			back, _, _ := memdc.Call(dc)
			bm, _, _ := bitmap.Call(dc, W, H)
			if back != 0 && bm != 0 {
				old, _, _ := selectobj.Call(back, bm)
				a.draw(back)
				var r rect
				client.Call(hwnd, uintptr(unsafe.Pointer(&r)))
				blt.Call(dc, 0, 0, uintptr(r.R), uintptr(r.B), back, 0, 0, W, H, 0x00CC0020)
				selectobj.Call(back, old)
			}
			if bm != 0 {
				delobj.Call(bm)
			}
			if back != 0 {
				deldc.Call(back)
			}
			end.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		}
		return 0
	case 0x0014:
		return 1
	case 0x020A:
		if a.tab == 0 {
			if int16(wp>>16) > 0 {
				a.scroll = min(75, a.scroll+3)
			} else {
				a.scroll = max(0, a.scroll-3)
			}
			redraw(hwnd)
		}
		return 0
	case 0x0201:
		var r rect
		client.Call(hwnd, uintptr(unsafe.Pointer(&r)))
		if r.R > 0 && r.B > 0 {
			x := int(int16(lp&0xffff)) * W / int(r.R)
			y := int(int16((lp>>16)&0xffff)) * H / int(r.B)
			if a.beginCableDrag(x, y) {
				u("SetCapture").Call(hwnd)
			} else {
				a.click(x, y)
			}
			redraw(hwnd)
		}
		return 0
	case 0x0200, 0x0202:
		if a.cableDrag {
			var r rect
			client.Call(hwnd, uintptr(unsafe.Pointer(&r)))
			if r.R > 0 && r.B > 0 {
				a.cableEnd = cablePoint{max(18, min(342, int(int16(lp&0xffff))*W/int(r.R))), max(82, min(253, int(int16((lp>>16)&0xffff))*H/int(r.B)))}
			}
			if m == 0x0202 {
				a.endCableDrag()
				u("ReleaseCapture").Call()
			}
			redraw(hwnd)
		}
		return 0
	case 0x0215:
		a.cableDrag = false
		return 0
	case 0x0100:
		switch wp {
		case 37, 39:
			if a.game != nil && a.game.kind == "dodge" {
				d := 1
				if wp == 37 {
					d = -1
				}
				a.gameHit(max(0, min(4, a.game.pos+d)))
			}
		case 9:
			if a.game != nil && isTyping(a.game.kind) {
				break
			}
			if c := completion(a.input); c != "" {
				a.input = c
			}
		case 38:
			if a.game == nil || !isTyping(a.game.kind) {
				a.historyMove(-1)
			}
		case 40:
			if a.game == nil || !isTyping(a.game.kind) {
				a.historyMove(1)
			}
		case 27:
			if a.game != nil {
				a.game = nil
				a.input = ""
				a.say("Game cancelled.", "")
			} else {
				a.input = ""
			}
		case 86:
			if v, _, _ := u("GetKeyState").Call(17); v&0x8000 != 0 {
				if a.game == nil || !isTyping(a.game.kind) {
					a.paste()
				}
			}
		}
		redraw(hwnd)
		return 0
	case 0x0102:
		switch wp {
		case 13:
			a.submit()
		case 8:
			if len(a.input) > 0 {
				a.input = a.input[:len(a.input)-1]
			}
		case 9, 22, 27:
		default:
			if wp >= 32 && wp <= 126 {
				if a.game != nil && !isTyping(a.game.kind) && a.tab == 1 && a.input == "" && wp >= 49 && wp <= 57 {
					a.gameHit(int(wp - 49))
				} else if len(a.input) < 64 {
					a.input += string(rune(wp))
				}
			}
		}
		redraw(hwnd)
		return 0
	case 0x0113:
		n := time.Now()
		a.pet.Tick(n)
		if n.Sub(a.incidentClock) >= time.Second {
			secs := int(n.Sub(a.incidentClock) / time.Second)
			a.incidentClock = n
			if msg := a.pet.AdvanceIncident(secs, a.incidentRNG); msg != "" {
				a.say(msg, "fault")
				a.save()
			}
		}
		a.gameTick(n)
		if n.Sub(a.lastSave) > 20*time.Second {
			a.save()
		}
		redraw(hwnd)
		return 0
	case 0x0002:
		killtimer.Call(hwnd, 1)
		a.pet.Tick(time.Now())
		a.save()
		quit.Call(0)
		return 0
	}
	v, _, _ := def.Call(hwnd, uintptr(m), wp, lp)
	return v
}
func main() {
	runtime.LockOSThread() // default Windows DPI virtualization keeps the fixed logical UI usable at high scale.
	mutexName := wide("Local\\BagirNetworkLabV4")
	mutex, _, mutexErr := kernel.NewProc("CreateMutexW").Call(0, 0, uintptr(unsafe.Pointer(mutexName)))
	if mutex != 0 {
		defer kernel.NewProc("CloseHandle").Call(mutex)
	}
	if mutexErr == syscall.Errno(183) {
		msgbox.Call(0, uintptr(unsafe.Pointer(wide("Bagir is already running."))), uintptr(unsafe.Pointer(wide("Bagir"))), 0x40)
		return
	}
	a.path = SavePath()
	var err error
	a.pet, err = LoadPet(a.path, time.Now())
	a.loadErr = err != nil
	a.lastSave = time.Now()
	a.incidentClock = time.Now()
	a.incidentRNG = rand.New(rand.NewSource(time.Now().UnixNano()))
	a.addLine("Network lab ready. Type help or diagnose.")
	if a.pet.Incident != nil {
		a.addLine("ALERT: " + a.pet.IncidentName())
	}
	a.histIndex = 0
	initFonts()
	defer func() {
		for _, f := range fonts {
			delobj.Call(f)
		}
	}()
	inst, _, _ := kernel.NewProc("GetModuleHandleW").Call(0)
	class := wide("BagirNetworkWindowV6")
	cur, _, _ := cursor.Call(0, 32512)
	c := wc{Size: uint32(unsafe.Sizeof(wc{})), Style: 3, Proc: syscall.NewCallback(wndProc), Instance: inst, Cursor: cur, Class: uintptr(unsafe.Pointer(class))}
	atom, _, _ := register.Call(uintptr(unsafe.Pointer(&c)))
	if atom == 0 {
		return
	}
	style := uintptr(0x00CA0000)
	r := rect{0, 0, W, H}
	adjust.Call(uintptr(unsafe.Pointer(&r)), style, 0, 0)
	title := wide("Wime | Bagir Network Lab v0.7")
	hw, _, _ := create.Call(0, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(title)), style, 0x80000000, 0x80000000, uintptr(r.R-r.L), uintptr(r.B-r.T), 0, 0, inst, 0)
	if hw == 0 {
		return
	}
	a.hwnd = hw
	if a.loadErr {
		msgbox.Call(hw, uintptr(unsafe.Pointer(wide("Your save could not be read. Bagir will run in temporary mode to protect your existing file."))), uintptr(unsafe.Pointer(wide("Bagir"))), 0x30)
	}
	a.save()
	show.Call(hw, 1)
	update.Call(hw)
	timer.Call(hw, 1, 33, 0)
	var m msg
	for {
		v, _, _ := getmsg.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(v) <= 0 {
			break
		}
		translate.Call(uintptr(unsafe.Pointer(&m)))
		dispatch.Call(uintptr(unsafe.Pointer(&m)))
	}
}
