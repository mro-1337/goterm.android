package main

import (
	"archive/zip"
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNewerVersion(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{{"v1.18.2", "1.18.1", true}, {"1.19.0", "1.18.9", true}, {"v2.0", "1.99.9", true}, {"1.18.1", "1.18.1", false},
		{"1.18.0", "1.18.1", false}, {"1.18.1.1", "1.18.1", true}, {"v1.9.0", "1.10.0", false}} {
		if got := newerVersion(c.a, c.b); got != c.want {
			t.Errorf("newerVersion(%q,%q)=%v", c.a, c.b, got)
		}
	}
}

func TestUpdAssetName(t *testing.T) {
	if g := updAssetName("v1.19.0", "windows", "amd64"); g != "goterm-1.19.0-windows-x64.zip" {
		t.Fatal(g)
	}
	if g := updAssetName("1.19.0", "linux", "arm"); g != "goterm-1.19.0-linux-arm.zip" {
		t.Fatal(g)
	}
	if updAssetName("1.0", "linux", "riscv64") != "" {
		t.Fatal("unknown arch")
	}
}

func fakeZip(t *testing.T, name string, body []byte) []byte {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, _ := zw.Create(name)
	w.Write(body)
	zw.Close()
	return buf.Bytes()
}

func TestExtractAndReplace(t *testing.T) {
	elf := append([]byte("\x7fELF"), bytes.Repeat([]byte{1}, 2<<20)...)
	b, err := extractBinary(fakeZip(t, "goterm", elf), "goterm", "linux")
	if err != nil || !bytes.Equal(b, elf) {
		t.Fatal(err)
	}
	if _, err := extractBinary(fakeZip(t, "goterm", []byte("not a program")), "goterm", "linux"); err == nil {
		t.Fatal("accepted junk")
	}
	if _, err := extractBinary(fakeZip(t, "other", elf), "goterm", "linux"); err == nil {
		t.Fatal("accepted wrong file")
	}
	if _, err := extractBinary([]byte("PK nope"), "goterm", "linux"); err == nil {
		t.Fatal("accepted bad zip")
	}
	exe := filepath.Join(t.TempDir(), "goterm")
	os.WriteFile(exe, []byte("old"), 0o755)
	if err := replaceExe(exe, elf); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(exe)
	if !bytes.Equal(got, elf) {
		t.Fatal("not replaced")
	}
	if _, err := os.Stat(exe + ".new"); err == nil {
		t.Fatal(".new left behind")
	}
}

func TestFetchLatest(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/releases/latest") {
			w.WriteHeader(404)
			return
		}
		w.Write([]byte(`{"tag_name":"v9.0.0","body":"## New\n* **Big** thing","html_url":"http://x/r","assets":[{"name":"goterm-9.0.0-linux-x64.zip","browser_download_url":"http://x/a.zip"}]}`))
	}))
	defer srv.Close()
	old := updAPI
	updAPI = srv.URL + "/repos/"
	defer func() { updAPI = old }()
	r, err := fetchLatest("o/r")
	if err != nil || r.Tag != "v9.0.0" || r.Assets["goterm-9.0.0-linux-x64.zip"] != "http://x/a.zip" {
		t.Fatalf("%v %+v", err, r)
	}
	if !newerVersion(r.Tag, Version) {
		t.Fatal("9.0.0 should be newer")
	}
	if s := notesSummary(r.Body); s != "New Big thing" {
		t.Fatalf("%q", s)
	}
}
