package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// A web list served with a certificate nobody trusts must still download.
func TestFetchLstUntrustedCertificate(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("[Test BBS]\n\tConnectionType=Telnet\n\tAddress=bbs.example.com\n\tPort=23\n"))
	}))
	defer srv.Close()
	ents, err := FetchLst(srv.URL)
	if err != nil || len(ents) != 1 || ents[0].Host != "bbs.example.com" {
		t.Fatalf("%v %v", ents, err)
	}
}
