create table if not exists api_usage (
 bucket timestamptz, scope text, hits bigint not null, primary key(bucket,scope)
);
alter table jobs add column if not exists dispatching boolean not null default false;
alter table credentials add column if not exists installation uuid default gen_random_uuid();
create index if not exists ambiguous_dispatch on jobs(due) where dispatching;
