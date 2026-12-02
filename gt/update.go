package main

// Self-update: look for a newer release on GitHub and, on desktop builds,
// download it and replace the running program. Android builds only tell the
// user where the new APK is (the APK is installed by Android, not by us).

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const (
	updRepoDesktop = "mro-1337/goterm"
	updRepoAndroid = "mro-1337/goterm.android"
)

var updAPI = "https://api.github.com/repos/" // overridden by tests

type relInfo struct {
	Tag    string
	Body   string
	Page   string
	Assets map[string]string // file name -> download address
}

func updRepo() string {
	if updMode == "engine" {
		return updRepoAndroid
	}
	return updRepoDesktop
}

// fetchLatest asks GitHub for the newest published release.
func fetchLatest(repo string) (*relInfo, error) {
	url := updAPI + repo + "/releases/latest"
	get := func(insecure bool) ([]byte, error) {
		resp, err := webClient(insecure).Get(url)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		if resp.StatusCode != 200 {
			return nil, fmt.Errorf("GitHub answered: %s", resp.Status)
		}
		return io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	}
	b, err := get(false)
	if err != nil && isCertError(err) {
		b, err = get(true) // only reads the version number and notes
	}
	if err != nil {
		return nil, err
	}
	var j struct {
		Tag    string `json:"tag_name"`
		Body   string `json:"body"`
		Page   string `json:"html_url"`
		Assets []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if err := json.Unmarshal(b, &j); err != nil || j.Tag == "" {
		return nil, errors.New("Could not read the release information from GitHub.")
	}
	r := &relInfo{Tag: j.Tag, Body: j.Body, Page: j.Page, Assets: map[string]string{}}
	for _, a := range j.Assets {
		r.Assets[a.Name] = a.URL
	}
	return r, nil
}

// verParts turns "v1.18.1" into [1 18 1].
func verParts(s string) []int {
	s = strings.TrimPrefix(strings.TrimSpace(s), "v")
	var out []int
	for _, p := range strings.Split(s, ".") {
		n := 0
		for _, c := range p {
			if c < '0' || c > '9' {
				break
			}
			n = n*10 + int(c-'0')
		}
		out = append(out, n)
	}
	return out
}

// newerVersion reports whether a is a later version than b.
func newerVersion(a, b string) bool {
	x, y := verParts(a), verParts(b)
	for i := 0; i < len(x) || i < len(y); i++ {
		var p, q int
		if i < len(x) {
			p = x[i]
		}
		if i < len(y) {
			q = y[i]
		}
		if p != q {
			return p > q
		}
	}
	return false
}

// updAssetName is the release file for this system, e.g. goterm-1.19.0-windows-x64.zip.
func updAssetName(tag, goos, goarch string) string {
	arch := map[string]string{"amd64": "x64", "386": "x86", "arm64": "arm64", "arm": "arm"}[goarch]
	if arch == "" {
		return ""
	}
	return "goterm-" + strings.TrimPrefix(tag, "v") + "-" + goos + "-" + arch + ".zip"
}

// updBinaryName is the program inside that zip which replaces the running one.
func updBinaryName(goos string) string {
	switch {
	case goos == "windows":
		return "goterm.exe"
	case updMode == "cli":
		return "goterm-cli"
	}
	return "goterm"
}

// notesSummary keeps the first few lines of the release notes.
func notesSummary(body string) string {
	var out []string
	for _, l := range strings.Split(strings.ReplaceAll(body, "\r", ""), "\n") {
		l = strings.TrimSpace(strings.TrimLeft(l, "#*- "))
		l = strings.ReplaceAll(l, "**", "")
		if l == "" {
			continue
		}
		out = append(out, l)
		if len(out) == 3 {
			break
		}
	}
	s := strings.Join(out, " ")
	if r := []rune(s); len(r) > 240 {
		s = string(r[:240]) + "..."
	}
	return s
}

// extractBinary pulls the named program out of a release zip and checks it
// looks like an executable for this system.
func extractBinary(zipData []byte, name, goos string) ([]byte, error) {
	zr, err := zip.NewReader(bytes.NewReader(zipData), int64(len(zipData)))
	if err != nil {
		return nil, errors.New("The download is not a valid zip file.")
	}
	for _, f := range zr.File {
		if f.Name != name {
			continue
		}
		if f.UncompressedSize64 > 128<<20 {
			return nil, errors.New("The program in the download is too large.")
		}
		rc, err := f.Open()
		if err != nil {
			return nil, err
		}
		defer rc.Close()
		b, err := io.ReadAll(io.LimitReader(rc, 129<<20))
		if err != nil {
			return nil, err
		}
		magic := "\x7fELF"
		if goos == "windows" {
			magic = "MZ"
		}
		if len(b) < 1<<20 || !bytes.HasPrefix(b, []byte(magic)) {
			return nil, errors.New("The program in the download looks damaged.")
		}
		return b, nil
	}
	return nil, errors.New(name + " is not in the download.")
}

// replaceExe swaps the program file at exe for the new bytes. A running
// program cannot be overwritten on Windows but it can be renamed, so the old
// copy is kept as exe.old and removed at the next start.
func replaceExe(exe string, data []byte) error {
	nw := exe + ".new"
	if err := os.WriteFile(nw, data, 0o755); err != nil {
		if runtime.GOOS == "windows" && os.IsPermission(err) {
			tmp := filepath.Join(os.TempDir(), fmt.Sprintf("goterm-update-%d.exe", os.Getpid()))
			if werr := os.WriteFile(tmp, data, 0o755); werr != nil {
				return werr
			}
			return elevatedReplace(exe, tmp)
		}
		return fmt.Errorf("Cannot write next to the program (%v). Is the folder write-protected?", err)
	}
	old := exe + ".old"
	os.Remove(old)
	if runtime.GOOS == "windows" {
		if err := os.Rename(exe, old); err != nil {
			os.Remove(nw)
			return err
		}
		if err := os.Rename(nw, exe); err != nil {
			os.Rename(old, exe) // put the old one back
			return err
		}
		return nil
	}
	if err := os.Rename(nw, exe); err != nil {
		os.Remove(nw)
		return err
	}
	return nil
}

// cleanOldExe removes the copy a previous update left behind.
func cleanOldExe() {
	if exe, err := os.Executable(); err == nil {
		os.Remove(exe + ".old")
	}
}

// downloadAsset fetches a file over verified HTTPS only.
func downloadAsset(url string) ([]byte, error) {
	cl := webClient(false)
	cl.Timeout = 5 * time.Minute
	resp, err := cl.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("The server answered: %s", resp.Status)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 64<<20))
}

