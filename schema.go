package main

import (
	"database/sql"
	"errors"
	"fmt"
	"strconv"
)

const schemaVersion = 5
const engineVersion = 3

func migration(n int) string {
	b, err := files.ReadFile(fmt.Sprintf("migrations/%03d.sql", n))
	if err != nil {
		panic(err)
	}
	return string(b)
}

func checkCatalog(tx *sql.Tx) error {
	var ok bool
	err := tx.QueryRow(`select count(*)=2 and count(*) filter(where tgenabled='O' and
 ((tgname='job_insert_trace' and tgtype=4 and tgfoid='public.job_insert_history()'::regprocedure) or
 (tgname='job_update_trace' and tgtype=16 and tgfoid='public.job_update_history()'::regprocedure)))=2
 from pg_trigger where tgrelid='public.jobs'::regclass and not tgisinternal`).Scan(&ok)
	if err != nil {
		return err
	}
	if !ok {
		return errors.New("unsafe job trigger set")
	}
	return nil
}
func schemaCheck(mode string) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.Exec("set local search_path=public,pg_catalog; set local lock_timeout='8s'"); err != nil {
		return err
	}
	lock := "pg_advisory_xact_lock_shared"
	if mode == "migrate" {
		lock = "pg_advisory_xact_lock"
	}
	if _, err = tx.Exec("select " + lock + "(9102,1)"); err != nil {
		return err
	}
	var registered, legacy, owner bool
	err = tx.QueryRow(`select to_regclass('public.schema_registry') is not null,to_regclass('public.jobs') is not null,has_schema_privilege(current_user,'public','CREATE')`).Scan(&registered, &legacy, &owner)
	if err != nil {
		return err
	}
	if !registered {
		if mode == "upgrade" || mode == "status" {
			fmt.Println("unregistered schema, legacy jobs:", legacy, "migration privilege:", owner)
			if mode == "upgrade" && !owner {
				return errors.New("migration privilege required")
			}
			return nil
		}
		if mode != "migrate" || !owner {
			return errors.New("migration required with dedicated schema owner")
		}
		for n := 1; n <= schemaVersion; n++ {
			if _, err = tx.Exec(migration(n)); err != nil {
				return fmt.Errorf("migration %d: %w", n, err)
			}
		}
		for n := 1; n <= schemaVersion; n++ {
			if _, err = tx.Exec("insert into schema_history(version,checksum,adopted) values($1,$2,$3)", n, hash(migration(n)), legacy && n < 5); err != nil {
				return err
			}
		}
		if _, err = tx.Exec("insert into schema_registry(version,min_server,min_worker) values($1,$2,$2)", schemaVersion, engineVersion); err != nil {
			return err
		}
	}
	var v, server, worker, total int
	if err = tx.QueryRow("select version,min_server,min_worker,(select count(*) from schema_history) from schema_registry").Scan(&v, &server, &worker, &total); err != nil {
		return err
	}
	if mode == "status" {
		fmt.Println("schema", v, "history", total, "min server", server, "min worker", worker)
	}
	if v != schemaVersion || total != v || server > engineVersion || worker > engineVersion {
		return errors.New("incompatible schema or runtime")
	}
	if mode == "migrate" && !owner {
		return errors.New("runtime role cannot migrate")
	}
	for i := 1; i <= v; i++ {
		var stored string
		if err = tx.QueryRow("select checksum from schema_history where version=$1", i).Scan(&stored); err != nil {
			return err
		}
		if stored != hash(migration(i)) {
			return fmt.Errorf("migration %d checksum mismatch", i)
		}
	}
	if err = checkCatalog(tx); err != nil {
		return err
	}
	if mode == "rollback" {
		if len(rollbackTarget) != 1 {
			return errors.New("supply target engine generation after --dry-run")
		}
		n, e := strconv.Atoi(rollbackTarget[0])
		if e != nil || n < server || n < worker || n > engineVersion {
			return errors.New("unqualified rollback target")
		}
	}
	if mode == "upgrade" || mode == "rollback" || mode == "verify" {
		fmt.Println("verified schema", v)
	}
	return tx.Commit()
}

var rollbackTarget []string
