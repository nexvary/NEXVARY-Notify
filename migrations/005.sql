-- Record only committed migrations. Keep runtime roles read-only on the registry.
create table schema_history(
 version integer primary key, checksum text not null, installed_at timestamptz not null default clock_timestamp(),
 installed_by name not null default current_user, adopted boolean not null);
create table schema_registry(
 singleton boolean primary key default true check(singleton),
 version int not null references schema_history, min_server int not null, min_worker int not null);
revoke create on schema public from public;

-- Old binaries do not understand the registry. Reject the legacy trigger even if
-- the operator accidentally runs a previous migrator as the schema owner.
create function public.notify_guard_trace() returns event_trigger language plpgsql
set search_path=pg_catalog as $$
begin
 if exists(select from pg_trigger where tgrelid=to_regclass('public.jobs')
           and tgname='job_trace' and not tgisinternal) then
   raise exception 'legacy job_trace prohibited by Notify schema';
 end if;
end $$;
do $$
begin
 if current_setting('is_superuser')='on' then
  execute 'create event trigger notify_no_legacy on ddl_command_end when tag in (''CREATE TRIGGER'') execute function public.notify_guard_trace()';
 end if;
end $$;

-- Preserve the routing checks while avoiding a second events primary-key lookup.
create or replace view route_policy as
select e.id,e.app,e.uid,e.priority,e.expires,
a.active and m.active and e.kind=any(a.allowed) and exists(select from credentials c where c.app=e.app and c.uid=e.uid and (e.target is null or e.target=c.device) and not revoked and expires>now()) and
(not m.filtered or exists(select from subscriptions s where s.app=e.app and s.uid=e.uid and s.kind=e.kind)) and (e.team is null or exists(select from teams t where t.app=e.app and t.uid=e.uid and t.team=e.team))
and (e.parent is null or exists(select from events parent_event join escalation_rules rule on rule.app=parent_event.app and rule.kind=parent_event.kind
where parent_event.id=e.parent and parent_event.app=e.app and parent_event.kind=e.kind and parent_event.accepted is not null and parent_event.ack is null and parent_event.seen is null and parent_event.expires>now()
and rule.delegate=e.uid and e.created+e.original_delay*interval '1 second'>=parent_event.accepted+rule.min_delay*interval '1 second')) enabled,
coalesce(m.muted_until>now(),false) or quiet(m.zone,m.quiet_start,m.quiet_end,now()) muted
from events e join apps a on a.id=e.app join members m using(app,uid);

create table broker_devices(
 device uuid primary key references credentials(device), app integer references apps,
 state text not null default 'ACTIVE', attempts int not null default 0, due timestamptz not null default now(),
 updated timestamptz not null default now());
create index broker_due on broker_devices(due) where state in ('REVOCATION_PENDING','REVOCATION_FAILED');
create function public.schedule_revocation() returns trigger language plpgsql security definer
set search_path=pg_catalog,public as $$
begin
 update public.broker_devices set state='REVOCATION_PENDING',due=now(),updated=now()
 where device=new.device and state in ('ACTIVE','PROVISIONING');
 update public.jobs set state='CANCELLED',reason='device_revoked'
 where partition_id=new.app and channel='ntfy:'||new.device and state in ('QUEUED','RETRYING');
 return new;
end $$;
create trigger device_revoke after update of revoked on credentials for each row
 when (new.revoked and not old.revoked and new.role='device') execute function schedule_revocation();

create table delivery_attempts(
 attempt_id uuid primary key,event uuid not null references events on delete cascade,channel text not null,
 app int not null,started timestamptz default clock_timestamp(),receipt text,decision text,reviewed timestamptz,actor uuid);
create index attempt_scope on delivery_attempts(app,event,channel,started desc);
insert into delivery_attempts(attempt_id,event,channel,app)
 select coalesce(lease,gen_random_uuid()),event,channel,partition_id from jobs where state='UNKNOWN_RESULT' or dispatching;
