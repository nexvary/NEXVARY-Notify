package main

import (
	"encoding/json"
	push "github.com/SherClockHolmes/webpush-go"
	"net/http"
	"os"
)

// A device may only use the operator's loopback lab relay.
// Never accept a browser-supplied URL as a server-side destination.
type PushLab struct {
	App                           int
	User, Device, Public, Private string
	Keys                          push.Keys
}

func webNotice(lab PushLab, c *http.Client) bool {
	sub := push.Subscription{Endpoint: "http://127.0.0.1:8094/push", Keys: lab.Keys}
	res, e := push.SendNotification([]byte("New notification"), &sub, &push.Options{HTTPClient: c, VAPIDPublicKey: lab.Public, VAPIDPrivateKey: lab.Private, Subscriber: "notify@example.invalid", TTL: 0})
	if e != nil {
		return false
	}
	defer res.Body.Close()
	return res.StatusCode/100 == 2
}
func pushConfig() (PushLab, bool) {
	var lab PushLab
	b, e := os.ReadFile(os.Getenv("LAB_WEBPUSH_FILE"))
	if e != nil || json.Unmarshal(b, &lab) != nil || lab.Device == "" {
		return lab, false
	}
	return lab, true
}
func init() {
	providers["webpush"] = func(app int, user string, _ int) bool {
		lab, ok := pushConfig()
		if !ok || lab.App != app || lab.User != user {
			return false
		}
		var enabled bool
		if db.QueryRow("select not revoked and expires>now() from credentials where app=$1 and uid=$2 and device=$3", app, user, lab.Device).Scan(&enabled) != nil || !enabled {
			return false
		}
		return webNotice(lab, client)
	}
}
