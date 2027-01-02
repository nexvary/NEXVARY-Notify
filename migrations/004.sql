-- Write transition history in sets, preserving order within each destination.
drop trigger if exists job_trace on jobs;
create or replace function job_insert_history() returns trigger language plpgsql as $$
begin
 insert into history(event,channel,state)
 select j.event,j.channel,s.value from inserted_jobs j
 cross join lateral unnest(array['RECEIVED','VALIDATED',j.state]) with ordinality s(value,n)
 order by s.n;
 return null;
end $$;
create or replace function job_update_history() returns trigger language plpgsql as $$
begin
 insert into history(event,channel,state)
 select j.event,j.channel,s.value from updated_jobs j join previous_jobs p using(event,channel)
 cross join lateral unnest(case when j.channel='inapp' and p.state='QUEUED' and j.state='PROVIDER_ACCEPTED'
 then array['PROCESSING',j.state] else array[j.state] end) with ordinality s(value,n)
 where j.state is distinct from p.state order by s.n;
 return null;
end $$;
create or replace trigger job_insert_trace after insert on jobs
 referencing new table as inserted_jobs for each statement execute function job_insert_history();
create or replace trigger job_update_trace after update on jobs
 referencing old table as previous_jobs new table as updated_jobs for each statement execute function job_update_history();
