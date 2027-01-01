package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"github.com/lib/pq"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

type M = map[string]any
type Event struct {
	ID        string `json:"event_id"`
	Type      string
	Recipient struct {
		User string `json:"user_id"`
	}
	Resource                   string `json:"resource_id"`
	Priority, Locale, Template string
	TTL                        int `json:"ttl_seconds"`
	Delay                      int `json:"delay_seconds"`
}

var priorities = map[string]int{"": 3, "LOW": 1, "NORMAL": 2, "HIGH": 3, "URGENT": 4, "CRITICAL": 5}
var mu sync.Mutex
var counters = map[string]int{}
var minute int64

func limit(k string) bool {
	mu.Lock()
	defer mu.Unlock()
	if t := time.Now().Unix() / 60; t != minute {
		minute = t
		counters = map[string]int{}
	}
	counters[k]++
	return counters[k] > 600
}
func api(w http.ResponseWriter, r *http.Request) {
	rid := secret()[:20]
	h := w.Header()
	h.Set("Request-ID", rid)
	cid := r.Header.Get("Correlation-ID")
	if !valid.MatchString(cid) {
		cid = rid
	}
	h.Set("Correlation-ID", cid)
	h.Set("Cache-Control", "no-store")
	h.Set("Content-Type", "application/json")
	out := func(x any) { json.NewEncoder(w).Encode(x) }
	fail := func(n int) { w.WriteHeader(n); out(M{"error": http.StatusText(n), "request_id": rid}) }
	p := strings.TrimPrefix(r.URL.Path, "/api/v1/")
	route := r.Method + " " + p
	if route == "GET health" || route == "GET ready" {
		if p == "ready" && db.PingContext(r.Context()) != nil {
			fail(503)
			return
		}
		out(M{"ok": true})
		return
	}
	var app int
	var role, user, device string
	var allowed pq.StringArray
	token := r.Header.Get("Authorization")
	k := hash(strings.TrimPrefix(token, "Bearer "))
	auth := func() error {
		return db.QueryRow(`select app,role,coalesce(uid,''),device,allowed from credentials c join apps a on a.id=c.app where digest=$1 and not revoked and expires>now() and a.active and (uid is null or exists(select from members m where m.app=c.app and m.uid=c.uid and active))`, k).Scan(&app, &role, &user, &device, &allowed)
	}
	if !strings.HasPrefix(token, "Bearer ") || auth() != nil {
		fail(401)
		return
	}
	if limit(k) {
		fail(429)
		return
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 65536))
	dec.DisallowUnknownFields()
	read := func(v any) bool { return dec.Decode(v) == nil && dec.Decode(new(any)) == io.EOF }
	query := func(q string, args ...any) {
		var b []byte
		if db.QueryRow(q, args...).Scan(&b) != nil {
			fail(404)
			return
		}
		w.Write(b)
	}
	parts := strings.Split(p, "/")
	if role == "admin" && route == "GET overview" {
		query(`select json_build_object('product',product,'org',org,'environment',env,'types',allowed,'devices',(select count(*) from credentials where app=$1 and role='device' and not revoked and expires>now()),'metrics',(select json_build_object('total',count(*),'accepted',count(accepted),'acknowledged',count(ack),'read',count(seen),'mean_ms',avg(extract(epoch from accepted-created)*1000),'p95_ms',percentile_cont(.95) within group(order by extract(epoch from accepted-created)*1000),'p99_ms',percentile_cont(.99) within group(order by extract(epoch from accepted-created)*1000)) from events where app=$1),'queue',(select json_agg(t) from (select channel,state,count(*) from jobs join events on id=event where app=$1 group by channel,state)t),'audit',(select json_agg(t) from (select action,at from audit where app=$1 order by at desc limit 30)t)) from apps where id=$1`, app)
		return
	}
	if role == "sender" && r.Method == "GET" && len(parts) == 2 && parts[0] == "events" {
		query("select json_agg(j) from jobs j join events e on e.id=j.event where e.app=$1 and e.id=$2 group by e.id", app, parts[1])
		return
	}
	if role == "sender" && (route == "POST events" || route == "POST events/batch") {
		es := make([]Event, 1)
		var ok bool
		if p == "events" {
			ok = read(&es[0])
		} else {
			ok = read(&es)
		}
		if !ok || len(es) < 1 || len(es) > 100 {
			fail(400)
			return
		}
		tx, e := db.BeginTx(r.Context(), nil)
		if e != nil {
			fail(503)
			return
		}
		defer tx.Rollback()
		ids := []string{}
		for _, v := range es {
			if v.TTL == 0 {
				v.TTL = 3600
			}
			pr := priorities[v.Priority]
			uid := v.Recipient.User
			if !valid.MatchString(v.ID) || !valid.MatchString(uid) || !valid.MatchString(v.Resource) || pr == 0 || v.TTL < 1 || v.TTL > 604800 || v.Delay < 0 || v.Delay >= v.TTL || v.Locale != "" && v.Locale != "ar" && v.Locale != "en" || v.Template != "" && !valid.MatchString(v.Template) {
				fail(400)
				return
			}
			var id string
			var fresh bool
			e = tx.QueryRow(`insert into events(app,uid,external_id,kind,resource,priority,expires)
 select $1,$2,$3,$4,$5,$6,now()+$7*interval '1 second' from members m join apps a on a.id=m.app where m.app=$1 and m.uid=$2 and m.active and a.active and $4=any(a.allowed)
 on conflict(app,external_id) do update set external_id=excluded.external_id where events.uid=excluded.uid and events.kind=excluded.kind and events.resource=excluded.resource and events.priority=excluded.priority returning id,xmax=0`, app, uid, v.ID, v.Type, v.Resource, pr, v.TTL).Scan(&id, &fresh)
			if e == sql.ErrNoRows {
				fail(403)
				return
			}
			if e != nil {
				fail(503)
				return
			}
			if fresh {
				channels := []string{"inapp"}
				if os.Getenv("LAB_HOOK_TOKEN") != "" {
					channels = append(channels, "webhook")
				}
				if os.Getenv("LAB_SMTP") == "1" {
					channels = append(channels, "smtp")
				}
				if os.Getenv("NTFY_PASSWORD") != "" {
					channels = append(channels, "ntfy")
				}
				_, e = tx.Exec("insert into jobs(event,channel,due) select $1,c,now()+$2*interval '1 second' from unnest($3::text[]) c", id, v.Delay, pq.Array(channels))
				if e != nil {
					fail(503)
					return
				}
			}
			ids = append(ids, id)
		}
		if tx.Commit() != nil {
			fail(503)
			return
		}
		w.WriteHeader(202)
		out(M{"ids": ids})
		return
	}
	if role == "sender" && len(parts) == 3 && parts[0] == "events" && parts[2] == "cancel" && r.Method == "POST" {
		res, e := db.Exec("update jobs set state='CANCELLED' from events where event=id and app=$1 and id=$2 and state in ('QUEUED','RETRYING')", app, parts[1])
		if e != nil {
			fail(400)
			return
		}
		n, _ := res.RowsAffected()
		out(M{"cancelled": n})
		return
	}
	if role != "device" {
		fail(403)
		return
	}
	const inbox = " from events where app=$1 and uid=$2 and accepted is not null and expires>now()"
	var q string
	args := []any{app, user}
	switch route {
	case "GET notifications":
		offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
		query("select coalesce(json_agg(t),'[]') from (select id,kind,resource,created,seen,ack"+inbox+" order by created desc,id limit 50 offset $3)t", app, user, max(0, offset))
		return
	case "GET notifications/unread-count":
		query("select json_build_object('count',count(*))"+inbox+" and seen is null", app, user)
		return
	case "GET stream":
		h.Set("Content-Type", "text/event-stream")
		for i := 0; i < 15; i++ {
			if auth() != nil {
				return
			}
			var n int
			if db.QueryRow("select count(*)"+inbox+" and seen is null", app, user).Scan(&n) != nil {
				return
			}
			fmt.Fprintf(w, "data: %d\n\n", n)
			w.(http.Flusher).Flush()
			select {
			case <-r.Context().Done():
				return
			case <-time.After(2 * time.Second):
			}
		}
		return
	case "GET preferences":
		query("select json_build_object('locale',locale,'muted_until',muted_until) from members where app=$1 and uid=$2", app, user)
		return
	case "PUT preferences":
		var v struct {
			Locale  string
			Seconds int
		}
		if !read(&v) || v.Locale != "ar" && v.Locale != "en" || v.Seconds < 0 || v.Seconds > 2592000 {
			fail(400)
			return
		}
		q = "update members set locale=$3,muted_until=now()+$4*interval '1 second' where app=$1 and uid=$2"
		args = append(args, v.Locale, v.Seconds)
	case "POST subscriptions":
		var v struct{ Type string }
		if !read(&v) || !valid.MatchString(v.Type) {
			fail(400)
			return
		}
		q = "insert into subscriptions values($1,$2,$3) on conflict do nothing"
		args = append(args, v.Type)
	case "GET devices":
		out(M{"id": device})
		return
	case "POST notifications/read-all":
		q = "update events set seen=now() where app=$1 and uid=$2 and accepted is not null and seen is null"
	default:
		if route == "DELETE devices/"+device {
			q = "update credentials set revoked=true where app=$1 and uid=$2 and digest=$3"
			args = append(args, k)
		} else if len(parts) == 2 && parts[0] == "subscriptions" && r.Method == "DELETE" {
			q = "delete from subscriptions where app=$1 and uid=$2 and kind=$3"
			args = append(args, parts[1])
		} else if len(parts) == 3 && parts[0] == "notifications" && r.Method == "POST" && (parts[2] == "read" || parts[2] == "ack") {
			col := "seen"
			if parts[2] == "ack" {
				col = "ack"
			}
			q = "update events set " + col + "=coalesce(" + col + ",now()) where app=$1 and uid=$2 and id=$3 and accepted is not null and expires>now()"
			args = append(args, parts[1])
		} else {
			fail(404)
			return
		}
	}
	res, e := db.Exec(q, args...)
	if e != nil {
		fail(400)
		return
	}
	n, _ := res.RowsAffected()
	out(M{"changed": n})
}
