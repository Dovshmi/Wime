# WIME — BAGIR v0.6 — Hardware Workshop

Portable Windows x64 game, 360 x 540 logical pixels. Extract ZIP and launch Wime.exe. No installation or dependencies. Unsigned executable. All networking and security operations are simulated locally; the CLI does not execute OS commands, contact devices, or alter real configuration. The same %APPDATA%/Bagir/network.json save is used as v4/v5. Back up that file if desired; don't run older versions concurrently.

## Version 0.6 — Hardware Workshop (current)
- `shutdown -h now` shuts down the simulated device (never the PC); `boot` starts it again. Legacy `standby` / `sleep` still work as aliases. Power recharges at 1 percentage point per 2 seconds while shut down, including elapsed offline time (24-hour cap), provided AC is connected. Traffic, cache and signal decay pause during shutdown; active faults do not disappear.
- Passive recovery: when online, fault-free and Traffic, Power, Cache OK and Wi-Fi quality are all at least 65%, gain one heart per minute. Keep the stats healthy rather than buying health via CLI.
- Seven physical fault types: SFP fiber, AC plug, antenna, cooling fan, RAM, Ethernet and line module. Drag the loose part in Home into its highlighted socket. Wrong drops reset, correct drops restore hardware. CLI diagnostic commands remain, but `repair`, `heal`, `reseat sfp`, `reseat antenna` and `restore power` only give guidance; no physical event can be resolved with a command.
- When health is 80% or lower and no fault is active, click SERVICE KIT (8 coins) to detach a random part and put it back. Restores 25 health points (+10 with Service bench); no coin or XP reward. The service part persists across saves.
- 18 random incidents plus optional service, 39 shop items, 6 games and 13 evolution stages. New equipment: Fast charger, Supercapacitor, Packet buffer, Cache scrubber, Efficient PSU, Health monitor, Service bench, Thermal sensor, ECC memory, Locking connectors, Rugged chassis, Link stabilizer and RF filter. Owned equipment takes effect automatically. Values and hardware are fictional gameplay abstractions, not real repair guidance.

## Version 0.5 — Hands-on Network Academy (historical)
- Home keeps the animated lab visible when diagnosing incidents or scanning Wi-Fi. The lower console scrolls with the mouse wheel; Latest returns to the newest output. The Wi-Fi meter or `wifi scan` displays compact live channel quality/noise cards below the lab; use `wifi set 1|6|11` to change channels and Console to return to output.
- SFP disconnection: drag the loose cyan fiber connector into the highlighted SFP socket on the router. A wrong drop returns it to its loose position; a correct drop restores optical link, animates link traffic and awards incident XP/coins once. `reseat sfp` only gives instructions. The UPS Restore control also supports a mouse-based power recovery; `restore power` still works. All equipment and networking are simulated (the optical socket is part of the fictional lab, not an exact model-specific hardware representation).
- Four former reflex games are replaced with CCNA-style scenarios: Switching Lab (`play switching`), Routing Lab (`play routing`), IP Services (`play services`), and Security Lab (`play security`). Each has 10 questions, including a randomized scenario, shuffled answer choices, simple topology notation, three lives, 90 seconds, streak bonuses and explanations. Mouse or keys 1–4. Previous game command aliases now open the new corresponding games; legacy scores remain in the save, separate from new CCNA high scores.
- Subnet Lab and CLI Sprint remain; CLI Sprint now has 40 commands, including 8 more Cisco IOS commands. All six games earn coins and XP. These are independent educational exercises, not official Cisco exam questions or a complete network simulator.
- Existing progress, 14 incident types, 13 evolution stages, 26 shop items and 360 × 540 window are retained.

