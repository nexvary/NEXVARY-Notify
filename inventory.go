package main

// An app administrator sees metadata for their partition only.
const inventory = `select json_build_object(
'project',(select project from apps where id=$1),'templates',$2::jsonb,
'users',(select coalesce(json_agg(t),'[]') from (select uid,active,locale,filtered from members where app=$1 order by uid limit 100)t),
'devices',(select coalesce(json_agg(t),'[]') from (select uid,device,expires,revoked from credentials where app=$1 and role='device' order by expires desc limit 100)t),
'access',(select coalesce(json_agg(t),'[]') from (select role,count(*) from credentials where app=$1 and not revoked and expires>now() group by role)t),
'subscriptions',(select coalesce(json_agg(t),'[]') from (select kind,count(*) from subscriptions where app=$1 group by kind)t),
'events',(select coalesce(json_agg(t),'[]') from (select id,kind,priority,created,accepted,seen from events where app=$1 order by created desc limit 100)t),
'logs',(select coalesce(json_agg(t),'[]') from (select event,channel,state,reason,attempt,due from jobs where partition_id=$1 order by due desc limit 100)t),
'failed',(select coalesce(json_agg(t),'[]') from (select event,channel,reason,attempt from jobs where partition_id=$1 and state='FAILED' limit 100)t),
'limit',(select queue_limit from apps where id=$1))`
