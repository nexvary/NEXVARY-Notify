package main

import "strconv"

var categories = map[string]bool{"informational": true, "success": true, "warning": true, "error": true, "critical": true, "security": true, "billing": true, "communication": true, "system": true, "backup": true, "recovery": true, "update": true, "emergency": true}

func series(v Event, count, every int) []Event {
	if count < 2 || count > 100 || every < 1 || every > 604800 || v.Delay < 0 || v.Delay > 604800 || !valid.MatchString(v.ID) {
		return nil
	}
	items := make([]Event, count)
	for i := range items {
		items[i] = v
		items[i].Delay += i * every
		items[i].ID = "series:" + hash(v.ID+":"+strconv.Itoa(i))
	}
	return items
}
func reschedule(app int, id string, delay int, actor string) bool {
	if delay < 0 || delay > 604800 {
		return false
	}
	r, e := db.Exec(`with locked as materialized(select event,state from jobs where partition_id=$1 and event=$2 for update),
 changed as(update jobs set due=now()+$3*interval '1 second' from events where id=event and app=$1 and id=$2 and expires>now()+$3*interval '1 second' and (select bool_and(state='QUEUED') from locked) returning event)
 insert into audit(app,entity,action,actor) select distinct $1::int,event,'reschedule',$4::uuid from changed`, app, id, delay, actor)
	if e != nil {
		return false
	}
	n, _ := r.RowsAffected()
	return n == 1
}
