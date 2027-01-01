package main

import (
	"net"
	"net/http"
	"net/smtp"
	"os"
	"strings"
	"sync"
	"time"
)

type circuit struct {
	sync.Mutex
	until    time.Time
	failures int
}

func (p Provider) guarded() Provider {
	var c circuit
	return func(a int, u string, n int) bool {
		c.Lock()
		skip := time.Now().Before(c.until)
		c.Unlock()
		if skip {
			return false
		}
		ok := p(a, u, n)
		c.Lock()
		defer c.Unlock()
		if ok {
			c.failures = 0
		} else {
			c.failures++
			if c.failures >= 4 {
				c.until = time.Now().Add(15 * time.Second)
			}
		}
		return ok
	}
}
func init() {
	providers["webhook"] = func(_ int, delivery string, _ int) bool {
		key := os.Getenv("LAB_HOOK_TOKEN")
		if key == "" {
			return false
		}
		r, _ := http.NewRequest("POST", "http://127.0.0.1:8093/notify", strings.NewReader(`{"message":"New notification"}`))
		r.Header.Set("Idempotency-Key", delivery)
		r.Header.Set("Authorization", "Bearer "+key)
		r.Header.Set("Content-Type", "application/json")
		res, e := client.Do(r)
		if e != nil {
			return false
		}
		defer res.Body.Close()
		return res.StatusCode/100 == 2
	}
	providers["smtp"] = func(_ int, _ string, _ int) bool {
		if os.Getenv("LAB_SMTP") != "1" {
			return false
		}
		conn, e := net.DialTimeout("tcp", "127.0.0.1:1025", time.Second)
		if e != nil {
			return false
		}
		defer conn.Close()
		conn.SetDeadline(time.Now().Add(2 * time.Second))
		c, e := smtp.NewClient(conn, "localhost")
		if e != nil {
			return false
		}
		defer c.Close()
		if c.Mail("notify@example.invalid") != nil || c.Rcpt("sink@example.invalid") != nil {
			return false
		}
		w, e := c.Data()
		if e != nil {
			return false
		}
		_, e = w.Write([]byte("Subject: New notification\r\n\r\nOpen your inbox.\r\n"))
		return e == nil && w.Close() == nil
	}
}

func retrySafeHook() bool {
	return os.Getenv("LAB_HOOK_IDEMPOTENT") == "1" || os.Getenv("LAB_HOOK_TOKEN") == ""
}
