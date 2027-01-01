package main

import (
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

var client = &http.Client{Timeout: 3 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func init() {
	providers["ntfy"] = func(app int, user string, priority int) bool {
		password := os.Getenv("NTFY_PASSWORD")
		if password == "" {
			return false
		}
		topic := "nx-" + hash(fmt.Sprintf("%d:%s", app, user))[:40]
		req, _ := http.NewRequest("POST", "http://127.0.0.1:8091/"+topic, strings.NewReader("New notification"))
		req.SetBasicAuth("notify", password)
		req.Header.Set("Priority", strconv.Itoa(priority))
		req.Header.Set("X-Firebase", "no")
		req.Header.Set("X-Cache", "no")
		r, e := client.Do(req)
		if e != nil {
			return false
		}
		defer r.Body.Close()
		return r.StatusCode == 200
	}
}
