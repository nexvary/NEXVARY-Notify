package main

import (
	"math/rand/v2"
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
	e := db.QueryRow(`with next as (select event,channel from jobs where channel<>'inapp' and state in ('QUEUED','PROCESSING','RETRYING') and due<=now() order by due limit 1 for update skip locked)
 update jobs j set state='PROCESSING',attempt=attempt+1,due=now()+interval '20 seconds',lease=gen_random_uuid() from next n where j.event=n.event and j.channel=n.channel returning j.event,j.channel,j.lease,j.failures+1`).Scan(&id, &ch, &lease, &attempt)
	if e != nil {
		return false
	}
	tx, e := db.Begin()
	if e != nil {
		return false
	}
	defer tx.Rollback()
	var app, priority int
	var uid string
	var expired, enabled, muted bool
	e = tx.QueryRow(`select app,uid,priority,expires<=clock_timestamp(),enabled,muted from route_policy join jobs j on event=id where id=$1 and lease=$2 for update of j`, id, lease).Scan(&app, &uid, &priority, &expired, &enabled, &muted)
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
	case providers[ch] == nil || !providers[ch](app, uid, priority):
		state = "RETRYING"
		reason = "provider_unavailable"
		delay = 1<<min(attempt, 8) + rand.IntN(4)
		if attempt >= 8 {
			state = "FAILED"
		}

	}
	_, e = tx.Exec("update jobs set failures=failures+case when $1 in ('RETRYING','FAILED') then 1 else 0 end,state=$1,reason=$2,due=now()+$3*interval '1 second',lease=null where event=$4 and lease=$5", state, reason, delay, id, lease)
	return e == nil && tx.Commit() == nil
}

func inboxWorker(shard int) {
	for i := 0; ; i++ {
		n, e := drain(i%4 == 0, shard)
		if e != nil {
			time.Sleep(time.Second)
		} else if n == 0 {
			time.Sleep(25 * time.Millisecond)
		}
	}
}
