package main

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"
)

// Only the broker operator process receives the local ntfy administration config.
func ntfyAdmin(password string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "ntfy", args...)
	cmd.Env = []string{"NTFY_CONFIG_FILE=" + os.Getenv("NTFY_CONFIG_FILE"), "NTFY_PASSWORD=" + password}
	b, e := cmd.CombinedOutput()
	return string(b), e
}
func brokerOnline() bool {
	r, e := client.Get("http://127.0.0.1:8091/v1/health")
	if e != nil {
		return false
	}
	defer r.Body.Close()
	return r.StatusCode == http.StatusOK
}
func removePrincipal(name string) bool {
	if !brokerOnline() {
		return false
	}
	ntfyAdmin("", "user", "del", name)
	listing, e := ntfyAdmin("", "user", "list")
	return e == nil && strings.Contains(listing, "user * (role: anonymous") && !strings.Contains(listing, "user "+name+" (") && brokerOnline()
}
func provisionDevice(id string) error {
	var app int
	var device string
	err := db.QueryRow(`insert into broker_devices(device,app,state) select device,app,'PROVISIONING' from credentials where device=$1 and not revoked and expires>now() and role='device' returning app,device`, id).Scan(&app, &device)
	if err != nil {
		return err
	}
	name := "d-" + device
	raw := secret()
	topic := "nx-" + hash(fmt.Sprintf("%d:%s", app, device))[:40]
	if _, err = ntfyAdmin(raw, "user", "add", name); err == nil {
		_, err = ntfyAdmin("", "access", name, topic, "ro")
	}
	if err == nil {
		err = db.QueryRow(`update broker_devices b set state='ACTIVE',updated=now() from credentials c where c.device=b.device and b.device=$1 and b.state='PROVISIONING' and not c.revoked and c.expires>now() returning b.app`, device).Scan(&app)
	}
	if err != nil {
		db.Exec("update broker_devices set state='REVOCATION_PENDING' where device=$1", device)
		return err
	}
	fmt.Println(name, topic, raw)
	return nil
}
func reconcileBroker() error {
	_, err := db.Exec(`update broker_devices b set state='REVOCATION_PENDING',due=now() from credentials c where c.device=b.device and
 ((b.state='ACTIVE' and (c.expires<=now() or c.revoked)) or (b.state='PROVISIONING' and b.updated<now()-interval '1 minute'))`)
	if err != nil {
		return err
	}
	var device string
	for {
		err = db.QueryRow(`with pick as (select device from broker_devices where state in ('REVOCATION_PENDING','REVOCATION_FAILED') and due<=now() order by due limit 1 for update skip locked)
 update broker_devices b set due=now()+interval '30 seconds',attempts=attempts+1 from pick where b.device=pick.device returning b.device`).Scan(&device)
		if err == sql.ErrNoRows {
			return nil
		}
		if err != nil {
			return err
		}
		state := "REVOCATION_FAILED"
		if removePrincipal("d-" + device) {
			state = "BROKER_REVOKED"
		}
		_, err = db.Exec(`with changed as (update broker_devices set state=$2,updated=now(),due=now()+least(300,attempts*2)*interval '1 second' where device=$1 and state<>'BROKER_REVOKED' returning app,device)
 insert into audit(app,entity,action) select app,device,$2 from changed`, device, state)
		if err != nil {
			return err
		}
	}
}
