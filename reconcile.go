package main

// Resolve only the exact outstanding attempt. The decision, authorization check,
// lease fence and audit entry commit together. The worker checks policy again.
func reviewAttempt(app int, actor, attempt, decision string) bool {
	if decision != "CONFIRM_ACCEPTED" && decision != "CONFIRM_NOT_SENT" && decision != "CANCEL" {
		return false
	}
	r, e := db.Exec(`with selected as (
 select d.* from delivery_attempts d join jobs j on j.event=d.event and j.channel=d.channel
 join route_policy p on p.id=d.event
 where d.app=$1 and d.attempt_id=$2 and d.decision is null and d.receipt is null
 and j.state='UNKNOWN_RESULT' and j.lease is null
 and d.attempt_id=(select x.attempt_id from delivery_attempts x where x.event=d.event and x.channel=d.channel order by started desc limit 1)
 and ($3<>'CONFIRM_NOT_SENT' or (p.enabled and p.expires>clock_timestamp() and
 (d.channel not like 'ntfy:%' or exists(select from credentials c where c.app=p.app and c.uid=p.uid and 'ntfy:'||c.device=d.channel and not c.revoked and c.expires>clock_timestamp()))))
 and exists(select from credentials where app=$1 and device=$4 and role='admin' and not revoked and expires>clock_timestamp())
 for update of j,d),
 reviewed as (update delivery_attempts d set decision=$3,actor=$4,reviewed=clock_timestamp() from selected s where d.attempt_id=s.attempt_id returning d.*),
 resolved as(update jobs j set state=case $3 when 'CONFIRM_ACCEPTED' then 'PROVIDER_ACCEPTED' when 'CANCEL' then 'CANCELLED' else 'QUEUED' end,reason='reviewed',due=now() from reviewed r where j.event=r.event and j.channel=r.channel returning r.attempt_id)
 insert into audit(app,entity,actor,action) select $1,attempt_id,$4,'review_'||$3 from resolved`, app, attempt, decision, actor)
	if e != nil {
		return false
	}
	n, _ := r.RowsAffected()
	return n == 1
}