// installUpdate downloads and installs release r over the running program.
func installUpdate(r *relInfo) error {
	if updMode == "engine" {
		return errors.New("Install the new APK from the release page.")
	}
	name := updAssetName(r.Tag, runtime.GOOS, runtime.GOARCH)
	url := r.Assets[name]
	if name == "" || url == "" {
		return fmt.Errorf("The release has no download for this system (%s/%s).", runtime.GOOS, runtime.GOARCH)
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if p, err := filepath.EvalSymlinks(exe); err == nil {
		exe = p
	}
	zipData, err := downloadAsset(url)
	if err != nil {
		return err
	}
	bin, err := extractBinary(zipData, updBinaryName(runtime.GOOS), runtime.GOOS)
	if err != nil {
		return err
	}
	return replaceExe(exe, bin)
}

// restartSelf starts the (new) program with the same arguments.
func restartSelf() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.Command(exe, os.Args[1:]...)
	return cmd.Start()
}

// checkUpdate looks for a newer release. manual = the user asked for it, so
// every outcome is reported; otherwise only a new version is.
func (a *App) checkUpdate(manual bool) {
	if manual {
		a.message("Updates", "Checking GitHub ...")
	}
	go func() {
		r, err := fetchLatest(updRepo())
		a.mu.Lock()
		defer a.mu.Unlock()
		if manual && len(a.modals) > 0 {
			if mm, ok := a.modals[len(a.modals)-1].(*MsgModal); ok && mm.Title == "Updates" {
				a.pop()
			}
		}
		a.dirty = true
		switch {
		case err != nil:
			if manual {
				a.errorBox("Could not check for updates: " + err.Error())
			}
		case !newerVersion(r.Tag, Version):
			if manual {
				a.message("Updates", "GoTerm "+Version+" is the newest version.")
			}
		case !manual && a.cfg.SkipVer == r.Tag:
		default:
			a.offerUpdate(r)
		}
	}()
}

// offerUpdate asks whether to install release r (caller holds a.mu).
func (a *App) offerUpdate(r *relInfo) {
	notes := notesSummary(r.Body)
	if notes != "" {
		notes = "\n\n" + notes
	}
	head := fmt.Sprintf("GoTerm %s is available (you have %s).%s", strings.TrimPrefix(r.Tag, "v"), Version, notes)
	if updMode == "engine" {
		a.message("Update available", head+"\n\nGet the new APK from "+r.Page)
		return
	}
	a.push(&MsgModal{Title: "Update available", Lines: wrapLines(head+"\n\nDownload and install it now?", 44), Role: rFrame,
		Buttons: []string{"Update", "Later", "Skip"}, OnPick: func(a *App, i int) {
			switch i {
			case 0:
				a.runUpdate(r)
			case 2:
				a.cfg.SkipVer = r.Tag
				a.cfg.Save()
			}
		}})
}

func (a *App) runUpdate(r *relInfo) {
	a.message("Updating", "Downloading GoTerm "+strings.TrimPrefix(r.Tag, "v")+" ...")
	go func() {
		err := installUpdate(r)
		a.mu.Lock()
		defer a.mu.Unlock()
		if len(a.modals) > 0 {
			if mm, ok := a.modals[len(a.modals)-1].(*MsgModal); ok && mm.Title == "Updating" {
				a.pop()
			}
		}
		a.dirty = true
		if err != nil {
			a.errorBox("The update failed: " + err.Error())
			return
		}
		if updMode == "cli" {
			a.message("Updated", "GoTerm "+strings.TrimPrefix(r.Tag, "v")+" is installed. Quit and start GoTerm again to use it.")
			return
		}
		a.confirm("Updated", "GoTerm "+strings.TrimPrefix(r.Tag, "v")+" is installed. Restart GoTerm now?", func(a *App) {
			if err := restartSelf(); err != nil {
				a.errorBox("Could not restart: " + err.Error() + " Start GoTerm again by hand.")
				return
			}
			a.quit()
		})
	}()
}

// autoCheckUpdate is the quiet check a few seconds after start-up.
func (a *App) autoCheckUpdate() {
	if a.cfg.NoUpdateCheck {
		return
	}
	go func() {
		time.Sleep(4 * time.Second)
		a.checkUpdate(false)
	}()
}

var _ = strconv.Itoa
