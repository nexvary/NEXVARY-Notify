create table if not exists apps(
 id serial primary key, org text not null, product text not null, env text not null check(env in ('development','testing','staging','production')), allowed text[] not null, active boolean default true, unique(org,product,env));
create table if not exists members(
 app int references apps, uid text, muted_until timestamptz, locale text default 'en', active boolean default true, primary key(app,uid));
create table if not exists credentials(
 digest text primary key, app int not null references apps, uid text, role text not null check(role in ('sender','device','admin')), expires timestamptz not null, revoked boolean default false, device uuid unique default gen_random_uuid(), foreign key(app,uid) references members, check((role='device')=(uid is not null)));
create table if not exists subscriptions(app int,uid text,kind text,primary key(app,uid,kind),foreign key(app,uid) references members);
create table if not exists events(
 id uuid primary key default gen_random_uuid(),app int,uid text,external_id text not null,kind text not null,resource text not null,priority int not null,created timestamptz default now(),expires timestamptz not null,accepted timestamptz,ack timestamptz,seen timestamptz,unique(app,external_id),foreign key(app,uid) references members);
create table if not exists jobs(
 event uuid references events on delete cascade,channel text,state text default 'QUEUED',due timestamptz not null,attempt int default 0,lease uuid,reason text,primary key(event,channel));
create index if not exists runnable on jobs(due) where state in ('QUEUED','PROCESSING','RETRYING');
create index if not exists inbox on events(app,uid,created desc);
create table if not exists audit(app int, action text, entity uuid, at timestamptz default now());
create index if not exists device_lookup on credentials(app,uid) where not revoked;
