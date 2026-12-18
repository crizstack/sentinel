package main

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestIncident(t *testing.T) {
	var code atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(int(code.Load())) }))
	defer server.Close()
	var m Monitor
	for i, c := range []int32{200, 503, 503, 204, 200} {
		code.Store(c)
		s := m.check(server.URL)
		if s.Event != []string{"", "incident", "", "recovered", ""}[i] || s.Status != int(c) {
			t.Fatal(s)
		}
	}
}
