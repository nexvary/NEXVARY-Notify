package main

import (
	"math/rand/v2"
	"strings"
	"time"
)

type Provider func(int, string, int) bool

var providers = map[string]Provider{"inapp": func(int, string, int) bool { return true }}

func work() {
	for {
		if !step() {
			time.Sleep(150 * time.Millisecond)
		}
	}
}
func step() bool {
	var id, ch, lease string
	var attempt int
	e := db.QueryRow(`with next as (select event,channel from jobs where not dispatching and channel<>'inapp' and state in ('QUEUED','PROCESSING','RETRYING') and due<=now() order by due limit 1 for update skip locked)
 update jobs j set state='PROCESSING',attempt=attempt+1,due=now()+interval '20 seconds',lease=gen_random_uuid() from next n where j.event=n.event and j.channel=n.channel returning j.event,j.channel,j.lease,j.failures+1`).Scan(&id, &ch, &lease, &attempt)
	if e != nil {
		return false
	}
	name, destination, _ := strings.Cut(ch, ":")
	tx, e := db.Begin()
	if e != nil {
		return false
	}
	defer tx.Rollback()
	var app, priority int
	var uid string
	var expired, enabled, muted bool
	e = tx.QueryRow(`select app,uid,priority,expires<=clock_timestamp(),enabled and ($3<>'ntfy' or exists(select from credentials c where c.device=nullif($4,'')::uuid and c.app=p.app and c.uid=p.uid and not c.revoked and c.expires>clock_timestamp())),muted from route_policy p join jobs j on event=id where id=$1 and lease=$2 and j.due>clock_timestamp() for update of j`, id, lease, name, destination).Scan(&app, &uid, &priority, &expired, &enabled, &muted)
	if e != nil {
		return false
	}
	state, reason, delay := "PROVIDER_ACCEPTED", "", 0
	switch {
	case expired:
		state = "EXPIRED"
	case !enabled:
		state = "CANCELLED"
		reason = "policy"
	case muted:
		state = "QUEUED"
		delay = 30
	default:
		if _, e = tx.Exec(`with sent as (update jobs set dispatching=true where event=$1 and lease=$2 returning lease,event,channel,partition_id)
        insert into delivery_attempts(attempt_id,event,channel,app) select lease,event,channel,partition_id from sent`, id, lease); e != nil || tx.Commit() != nil {
			return false
		}
		if name == "ntfy" {
			uid = destination
		}
		if name == "webhook" {
			uid = id + ":" + ch
		}
		if providers[name] != nil && providers[name](app, uid, priority) {
			// Persist the observed response before the separately fenced result write.
			_, _ = db.Exec("update delivery_attempts set receipt='positive_response',reviewed=clock_timestamp() where attempt_id=$1 and decision is null", lease)
			break
		}
		if providers[name] != nil && (name != "webhook" || !retrySafeHook()) {
			state = "UNKNOWN_RESULT"
			reason = "reconcile"
			break
		}
		state = "RETRYING"
		reason = "provider_unavailable"
		delay = 1<<min(attempt, 8) + rand.IntN(4)
		if attempt >= 8 {
			state = "FAILED"
		}

	}
	if expired || !enabled || muted {
		if tx.Commit() != nil {
			return false
		}
	}
	r, e := db.Exec("update jobs set dispatching=false,failures=failures+case when $1 in ('RETRYING','FAILED') then 1 else 0 end,state=$1,reason=$2,due=now()+$3*interval '1 second',lease=null where event=$4 and lease=$5 and due>clock_timestamp()", state, reason, delay, id, lease)
	if e != nil {
		return false
	}
	n, _ := r.RowsAffected()
	return n == 1
}

func inboxWorker(shard int) {
	// Start with a short discovery round. Increase the equal per-app
	// budget only while this shard has sustained demand.
	quantum := 16
	for i := 0; ; i++ {
		n, e := drain(i%4 == 0, shard, quantum)
		if n >= int64(quantum) {
			quantum = min(64, quantum*2)
		} else {
			quantum = 16
		}
		if e != nil {
			time.Sleep(time.Second)
		} else if n == 0 {
			time.Sleep(25 * time.Millisecond)
		}
	}
}

// Only one sweeper per process. A crashed dispatch may have reached its destination.
func reconcileExpired() {
	for {
		db.Exec(`update jobs j set state=case when d.receipt is not null then 'PROVIDER_ACCEPTED' else 'UNKNOWN_RESULT' end,
 reason=case when d.receipt is not null then 'recorded_response' else 'reconcile' end,lease=null,dispatching=false
 from delivery_attempts d where j.lease=d.attempt_id and j.dispatching and j.state='PROCESSING' and j.due<=now()`)
		db.Exec(`update jobs j set state='UNKNOWN_RESULT',reason='legacy_dispatch',lease=null,dispatching=false where dispatching and state='PROCESSING' and due<=now() and not exists(select from delivery_attempts d where d.attempt_id=j.lease)`)
		time.Sleep(time.Second)
	}
}