## Earlier features (historical overview)
- 15 context-sensitive facial states: happy, blink, sleep, tired, curious, hungry, eating, sad, annoyed, worried, scared, sick, dizzy, excited/relieved (the last two share a sprite). Only eyes and mouth are drawn. All 13 device stages remain unchanged.
- Nine fault types. Three are stateful IOS-style configuration labs. Wrong next hops and invalid configuration modes cannot resolve the fault. Installing the fix is not enough: return to EXEC and verify connectivity. A simulated gateway varies each routing incident. `hint` gives the next step, and `diagnose` reports the symptom, not the full solution.
- Two additional games, for a total of six. Subnet Lab generates IPv4 addresses and /16–/30 prefixes, asks for network, mask, broadcast, first and last host, and usable host count. Four distinct choices, 60 seconds, three lives; keyboard 1–4 or mouse. Initially /24–/30; wider prefixes appear as rounds advance. No /31 or /32 special cases.
- CLI Sprint: 60-second copy-typing race, 32 commands across Cisco IOS, Juniper Junos, Alcatel/Nokia SR OS, Alcatel OmniSwitch AOS and FortiOS. Exact command words (case/whitespace normalized); Enter submits. Typo: retry; `skip` advances without points. Clipboard, history and autocomplete disabled during sprint. Both games have streak bonuses, XP, coins and persistent best scores.

## Troubleshooting
The lab uses simplified IOS-style syntax regardless of current pet hardware. It is not a complete Cisco emulator. Physical faults require mouse interaction; simulated security events use the CLI. All commands are simulated.

Routing incident: `ping 8.8.8.8` -> `show ip route` -> `configure terminal` -> `ip route 0.0.0.0 0.0.0.0 <displayed gateway>` -> `end` -> `ping 8.8.8.8`. `renew wan` no longer fixes missing routes.

Interface incident: `show ip interface brief` -> `configure terminal` -> `interface gigabitethernet0/0` -> `no shutdown` -> `end` -> `ping 8.8.8.8`.

DNS incident: `ping 8.8.8.8` may succeed while `ping example.com` fails. `show hosts` -> `configure terminal` -> `ip name-server 8.8.8.8` -> `end` -> `ping example.com`.

Other incidents: Wi-Fi/RF interference (`show wifi`, `channel 1/6/11` choosing a clear channel), SFP (`show interfaces`, then physically drag the loose fiber plug into the highlighted socket in Home; `reseat sfp` is a hint only), power (`show power`, then drag the AC plug into the UPS input), malware (`scan`, `quarantine`), hacker (`show security`, `lockout`). Hacker is 1% of random incidents and steals at most 16 coins per incident. First incident after 90 seconds online, next 120–240 seconds after resolution; health damage every 35 seconds while unresolved. No incident damage while closed. Ordinary offline care-stat decay remains. Ten hearts, no permanent death.

Care commands: `send`, `send burst`, `ping`, `flush`, `shutdown -h now`, `boot`. Arcade: `play subnet`, `play typing`, `play packets`, `play sequence`, `play route`, `play firewall`. `show levels`, `shop`, `help`, `log`, `hint`. Tab autocomplete and arrows for history outside CLI Sprint. Esc cancels a game.

## Command references
Cisco IOS default routes: https://www.cisco.com/c/en/us/support/docs/ip/routing-information-protocol-rip/16448-default.html
Junos operational mode: https://www.juniper.net/documentation/us/en/software/junos/cli-reference/topics/ref/command/show-interfaces-terse.html
Nokia SR OS: https://documentation.nokia.com/sr/25-10/7750-sr/books/services-configuration-reference/show-commands.html
FortiOS: https://docs.fortinet.com/document/fortigate/7.6.0/cli-troubleshooting-cheat-sheet/420966/cli-troubleshooting-cheat-sheet
OmniSwitch AOS syntax varies by model and software release; use device documentation in production.

## Build
Go 1.22+; run build.bat on Windows or `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -ldflags="-H windowsgui -s -w" -o Wime.exe .`.
`go test ./...` tests the game model, all incidents, save migration, the configuration labs, 10,000 generated subnet questions, typing score and timeout, and facial-state selection. The Windows GUI is cross-compiled; interactive Windows testing remains outstanding.

