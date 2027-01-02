package main

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"database/sql"
	"embed"
	"encoding/hex"
	"fmt"
	"github.com/lib/pq"
	"io/fs"
	"log"
	"net/http"
	"os"
	"regexp"
	"strings"
	"time"
)

//go:embed migrations/* dashboard/*
var files embed.FS
var db *sql.DB
var valid = regexp.MustCompile("^[A-Za-z0-9_.:-]{1,128}$")

func secret() string {
	b := make([]byte, 32)
	_, err := rand.Read(b)
	must(err)
	return hex.EncodeToString(b)
}
func hash(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
func must(e error) {
	if e != nil {
		log.Fatal("operation failed: ", e)
	}
}
func main() {
	a := os.Args[1:]
	if len(a) == 0 {
		log.Fatal("use migrate | server | worker | app create ORG PRODUCT ENV TYPE,... | device APP USER | admin APP | doctor")
	}
	if local(a) {
		return
	}
	if role := os.Getenv("RUNTIME_ROLE"); role != "" {
		if role != "notify_api" && role != "notify_worker" {
			log.Fatal("invalid runtime role")
		}
		must(os.Setenv("DATABASE_URL", "postgres://"+role+":"+readPassword("/run/secrets/"+role)+"@db/notify?sslmode=disable"))
	}
	if os.Getenv("DATABASE_URL") == "" {
		log.Fatal("DATABASE_URL required")
	}
	var e error
	db, e = sql.Open("postgres", os.Getenv("DATABASE_URL"))
	must(e)
	db.SetMaxOpenConns(24)
	// Keep the four shards and external loops warm between batches.
	db.SetMaxIdleConns(12)
	db.SetConnMaxIdleTime(2 * time.Minute)
	switch a[0] {
	case "team", "project", "leave", "escalation", "unroute":
		configureRoute(a)
	case "broker":
		must(schemaCheck("broker"))
		if os.Getenv("NTFY_CONFIG_FILE") == "" {
			log.Fatal("NTFY_CONFIG_FILE required")
		}
		if len(a) == 3 && a[1] == "enroll" {
			must(provisionDevice(a[2]))
			return
		}
		if len(a) != 2 || (a[1] != "reconcile" && a[1] != "watch") {
			log.Fatal("broker enroll DEVICE | reconcile | watch")
		}
		for {
			must(reconcileBroker())
			if a[1] == "reconcile" {
				return
			}
			time.Sleep(time.Second)
		}
	case "migration":
		if len(a) != 2 || (a[1] != "status" && a[1] != "verify") {
			log.Fatal("migration status | verify")
		}
		must(schemaCheck(a[1]))
	case "upgrade", "rollback":
		if len(a) < 2 || a[1] != "--dry-run" {
			log.Fatal("--dry-run required")
		}
		rollbackTarget = a[2:]
		must(schemaCheck(a[0]))
	case "migrate":
		must(schemaCheck("migrate"))
		configureRuntime()
	case "server":
		must(schemaCheck("server"))
		d, _ := fs.Sub(files, "dashboard")
		http.Handle("/", http.FileServer(http.FS(d)))
		http.HandleFunc("/api/v1/", api)
		s := http.Server{Addr: "127.0.0.1:8080", ReadTimeout: 8 * time.Second, WriteTimeout: 45 * time.Second, IdleTimeout: 60 * time.Second}
		if os.Getenv("LAB_PORT") == "8082" {
			s.Addr = "127.0.0.1:8082"
		}
		if os.Getenv("CONTAINER") == "1" {
			s.Addr = ":8080"
		}
		s.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'; base-uri 'none'; object-src 'none'")
			w.Header().Set("Referrer-Policy", "no-referrer")
			http.DefaultServeMux.ServeHTTP(w, r)
		})
		if cert, key := os.Getenv("TLS_CERT_FILE"), os.Getenv("TLS_KEY_FILE"); cert != "" || key != "" {
			s.TLSConfig = &tls.Config{MinVersion: tls.VersionTLS12}
			must(s.ListenAndServeTLS(cert, key))
		}
		must(s.ListenAndServe())
	case "worker":
		must(schemaCheck("worker"))
		prepareDrains()
		go reconcileExpired()
		for k, p := range providers {
			providers[k] = p.guarded()
		}
		for shard := 0; shard < 4; shard++ {
			go inboxWorker(shard)
		}
		for i := 0; i < 4; i++ {
			go work()
		}
		select {}
	case "app", "device", "admin", "token":
		tx, e := db.Begin()
		must(e)
		defer tx.Rollback()
		var app, role string
		var uid any
		switch a[0] {
		case "app":
			if len(a) == 2 && a[1] == "list" {
				rows("select id,org,product,env from apps")
				return
			}
			if len(a) != 6 || a[1] != "create" {
				log.Fatal("app create ORG PRODUCT ENV TYPE,...")
			}
			for _, v := range append(a[2:5], strings.Split(a[5], ",")...) {
				if !valid.MatchString(v) {
					log.Fatal("invalid identifier")
				}
			}
			must(tx.QueryRow("insert into apps(org,product,env,allowed) values($1,$2,$3,$4) returning id", a[2], a[3], a[4], pq.Array(strings.Split(a[5], ","))).Scan(&app))
			role = "sender"
		case "admin":
			if len(a) != 2 {
				log.Fatal("admin APP")
			}
			app = a[1]
			role = "admin"
		case "token":
			if len(a) != 3 || a[1] != "rotate" {
				log.Fatal("token rotate DEVICE_UUID")
			}
			must(tx.QueryRow("update credentials set revoked=true where device=$1 and not revoked returning app,role,uid", a[2]).Scan(&app, &role, &uid))
		case "device":
			if len(a) == 3 && a[1] == "revoke" {
				_, e = tx.Exec("update credentials set revoked=true where device=$1 and role='device'", a[2])
				must(e)
				_, e = tx.Exec("insert into audit(app,action,entity,at) select app,'revoke',device,now() from credentials where device=$1 and role='device'", a[2])
				must(e)
				must(tx.Commit())
				return
			}
			if len(a) != 3 || !valid.MatchString(a[2]) {
				log.Fatal("device APP USER")
			}
			app = a[1]
			uid = a[2]
			role = "device"
			_, e = tx.Exec("insert into members(app,uid) values($1,$2) on conflict do nothing", app, uid)
			must(e)
		}
		key := secret()
		var id string
		must(tx.QueryRow("insert into credentials(digest,app,uid,role,expires) values($1,$2,$3,$4,now()+interval '30 days') returning device", hash(key), app, uid, role).Scan(&id))
		_, e = tx.Exec("insert into audit(app,action,entity) values($1,$2,$3)", app, a[0], id)
		must(e)
		must(tx.Commit())
		fmt.Println(app, id, key)
	case "replay":
		if len(a) != 3 {
			log.Fatal("replay EVENT_UUID CHANNEL")
		}
		_, e = db.Exec("with r as(update jobs set state='QUEUED',attempt=0,failures=0,due=now() from events where event=id and id=$1 and channel=$2 and state='FAILED' and expires>now() returning app,event) insert into audit(app,action,entity) select app,'replay',event from r", a[1], a[2])
		must(e)
	case "queue":
		rows("select channel,state,count(*) from jobs group by 1,2")
	case "delivery":
		if len(a) != 3 || a[1] != "inspect" {
			log.Fatal("delivery inspect UUID")
		}
		rows("select channel,state,attempt,reason from jobs where event=$1", a[2])
	case "purge":
		_, e = db.Exec("delete from api_usage where bucket<now()-interval '1 day'")
		must(e)
		if len(a) != 2 {
			log.Fatal("purge DAYS")
		}
		_, e = db.Exec("with removed as(delete from events where expires<now()-make_interval(days=>$1) and $1::int>=1 returning app) insert into audit(app,action) select distinct app,'purge' from removed", a[1])
		must(e)
	default:
		log.Fatal("unknown command")
	}
}
func rows(q string, args ...any) {
	r, e := db.Query("select row_to_json(x) from ("+q+") x", args...)
	must(e)
	defer r.Close()
	for r.Next() {
		var s string
		must(r.Scan(&s))
		fmt.Println(s)
	}
	must(r.Err())
}
