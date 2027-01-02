package main

import (
	"encoding/hex"
	"github.com/lib/pq"
	"log"
	"os"
	"strings"
)

func readPassword(path string) string {
	b, e := os.ReadFile(path)
	must(e)
	v := strings.TrimSpace(string(b))
	if raw, e := hex.DecodeString(v); e != nil || len(raw) != 24 {
		log.Fatal("expected 24-byte hex database secret")
	}
	return v
}
func configureRuntime() {
	if os.Getenv("PROVISION_RUNTIME") != "1" {
		return
	}
	tx, e := db.Begin()
	must(e)
	defer tx.Rollback()
	for _, role := range []string{"notify_api", "notify_worker"} {
		password := readPassword("/run/secrets/" + role)
		var exists bool
		must(tx.QueryRow("select exists(select from pg_roles where rolname=$1)", role).Scan(&exists))
		if !exists {
			_, e = tx.Exec("create role " + role + " login nosuperuser nocreatedb nocreaterole")
			must(e)
		}
		_, e = tx.Exec("alter role " + role + " password " + pq.QuoteLiteral(password))
		must(e)
	}
	_, e = tx.Exec(`
 revoke create on schema public from public;
 grant usage on schema public to notify_api,notify_worker;
 grant select on schema_history,schema_registry to notify_api,notify_worker;
 grant select on delivery_attempts,broker_devices,route_policy to notify_api;
 grant update(receipt,actor,decision,reviewed) on delivery_attempts to notify_api;
 grant update(reason) on jobs to notify_api;
 grant insert,select on delivery_attempts to notify_worker;
 grant update(receipt,decision,reviewed) on delivery_attempts to notify_worker;
 grant select,insert,update on api_usage to notify_api;
 grant update(dispatching) on jobs to notify_worker;
 grant select on teams,escalation_rules,apps,members,events,jobs,subscriptions,history,audit,credentials to notify_api;
 grant insert on credentials,events,jobs,subscriptions,audit,history to notify_api;
 grant update(revoked) on credentials to notify_api;
 grant update(filtered,locale,muted_until,zone,quiet_start,quiet_end) on members to notify_api;
 grant update(external_id,ack,seen) on events to notify_api;
 grant update(state,due) on jobs to notify_api;
 grant delete on subscriptions to notify_api;
 grant select(app,uid,device,revoked,expires) on credentials to notify_worker;
 grant select on route_policy,delivery_policy,jobs,apps,events to notify_worker;
 grant update(state,due,failures,attempt,lease,reason) on jobs to notify_worker;
 grant update(accepted) on events to notify_worker;
 grant insert on history to notify_worker;
 alter table credentials enable row level security;
 drop policy if exists runtime_read on credentials;
 drop policy if exists runtime_issue on credentials;
 drop policy if exists runtime_revoke on credentials;
 create policy runtime_read on credentials for select to notify_api,notify_worker using(true);
 create policy runtime_issue on credentials for insert to notify_api with check(role='device');
 create policy runtime_revoke on credentials for update to notify_api using(role='device') with check(revoked);
 `)
	must(e)
	must(tx.Commit())
}
