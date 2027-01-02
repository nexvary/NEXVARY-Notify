package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"github.com/lib/pq"
	"os"
)

// Serialize quota admission per app. The event upsert and all channel jobs
// share a transaction. Roll back the entire batch on any conflicting key.
func admit(ctx context.Context, app int, events []Event) ([]string, int) {
	return admitResult(ctx, app, events, nil)
}
func admitResult(ctx context.Context, app int, events []Event, duplicate *bool) ([]string, int) {
	payload := []M{}
	seen := map[string]Event{}
	for _, v := range events {
		if v.TTL == 0 {
			v.TTL = 3600
		}
		if v.Category == "" {
			v.Category = "informational"
		}
		if !categories[v.Category] || v.Group != "" && !valid.MatchString(v.Group) || v.Action != "" && v.Action != "open" {
			return nil, 400
		}
		pr := priorities[v.Priority]
		uid := v.Recipient.User
		if !valid.MatchString(v.ID) || !valid.MatchString(uid) || !valid.MatchString(v.Type) || !valid.MatchString(v.Resource) || pr == 0 || v.TTL < 1 || v.TTL > 604800 || v.Delay < 0 || v.Delay >= v.TTL || v.Locale != "" && v.Locale != "ar" && v.Locale != "en" || !templateOK(v.Template) {
			return nil, 400
		}
		if old, ok := seen[v.ID]; ok {
			if old != v {
				return nil, 409
			}
			continue
		}
		seen[v.ID] = v
		payload = append(payload, M{"k": v.ID, "u": uid, "kind": v.Type, "r": v.Resource, "p": pr, "ttl": v.TTL, "delay": v.Delay, "tpl": v.Template, "lang": v.Locale, "target": v.Device, "team": v.team, "parent": v.parent, "cat": v.Category, "grp": v.Group, "act": v.Action})
	}
	b, _ := json.Marshal(payload)
	tx, e := db.BeginTx(ctx, nil)
	if e != nil {
		return nil, 503
	}
	defer tx.Rollback()
	if _, e = tx.Exec("select pg_advisory_xact_lock(9101,$1)", app); e != nil {
		return nil, 503
	}
	var quota int
	if e = tx.QueryRow("select queue_limit from apps where id=$1 and active", app).Scan(&quota); e != nil {
		return nil, 403
	}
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
	var pushUser string
	if lab, ok := pushConfig(); ok && lab.App == app {
		channels = append(channels, "webpush")
		pushUser = lab.User
	}
	rows, e := tx.Query(`with input as materialized(select * from jsonb_to_recordset($2) as x(k text,u text,kind text,r text,p int,ttl int,delay int,tpl text,lang text,target text,cat text,grp text,act text,team text,parent text)),
 saved as(insert into events(app,uid,external_id,kind,resource,priority,expires,template,locale,target,category,group_key,action,original_delay,team,parent)
 select $1,u,k,kind,r,p,now()+ttl*interval '1 second',tpl,lang,nullif(target,'')::uuid,cat,grp,act,delay,nullif(team,''),nullif(parent,'')::uuid from input join members m on m.app=$1 and m.uid=u join apps a on a.id=m.app
 where m.active and kind=any(a.allowed) and (target='' or exists(select from credentials c where c.app=$1 and c.uid=u and c.device::text=target and not revoked and expires>now()))
 on conflict(app,external_id) do update set external_id=excluded.external_id where (events.uid,events.kind,events.resource,events.priority,events.template,events.locale,events.target,events.category,events.group_key,events.action,events.original_delay,events.team,events.parent) is not distinct from (excluded.uid,excluded.kind,excluded.resource,excluded.priority,excluded.template,excluded.locale,excluded.target,excluded.category,excluded.group_key,excluded.action,excluded.original_delay,excluded.team,excluded.parent)
 returning id,external_id,priority,xmax=0 fresh),
 queued as(insert into jobs(event,channel,due,partition_id,urgency)
 select id,case when c='ntfy' then 'ntfy:'||d.device else c end,now()+delay*interval '1 second',$1,priority from saved join input on external_id=k cross join unnest($3::text[]) c
 left join credentials d on c='ntfy' and d.app=$1 and d.uid=u and not d.revoked and d.expires>now() and (target='' or target=d.device::text)
 where fresh and (c<>'ntfy' or d.device is not null) and (c<>'webpush' or u=$4) and ((target='' and parent='') or c='inapp' or (c='ntfy' and parent='')))
 select external_id,id,fresh from saved`, app, string(b), pq.Array(channels), pushUser)
	if e != nil {
		return nil, 503
	}
	defer rows.Close()
	ids := map[string]string{}
	for rows.Next() {
		var k, id string
		var fresh bool
		if rows.Scan(&k, &id, &fresh) != nil {
			return nil, 503
		}
		ids[k] = id
		if duplicate != nil && fresh {
			*duplicate = false
		}
	}
	if rows.Err() != nil {
		return nil, 503
	}
	if len(ids) != len(payload) {
		return nil, 403
	}
	var overflow bool
	if tx.QueryRow("select exists(select from jobs where partition_id=$1 and state in ('QUEUED','RETRYING','PROCESSING') offset $2)", app, quota).Scan(&overflow) != nil {
		return nil, 503
	}
	if overflow {
		return nil, 429
	}
	if tx.Commit() != nil {
		return nil, 503
	}
	result := []string{}
	for _, v := range events {
		result = append(result, ids[v.ID])
	}
	return result, 0
}

// A bounded slice per app prevents a large backlog occupying every slot.
// Every fourth pass serves oldest due items regardless of priority.
var drains [2]*sql.Stmt

func prepareDrains() {
	for i := range drains {
		stmt, err := db.Prepare(drainSQL(i == 1))
		must(err)
		drains[i] = stmt
	}
}

func drainSQL(oldest bool) string {
	order := "urgency desc,due"
	if oldest {
		order = "due"
	}
	return `with picks as materialized (
 select q.event from apps a cross join lateral (
 select event from jobs where partition_id=a.id and channel='inapp' and state in ('QUEUED','PROCESSING','RETRYING') and due<=now()
 order by ` + order + ` limit $2 for update skip locked) q where a.id%4=$1),
 decisions as materialized(select p.event,case when d.expires<=clock_timestamp() then 'EXPIRED' when not enabled then 'CANCELLED' when muted then 'QUEUED' else 'PROVIDER_ACCEPTED' end status,d.expires from picks p cross join lateral (select * from route_policy where id=p.event offset 0) d),
 finished as(update jobs j set state=status,attempt=attempt+1,lease=null,reason=case when status='CANCELLED' then 'policy' else '' end,due=case when status='QUEUED' then least(expires,now()+interval '5 seconds') else due end from decisions d where j.event=d.event and channel='inapp' returning j.event,j.state)
 update events set accepted=clock_timestamp() from finished where id=event and state='PROVIDER_ACCEPTED'`
}
func drain(oldest bool, shard, quantum int) (int64, error) {
	i := 0
	if oldest {
		i = 1
	}
	r, err := drains[i].Exec(shard, quantum)
	if err != nil {
		return 0, err
	}
	return r.RowsAffected()
}
