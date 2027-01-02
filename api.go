package main

import (
	"encoding/json"
	"fmt"
	"github.com/lib/pq"
	"io"
	"net/http"
	"strconv"
	"strings"

	"time"
)

type M = map[string]any
type Event struct {
	team, parent string
	Category     string
	Group        string `json:"group_key"`
	Action       string
	Device       string `json:"device_id"`
	ID           string `json:"event_id"`
	Type         string
	Recipient    struct {
		User string `json:"user_id"`
	}
	Resource                   string `json:"resource_id"`
	Priority, Locale, Template string
	TTL                        int `json:"ttl_seconds"`
	Delay                      int `json:"delay_seconds"`
}

var priorities = map[string]int{"": 3, "LOW": 1, "NORMAL": 2, "HIGH": 3, "URGENT": 4, "CRITICAL": 5}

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
	var exceeded bool
	if err := db.QueryRowContext(r.Context(), `with scopes as (
 select unnest(array['org:'||org,'app:'||id,'credential:'||$2,'endpoint:'||id||':'||$3,'member:'||id||':'||$4]) scope,
 unnest(array[30000,6000,600,4000,1800]) ceiling from apps where id=$1
 ), counts as (insert into api_usage select date_trunc('minute',statement_timestamp()),scope,1 from scopes order by scope
 on conflict(bucket,scope) do update set hits=api_usage.hits+1 returning scope,hits)
 select bool_or(hits>ceiling) from counts join scopes using(scope)`, app, device, r.Method+" "+strings.SplitN(p, "/", 2)[0], role+":"+user).Scan(&exceeded); err != nil {
		fail(503)
		return
	}
	if exceeded {
		h.Set("Retry-After", strconv.Itoa(60-time.Now().Second()))
		fail(429)
		return
	}
	if r.ContentLength > 65536 {
		fail(413)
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
	if role == "admin" && route == "POST devices" {
		var v struct {
			User string `json:"user_id"`
		}
		if !read(&v) || !valid.MatchString(v.User) {
			fail(400)
			return
		}
		raw := secret()
		var id string
		e := db.QueryRow(`with c as(insert into credentials(app,uid,digest,role,expires) select app,uid,$3,'device',now()+interval '30 days' from members where app=$1 and uid=$2 and active returning device,app)
 insert into audit(app,action,entity,actor) select app,'enroll',device,$4 from c returning entity`, app, v.User, hash(raw), device).Scan(&id)
		if e != nil {
			fail(403)
			return
		}
		out(M{"id": id, "token": raw})
		return
	}
	if role == "admin" && len(parts) == 2 && parts[0] == "devices" && r.Method == "DELETE" {
		r, e := db.Exec(`with gone as(update credentials set revoked=true where app=$1 and device=$2 and role='device' and not revoked returning app,device)
 insert into audit(app,entity,actor,action) select app,device,$3,'admin_revoke' from gone`, app, parts[1], device)
		if e != nil {
			fail(400)
			return
		}
		n, _ := r.RowsAffected()
		if n != 1 {
			fail(404)
			return
		}
		out(M{"revoked": true})
		return
	}
	if role == "admin" && route == "POST reconciliation" {
		var v struct {
			Attempt  string `json:"attempt_id"`
			Decision string `json:"decision"`
		}
		if !read(&v) || !valid.MatchString(v.Attempt) {
			fail(400)
			return
		}
		if !reviewAttempt(app, device, v.Attempt, v.Decision) {
			fail(409)
			return
		}
		out(M{"reviewed": true})
		return
	}
	if role == "admin" && route == "GET inventory" {
		b, _ := json.Marshal(catalog)
		query(inventory, app, string(b))
		return
	}
	if role == "sender" && len(parts) == 3 && parts[0] == "events" && parts[2] == "history" && r.Method == "GET" {
		query("select json_agg(json_build_object('state',state,'channel',channel,'at',at) order by seq) from history join events on event=id where app=$1 and id=$2 group by id", app, parts[1])
		return
	}
	if role == "admin" && route == "GET overview" {
		query(`select json_build_object('product',product,'org',org,'environment',env,'types',allowed,'devices',(select count(*) from credentials where app=$1 and role='device' and not revoked and expires>now()),'metrics',(select json_build_object('total',count(*),'accepted',count(accepted),'acknowledged',count(ack),'read',count(seen),'p50_ms',percentile_cont(.5) within group(order by extract(epoch from accepted-created)*1000),'mean_ms',avg(extract(epoch from accepted-created)*1000),'p95_ms',percentile_cont(.95) within group(order by extract(epoch from accepted-created)*1000),'p99_ms',percentile_cont(.99) within group(order by extract(epoch from accepted-created)*1000)) from events where app=$1),'queue',(select json_agg(t) from (select channel,state,count(*) from jobs join events on id=event where app=$1 group by channel,state)t),'audit',(select json_agg(t) from (select action,actor,db_actor,at from audit where app=$1 order by at desc limit 30)t)) from apps where id=$1`, app)
		return
	}
	if role == "sender" && r.Method == "GET" && len(parts) == 2 && parts[0] == "events" {
		query("select json_agg(j) from jobs j join events e on e.id=j.event where e.app=$1 and e.id=$2 group by e.id", app, parts[1])
		return
	}
	if role == "sender" && r.Method == "POST" && len(parts) == 3 && (parts[0] == "teams" && parts[2] == "events" || parts[0] == "events" && parts[2] == "escalate") {
		var ids []string
		var code int
		if parts[0] == "teams" {
			var v Event
			if !read(&v) {
				fail(400)
				return
			}
			ids, code = teamSend(r.Context(), app, parts[1], v)
		} else {
			ids, code = escalate(r.Context(), app, parts[1])
		}
		if code != 0 {
			fail(code)
			return
		}
		w.WriteHeader(202)
		out(M{"ids": ids})
		return
	}
	if role == "sender" && route == "POST schedules" {
		var v struct {
			Event Event
			Count int
			Every int `json:"every_seconds"`
		}
		if !read(&v) {
			fail(400)
			return
		}
		items := series(v.Event, v.Count, v.Every)
		if len(items) == 0 {
			fail(400)
			return
		}
		ids, code := admit(r.Context(), app, items)
		if code != 0 {
			fail(code)
			return
		}
		w.WriteHeader(202)
		out(M{"ids": ids})
		return
	}
	if role == "sender" && r.Method == "PATCH" && len(parts) == 2 && parts[0] == "events" {
		var v struct {
			Delay *int `json:"delay_seconds"`
		}
		if !read(&v) || v.Delay == nil {
			fail(400)
			return
		}
		if !reschedule(app, parts[1], *v.Delay, device) {
			fail(409)
			return
		}
		out(M{"changed": 1})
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
		duplicate := true
		ids, code := admitResult(r.Context(), app, es, &duplicate)
		if code != 0 {
			fail(code)
			return
		}
		w.WriteHeader(202)
		out(M{"ids": ids, "duplicate": duplicate})
		return
	}
	if role == "sender" && len(parts) == 3 && parts[0] == "events" && parts[2] == "cancel" && r.Method == "POST" {
		res, e := db.Exec("with cancelled as(update jobs set state='CANCELLED' from events where event=id and app=$1 and id=$2 and state in ('QUEUED','RETRYING') returning app,event) insert into audit(app,entity,action,actor) select app,event,'cancel',$3 from cancelled", app, parts[1], device)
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
	const inbox = " from events where app=$1 and uid=$2 and accepted is not null and expires>now() and (target is null or target=$3)"
	var q string
	args := []any{app, user}
	switch route {
	case "GET notifications":
		offset := 0
		if raw := r.URL.Query().Get("offset"); raw != "" {
			n, e := strconv.Atoi(raw)
			if e != nil || n < 0 || n > 100000 {
				fail(400)
				return
			}
			offset = n
		}
		templates, _ := json.Marshal(catalog)
		query(`select coalesce(json_agg(t),'[]') from (select id,kind,resource,created,seen,ack,priority,category,group_key,action,
 $5::jsonb->coalesce(nullif(template,''),'notice')->>coalesce(nullif(locale,''),(select locale from members where app=$1 and uid=$2)) as title`+inbox+" order by created desc,id limit 50 offset $4)t", app, user, device, offset, string(templates))
		return
	case "GET notifications/unread-count":
		query("select json_build_object('count',count(*))"+inbox+" and seen is null", app, user, device)
		return
	case "GET stream":
		h.Set("Content-Type", "text/event-stream")
		for i := 0; i < 15; i++ {
			if auth() != nil {
				return
			}
			var n int
			if db.QueryRow("select count(*)"+inbox+" and seen is null", app, user, device).Scan(&n) != nil {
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
		query("select json_build_object('locale',locale,'muted_until',muted_until,'zone',zone,'start',quiet_start,'end',quiet_end,'filtered',filtered) from members where app=$1 and uid=$2", app, user)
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
	case "PUT quiet-hours":
		var v struct {
			Zone       string
			Start, End *int
		}
		if !read(&v) || v.Start == nil || v.End == nil || *v.Start < 0 || *v.Start > 23 || *v.End < 0 || *v.End > 23 || len(v.Zone) > 64 {
			fail(400)
			return
		}
		q = "update members set zone=$3,quiet_start=$4,quiet_end=$5 where app=$1 and uid=$2 and exists(select from pg_timezone_names where name=$3)"
		args = append(args, v.Zone, *v.Start, *v.End)
	case "GET subscriptions":
		query("select coalesce(json_agg(kind),'[]') from subscriptions where app=$1 and uid=$2", app, user)
		return
	case "POST subscriptions":
		var v struct{ Type string }
		if !read(&v) || !valid.MatchString(v.Type) {
			fail(400)
			return
		}
		ok := false
		for _, kind := range allowed {
			if kind == v.Type {
				ok = true
			}
		}
		if !ok {
			fail(403)
			return
		}
		q = "with m as (update members set filtered=true where app=$1 and uid=$2) insert into subscriptions values($1,$2,$3) on conflict do nothing"
		args = append(args, v.Type)
	case "DELETE devices/all":
		q = "with c as(update credentials set revoked=true where app=$1 and uid=$2 and not revoked returning app,device) insert into audit(app,action,entity,actor) select app,'logout_all',device,$3 from c"
		args = append(args, device)
	case "GET devices":
		out(M{"id": device})
		return
	case "POST notifications/read-all":
		q = "update events set seen=now() where app=$1 and uid=$2 and accepted is not null and seen is null and (target is null or target=$3)"
		args = append(args, device)
	default:
		if route == "DELETE devices/"+device {
			q = "with c as(update credentials set revoked=true where app=$1 and uid=$2 and digest=$3 returning app,device) insert into audit(app,action,entity,actor) select app,'logout',device,device from c"
			args = append(args, k)
		} else if len(parts) == 2 && parts[0] == "subscriptions" && r.Method == "DELETE" {
			q = "delete from subscriptions where app=$1 and uid=$2 and kind=$3"
			args = append(args, parts[1])
		} else if len(parts) == 3 && parts[0] == "notifications" && r.Method == "POST" && (parts[2] == "read" || parts[2] == "ack") {
			col := "seen"
			if parts[2] == "ack" {
				col = "ack"
			}
			q = "update events set " + col + "=coalesce(" + col + ",now()) where app=$1 and uid=$2 and id=$3 and accepted is not null and expires>now() and (target is null or target=$4)"
			args = append(args, parts[1], device)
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
