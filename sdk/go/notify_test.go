package notify

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSend(t *testing.T) {
	n := 0
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n++
		var x map[string]any
		if json.NewDecoder(r.Body).Decode(&x) != nil || x["event_id"] != "stable" || r.Header.Get("Authorization") != "Bearer synthetic" {
			t.Error("invalid request")
		}
		if n == 1 {
			w.WriteHeader(503)
		} else {
			w.WriteHeader(202)
		}
	}))
	defer s.Close()
	t.Setenv("NEXVARY_NOTIFY_URL", s.URL)
	t.Setenv("NEXVARY_NOTIFY_TOKEN", "synthetic")
	t.Setenv("NEXVARY_NOTIFY_ENABLED", "true")
	if !Send("mail.received", "alice", "r", "stable") || n != 2 {
		t.Fatal(n)
	}
}
