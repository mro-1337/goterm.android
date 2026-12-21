package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// oldVGA is the palette earlier versions used (0xAA/0x55/0xFF levels).
var oldVGA = [16]RGB{
	{0x00, 0x00, 0x00}, {0xAA, 0x00, 0x00}, {0x00, 0xAA, 0x00}, {0xAA, 0x55, 0x00},
	{0x00, 0x00, 0xAA}, {0xAA, 0x00, 0xAA}, {0x00, 0xAA, 0xAA}, {0xAA, 0xAA, 0xAA},
	{0x55, 0x55, 0x55}, {0xFF, 0x55, 0x55}, {0x55, 0xFF, 0x55}, {0xFF, 0xFF, 0x55},
	{0x55, 0x55, 0xFF}, {0xFF, 0x55, 0xFF}, {0x55, 0xFF, 0xFF}, {0xFF, 0xFF, 0xFF},
}

// defaultPalette is the standard VGA palette (6-bit DAC values
// 0x2A/0x15/0x3F scaled to A8/54/FF), in ANSI order (1 = red, 4 = blue).
func defaultPalette() [16]RGB {
	return [16]RGB{
		{0x00, 0x00, 0x00}, {0xA8, 0x00, 0x00}, {0x00, 0xA8, 0x00}, {0xA8, 0x54, 0x00},
		{0x00, 0x00, 0xA8}, {0xA8, 0x00, 0xA8}, {0x00, 0xA8, 0xA8}, {0xA8, 0xA8, 0xA8},
		{0x54, 0x54, 0x54}, {0xFF, 0x54, 0x54}, {0x54, 0xFF, 0x54}, {0xFF, 0xFF, 0x54},
		{0x54, 0x54, 0xFF}, {0xFF, 0x54, 0xFF}, {0x54, 0xFF, 0xFF}, {0xFF, 0xFF, 0xFF},
	}
}

// ParseConsoleReg reads the ColorTable00..15 values of a Windows console
// .reg file (as in FixANSIColors.reg) and returns an ANSI-ordered palette.
// The registry stores COLORREF (0x00BBGGRR) in console order (bit0 = blue,
// bit2 = red), so both the byte order and the index order are converted.
func ParseConsoleReg(path string) ([16]RGB, error) {
	var pal [16]RGB
	b, err := os.ReadFile(path)
	if err != nil {
		return pal, err
	}
	if len(b) >= 2 && b[0] == 0xFF && b[1] == 0xFE { // UTF-16LE
		var r []rune
		for i := 2; i+1 < len(b); i += 2 {
			r = append(r, rune(uint16(b[i])|uint16(b[i+1])<<8))
		}
		b = []byte(string(r))
	}
	found := 0
	seen := [16]bool{}
	for _, ln := range strings.Split(string(b), "\n") {
		ln = strings.TrimSpace(ln)
		if !strings.HasPrefix(ln, "\"ColorTable") {
			continue
		}
		k, v, ok := strings.Cut(ln, "=")
		if !ok {
			continue
		}
		n, err := strconv.Atoi(strings.Trim(strings.TrimPrefix(k, "\"ColorTable"), "\" "))
		if err != nil || n < 0 || n > 15 || seen[n] {
			continue
		}
		v = strings.TrimPrefix(strings.TrimSpace(v), "dword:")
		x, err := strconv.ParseUint(v, 16, 32)
		if err != nil {
			continue
		}
		ansi := (n&1)<<2 | n&2 | (n&4)>>2 | n&8
		pal[ansi] = RGB{uint8(x), uint8(x >> 8), uint8(x >> 16)}
		seen[n] = true
		found++
	}
	if found < 16 {
		return pal, fmt.Errorf("found %d of 16 ColorTable entries", found)
	}
	return pal, nil
}

// UI roles. Each role is a (foreground, background) pair of palette
// indexes, so editing the palette recolors the interface and the roles can
// also be reassigned individually.
const (
	rBackdrop = iota
	rFrame
	rTitle
	rText
	rHilite
	rSelect
	rInput
	rStatus
	rShadow
	rError
	numRoles
)

var roleNames = [numRoles]string{
	"Desktop backdrop", "Window frame/body", "Window title", "Normal text",
	"Highlighted text", "Selection bar", "Input field", "Status/help line",
	"Window shadow", "Error window",
}

