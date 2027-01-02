alter table apps add column if not exists queue_limit int not null default 5000 check(queue_limit>0);
alter table jobs add column if not exists partition_id int;
alter table jobs add column if not exists urgency int;
update jobs j set partition_id=e.app,urgency=e.priority from events e where j.event=e.id and j.partition_id is null;
alter table jobs alter column partition_id set not null;
alter table jobs alter column urgency set not null;
create index if not exists pending_scope on jobs(partition_id,due) where state in ('QUEUED','RETRYING','PROCESSING');
create index if not exists external_pending on jobs(due) where channel<>'inapp' and state in ('QUEUED','RETRYING','PROCESSING');
alter table members add column if not exists filtered boolean not null default false;
update members m set filtered=true where exists(select from subscriptions s where s.app=m.app and s.uid=m.uid);
alter table members add column if not exists zone text not null default 'UTC';
alter table members add column if not exists quiet_start int;
alter table members add column if not exists quiet_end int;
alter table events add column if not exists template text not null default '';
alter table events add column if not exists locale text not null default '';
alter table events add column if not exists target uuid;
create table if not exists history(event uuid references events on delete cascade,channel text,state text,at timestamptz default clock_timestamp(),seq bigint generated always as identity primary key);
create index if not exists by_event on history(event,seq);
create or replace function job_history() returns trigger language plpgsql as $$
begin
 if tg_op='INSERT' then
  insert into history(event,channel,state) values(new.event,new.channel,'RECEIVED'),(new.event,new.channel,'VALIDATED');
 elsif old.state=new.state then return new;
 elsif new.channel='inapp' and old.state='QUEUED' and new.state='PROVIDER_ACCEPTED' then
  insert into history(event,channel,state) values(new.event,new.channel,'PROCESSING');
 end if;
 insert into history(event,channel,state) values(new.event,new.channel,new.state);
 return new;
end $$;
create or replace trigger job_trace after insert or update of state on jobs for each row execute function job_history();
create or replace function read_history() returns trigger language plpgsql as $$
begin
 if old.ack is null and new.ack is not null then insert into history(event,channel,state) values(new.id,'inapp','DEVICE_ACKNOWLEDGED'); end if;
 if old.seen is null and new.seen is not null then insert into history(event,channel,state) values(new.id,'inapp','READ'); end if;
 return new;
end $$;
create or replace trigger read_trace after update of ack,seen on events for each row execute function read_history();
create or replace function quiet(z text,s int,f int,t timestamptz) returns boolean language sql stable as $$
 select coalesce(case when s<f then h>=s and h<f when s>f then h>=s or h<f else false end,false)
 from (select extract(hour from t at time zone z)::int h) x
$$;
create or replace view delivery_policy as
select e.id,e.app,e.uid,e.priority,e.expires,
a.active and m.active and e.kind=any(a.allowed) and exists(select from credentials c where c.app=e.app and c.uid=e.uid and (e.target is null or e.target=c.device) and not revoked and expires>now()) and
(not m.filtered or exists(select from subscriptions s where s.app=e.app and s.uid=e.uid and s.kind=e.kind)) enabled,
coalesce(m.muted_until>now(),false) or quiet(m.zone,m.quiet_start,m.quiet_end,now()) muted
from events e join apps a on a.id=e.app join members m using(app,uid);
-- Avoid repeated global due-index scans for each individual application.
drop index if exists runnable;
create index if not exists ready_priority on jobs(partition_id,urgency desc,due) where channel='inapp' and state in ('QUEUED','RETRYING','PROCESSING');
alter table audit add column if not exists actor uuid;
alter table events add column if not exists category text not null default 'informational';
alter table events add column if not exists group_key text not null default '';
alter table events add column if not exists action text not null default '';
alter table events add column if not exists original_delay int not null default 0;
create index if not exists recent_notifications on events(app,created desc);
create index if not exists recent_jobs on jobs(partition_id,due desc);
alter table apps add column if not exists project text;
create table if not exists teams(app int,team text,uid text,primary key(app,team,uid),foreign key(app,uid) references members);
create table if not exists escalation_rules(app int,kind text,delegate text,min_delay int check(min_delay between 1 and 86400),primary key(app,kind),foreign key(app,delegate) references members);
alter table events add column if not exists team text;
alter table events add column if not exists parent uuid references events(id) on delete cascade;
create index if not exists child_lookup on events(parent) where parent is not null;
create or replace view route_policy as
select d.id,d.app,d.uid,d.priority,d.expires,
d.enabled and (e.team is null or exists(select from teams t where t.app=e.app and t.uid=e.uid and t.team=e.team))
and (e.parent is null or exists(select from events parent_event join escalation_rules rule on rule.app=parent_event.app and rule.kind=parent_event.kind
where parent_event.id=e.parent and parent_event.app=e.app and parent_event.kind=e.kind and parent_event.accepted is not null and parent_event.ack is null and parent_event.seen is null and parent_event.expires>now()
and rule.delegate=e.uid and e.created+e.original_delay*interval '1 second'>=parent_event.accepted+rule.min_delay*interval '1 second')) enabled,d.muted
from delivery_policy d join events e on d.id=e.id;
alter table audit add column if not exists db_actor text;
alter table audit alter column db_actor set default current_user;
alter table jobs add column if not exists failures integer not null default 0;
create index if not exists audit_recent on audit(app,at desc);