## Releases

Version 0.1 is the first public version of the Bagir prototype, published as Wime. The existing local save path is intentionally unchanged. On GitHub, the Windows build workflow tests and packages the executable; a successful main-branch or matching version-tag build publishes a release if that version does not already exist. Executables and local save data are excluded from Git. No license is specified yet.

## Version 0.2 — Living Lab
The lab viewport is 336 × 235 logical pixels (previously 336 × 170), and the status HUD is 53 pixels tall (previously 102). The larger animated device has a high-contrast face, eye highlights, blink/wink, mouth animation, idle motion, animated antennas, fault shake, and celebration effects. Rack lights, cables, monitor and cooling fan animate; optional items appear in the lab. The four-category market has 23 items; use the Shop tab, category tabs, next/previous page, or `buy <id>`. Gear/defense stays active once bought. Themes, LED colors and face packs are independently equipped. `face stock` resets the face pack. Functional upgrades: fan reduces cache drain by 25%, cooling reduces online power drain by 25%, analyzer reduces RF signal damage, spares reduce SFP damage, shield caps simulated hacker theft at eight coins, scanner reduces malware cache loss, and backup halves outage health damage. Existing UPS reduces power loss. Daily objective: resolve 3 incidents, complete 2 scoring games and perform 5 care actions; `mission` checks progress, `claim` awards 25 coins and 30 XP once per local day. Existing saves migrate automatically.

## Version 0.3 — Friendly Network Lab
Friendly rounded face and soft blue fault expressions; blink, gaze, smile, excited crescent eyes, animated mouth and subtle idle movement. Rounded interface, quieter lab grid and larger arcade selection tiles. In v0.3, clicking the lab fault message or typing `diagnose` expanded the incident console (v0.5 keeps the lab visible); use the mouse wheel to scroll previous output, `hint` for help and `home` or Lab view to return. The input displays the current CLI mode; common IOS abbreviations (`sh ip route`, `sh ip int br`, `int gi0/0`, `conf t`) are supported. All commands are local simulations.

Two new scenarios: incorrect next hop (inspect `show ip route`, remove wrong route with `no ip route 0.0.0.0 0.0.0.0 <wrong gateway>`, configure correct default route, `end`, `ping 8.8.8.8`); missing LAN DHCP pool (`show ip dhcp pool`, `configure terminal`, `ip dhcp pool BAGIR`, `network 10.0.0.0 255.255.255.0`, `default-router 10.0.0.1`, `end`, `renew client`). `renew client` is a game-only simulated lease request, not an IOS command. Earlier physical/security repairs remain game-specific. Eleven incidents total; previous saves remain compatible.

## Version 0.4 — Spectrum Lab
Rounded coral/red emotional faces: anger, fear, panic, frustration, hurt and critical health; animated gaze, blink and mouth. Home HUD keeps four readable percentage meters (Traffic, Power, Cache OK, Wi-Fi), ten hearts, active channel and XP within 53 pixels. Cache OK is available cache health, so higher is better. In v0.4, clicking the Wi-Fi meter or typing `wifi scan` opened the spectrum panel; v0.5 shows the compact lower-panel scan instead. The 2.4 GHz simulation models channels 1, 6 and 11, noise and link quality separately; values are game scores, not real RF measurements. The RF profile persists across saves. Interference may affect multiple channels, and a successful channel choice must reach at least 65% quality. Three new faults: appliance noise, office congestion and a loose antenna. For antenna faults, use `wifi inspect`, `reseat antenna`, `wifi scan` and `wifi set <channel>`. Legacy `show wifi` and `channel <n>` still work. `wifi status`, `wifi reset` (CH6), and `wifi auto` (requires purchased Smart channel module) are supported. RF analyzer recommends a channel; high-gain antenna adds 8 quality points before noise, RF shielding subtracts six noise points and halves RF incident damage. All these operations remain simulated. 14 incidents, 26 shop items, 6 games and 13 device stages.