type RoleColor struct{ Fg, Bg uint8 }

func defaultRoles() [numRoles]RoleColor {
	return [numRoles]RoleColor{
		rBackdrop: {4, 0},  // blue on black shade
		rFrame:    {15, 4}, // white on blue
		rTitle:    {0, 7},  // black on grey
		rText:     {7, 4},  // grey on blue
		rHilite:   {14, 4}, // yellow on blue
		rSelect:   {0, 3},  // black on brown (classic menu bar)
		rInput:    {15, 0}, // white on black
		rStatus:   {0, 7},  // black on grey
		rShadow:   {8, 0},  // dark grey on black
		rError:    {15, 1}, // white on red
	}
}

type DialEntry struct {
	Name      string `json:"name"`
	Host      string `json:"host"`
	Port      int    `json:"port"`
	Conn      string `json:"conn"` // "telnet", "ssh", "rlogin" or "raw"
	Term      string `json:"term"`
	Mode      string `json:"mode"`  // screen mode name
	Music     int    `json:"music"` // 0 CSI|, 1 +BANSI, 2 +CSI M
	UTF8      bool   `json:"utf8"`
	BSDel     bool   `json:"bsdel"` // backspace sends DEL
	NoSound   bool   `json:"nosound"`
	NoResize  bool   `json:"noresize"` // ignore host resize requests
	Notes     string `json:"notes"`
	Last      string `json:"last"`
	Uploads   string `json:"uploads"`
	Password  string `json:"password"`
	RemoteDir string `json:"remotedir,omitempty"`
	User      string `json:"user"`
	Count     int    `json:"count"`
}

type Config struct {
	Palette       [16]RGB             `json:"palette"`
	Roles         [numRoles]RoleColor `json:"roles"`
	Entries       []DialEntry         `json:"entries,omitempty"` // legacy: now stored in goterm.lst
	DirSort       string              `json:"dirsort"`           // name, last or none
	ICE           bool                `json:"ice"`
	NineDot       bool                `json:"ninedot"`
	Scale         string              `json:"scale"` // fit, integer, stretch
	Smooth        bool                `json:"smooth"`
	BlockCur      bool                `json:"blockcursor"`
	Scrollback    int                 `json:"scrollback"`
	KeepOnClear   bool                `json:"sb_on_clear"`
	DownDir       string              `json:"downdir"`
	Sound         bool                `json:"sound"`
	Bell          bool                `json:"bell"`
	AutoCopy      bool                `json:"autocopy"`
	Term          string              `json:"term"`
	Mode          string              `json:"mode"`
	LastDir       string              `json:"lastdir"`
	Fullscreen    bool                `json:"fullscreen"`
	CacheMaxMB    int                 `json:"cachemaxmb"`  // audio cache limit, 0 = unlimited
	CacheClear    bool                `json:"cacheclear"`  // clear the audio cache at start-up
	NoHostMouse   bool                `json:"nohostmouse"` // ignore BBS mouse reporting
	PgScroll      bool                `json:"pgscroll"`    // PgUp/PgDn scroll the scrollback
	NoSplash      bool                `json:"nosplash"`    // skip the start-up logo
	NoUpdateCheck bool                `json:"noupdcheck"`  // do not look for a new version at start-up
	SkipVer       string              `json:"skipver"`     // release the user chose to skip
	NoResize      bool                `json:"noresize"`    // ignore host resize requests
	ModemSound    bool                `json:"modemsound"`  // Cozmo's Modem sound while connecting (off by default)
	ModemVol      string              `json:"modemvol"`    // 25%, 50% or 100%
	RIP           string              `json:"rip"`         // RIPscrip graphics: off, 1.54 or 3.0 (off by default)
	Themes        []Theme             `json:"themes"`
	Theme         string              `json:"theme"`
	UIPalette     [16]RGB             `json:"uipalette"`
	Border        [9]uint8            `json:"border"`
	Ver           int                 `json:"ver"`
	path          string
}

