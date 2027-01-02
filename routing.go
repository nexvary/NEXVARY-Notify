package main

import (
	"context"
	"log"
	"strconv"
)

// Membership and delegation are operator-managed, never inferred from a request.
func configureRoute(a []string) {
	if len(a) < 3 {
		log.Fatal("project APP NAME | team APP TEAM MEMBER | leave APP TEAM MEMBER | escalation APP TYPE DELEGATE DELAY")
	}
	for _, s := range a[1:] {
		if !valid.MatchString(s) {
			log.Fatal("invalid identifier")
		}
	}
	tx, e := db.Begin()
	must(e)
	defer tx.Rollback()
	switch a[0] {
	case "project":
		_, e = tx.Exec("update apps set project=$2 where id=$1", a[1], a[2])
	case "team", "leave":
		if len(a) != 4 {
			log.Fatal("expected APP TEAM MEMBER")
		}
		q := "insert into teams values($1,$2,$3) on conflict do nothing"
		if a[0] == "leave" {
			q = "delete from teams where app=$1 and team=$2 and uid=$3"
		}
		_, e = tx.Exec(q, a[1], a[2], a[3])
	case "escalation":
		if len(a) != 5 {
			log.Fatal("expected APP TYPE DELEGATE DELAY")
		}
		_, e = tx.Exec("insert into escalation_rules values($1,$2,$3,$4) on conflict(app,kind) do update set delegate=excluded.delegate,min_delay=excluded.min_delay", a[1], a[2], a[3], a[4])
	case "unroute":
		_, e = tx.Exec("delete from escalation_rules where app=$1 and kind=$2", a[1], a[2])
	}
	must(e)
	_, e = tx.Exec("insert into audit(app,action) values($1,$2)", a[1], a[0])
	must(e)
	must(tx.Commit())
}
func teamSend(ctx context.Context, app int, name string, event Event) ([]string, int) {
	if !valid.MatchString(name) || !valid.MatchString(event.ID) || event.Device != "" || event.Recipient.User != "" {
		return nil, 400
	}
	rows, e := db.QueryContext(ctx, "select uid from teams where app=$1 and team=$2 order by uid limit 101", app, name)
	if e != nil {
		return nil, 503
	}
	defer rows.Close()
	var recipients []Event
	for rows.Next() {
		v := event
		v.team = name
		if rows.Scan(&v.Recipient.User) != nil {
			return nil, 503
		}
		v.ID = "team:" + hash(name+"\n"+v.ID+"\n"+v.Recipient.User)
		recipients = append(recipients, v)
	}
	if rows.Err() != nil {
		return nil, 503
	}
	if len(recipients) == 0 || len(recipients) > 100 {
		return nil, 403
	}
	return admit(ctx, app, recipients)
}
func escalate(ctx context.Context, app int, parent string) ([]string, int) {
	v := Event{parent: parent, Priority: "URGENT", ID: "escalation:" + hash(parent), Template: "notice"}
	e := db.QueryRowContext(ctx, `select e.kind,r.delegate,r.min_delay from events e join escalation_rules r on r.app=e.app and r.kind=e.kind where e.id=$1 and e.app=$2 and e.parent is null and e.accepted is not null and e.ack is null and e.seen is null and e.expires>now()+r.min_delay*interval '1 second'`, parent, app).Scan(&v.Type, &v.Recipient.User, &v.Delay)
	if e != nil {
		return nil, 403
	}
	v.Resource = "alert-" + strconv.Itoa(app)
	v.TTL = v.Delay + 3600
	return admit(ctx, app, []Event{v})
}
