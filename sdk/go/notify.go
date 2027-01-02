package notify

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"time"
)

func Send(kind, user, resource, key string) bool {
	if os.Getenv("NEXVARY_NOTIFY_ENABLED") != "true" {
		return false
	}
	data, _ := json.Marshal(map[string]any{"event_id": key, "type": kind, "resource_id": resource, "recipient": map[string]string{"user_id": user}})
	c := http.Client{Timeout: 2 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	for i := 0; i < 2; i++ {
		req, e := http.NewRequest("POST", os.Getenv("NEXVARY_NOTIFY_URL")+"/api/v1/events", bytes.NewReader(data))
		if e != nil || req.URL.Scheme != "https" && req.URL.Hostname() != "127.0.0.1" {
			return false
		}
		req.Header.Set("Authorization", "Bearer "+os.Getenv("NEXVARY_NOTIFY_TOKEN"))
		r, e := c.Do(req)
		if e == nil {
			r.Body.Close()
			if r.StatusCode < 500 {
				return r.StatusCode == 202
			}
		}
	}
	return false
}