func newDefaultConfig() *Config {
	home, _ := os.UserHomeDir()
	return &Config{
		Palette: defaultPalette(), Roles: midnightRoles(), Theme: "Midnight Cyan", NoHostMouse: true, UIPalette: defaultPalette(), Border: borderDouble,
		Scale: "fit", Scrollback: 2000, KeepOnClear: true, Sound: true, Bell: true, AutoCopy: true,
		Term: "ansi-bbs", Mode: "80x25", CacheMaxMB: 500, ModemVol: "50%", CacheClear: true, DirSort: "name", NineDot: false, BlockCur: false,
		DownDir: filepath.Join(home, "Downloads"),
	}
}

// midnightRoles is the default interface color scheme (Midnight Cyan).
func midnightRoles() [numRoles]RoleColor {
	for _, t := range builtinThemes {
		if t.Name == "Midnight Cyan" {
			return t.Roles
		}
	}
	return defaultRoles()
}

// oldDefaultEntry reports whether e is one of the three sample entries that
// early versions put in a new directory.
func oldDefaultEntry(e DialEntry) bool {
	switch {
	case e.Name == "Synchronet BBS List" && e.Host == "telnet.synchro.net":
	case e.Name == "Level 29 BBS" && e.Host == "bbs.fozztexx.com":
	case e.Name == "Particles BBS" && e.Host == "particlesbbs.dyndns.org":
	default:
		return false
	}
	return true
}

func configPath() string {
	d, err := os.UserConfigDir()
	if err != nil || d == "" {
		d, _ = os.UserHomeDir()
	}
	return filepath.Join(d, "GoTerm", "config.json")
}

func LoadConfig() *Config {
	c := newDefaultConfig()
	c.path = configPath()
	if b, err := os.ReadFile(c.path); err == nil {
		json.Unmarshal(b, c)
	}
	if ents, err := ReadLstFile(c.lstPath()); err == nil {
		c.Entries = ents
	} else if len(c.Entries) > 0 || !fileExists(c.path) {
		defer c.Save() // first run or migration from config.json: create goterm.lst
	}
	if c.DirSort == "" {
		c.DirSort = "name"
	}
	if c.Theme == "SyncTERM Blue" {
		c.Theme = "Classic Blue" // renamed
	}
	if c.Theme == "Classic Blue" && c.Roles[rBackdrop] == (RoleColor{1, 0}) {
		c.Roles[rBackdrop] = RoleColor{4, 0} // was mistakenly red
	}
	if c.Ver < 2 {
		// Earlier builds let the theme browser overwrite the terminal
		// palette. Put the default back if it holds a built-in palette.
		for _, t := range builtinThemes {
			if c.Palette == t.Palette && t.Palette != defaultPalette() {
				c.Palette = defaultPalette()
			}
		}
		for _, p := range palPresets {
			if c.Palette == p.Pal && p.Pal != defaultPalette() {
				c.Palette = defaultPalette()
			}
		}
		c.Ver = 2
	}
	if c.Ver < 3 {
		// 1.18.1: the built-in sample BBSes are gone from the directory.
		keep := c.Entries[:0]
		for _, e := range c.Entries {
			if !oldDefaultEntry(e) {
				keep = append(keep, e)
			}
		}
		if len(keep) != len(c.Entries) {
			defer c.Save()
		}
		c.Entries = keep
		c.Ver = 3
		defer c.Save()
	}
	if c.Ver < 4 {
		// 1.19.1: selecting, copying and pasting must always work, so BBS mouse
		// reporting is off unless the user switches it on (Settings, Alt+M).
		c.NoHostMouse = true
		c.Ver = 4
		defer c.Save()
	}
	if c.Palette == oldVGA {
		c.Palette = defaultPalette()
	}
	if c.Border[0] == 0 && c.Border[1] == 0 {
		c.Border = borderDouble
	}
	if c.Scrollback < 100 {
		c.Scrollback = 100
	}
	return c
}

func (c *Config) Save() error {
	if c.path == "" {
		return nil
	}
	os.MkdirAll(filepath.Dir(c.path), 0o755)
	ents := c.Entries
	c.Entries = nil // the directory lives in goterm.lst
	b, _ := json.MarshalIndent(c, "", "  ")
	c.Entries = ents
	if err := writeLstFile(c.lstPath(), c.Entries); err != nil {
		return err
	}
	return os.WriteFile(c.path, b, 0o644)
}

// lstPath is the dialing directory file, next to config.json.
func (c *Config) lstPath() string { return filepath.Join(filepath.Dir(c.path), "goterm.lst") }
