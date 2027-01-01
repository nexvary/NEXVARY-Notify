package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
)

const sample = "NEXVARY_NOTIFY_ENABLED=false\nNEXVARY_NOTIFY_URL=http://127.0.0.1:8080\nNEXVARY_NOTIFY_APP_ID=\nNEXVARY_NOTIFY_ENVIRONMENT=development\n"

func local(a []string) bool {
	switch a[0] {
	case "template":
		if len(a) != 3 || a[1] != "validate" {
			log.Fatal("template validate FILE")
		}
		must(validateTemplate(a[2]))
	case "init", "integrate", "integration":
		f := flag.NewFlagSet("integrate", flag.ExitOnError)
		framework := f.String("framework", "", "project")
		apply := f.Bool("apply", false, "write")
		undo := f.Bool("undo", false, "remove unchanged sample")
		dry := f.Bool("dry-run", false, "preview")
		f.Parse(a[1:])
		if *framework == "" {
			for _, p := range [][2]string{{"artisan", "laravel"}, {"settings.gradle.kts", "android"}, {"package.json", "react"}} {
				if _, e := os.Stat(p[0]); e == nil {
					*framework = p[1]
					break
				}
			}
		}
		sdk := map[string]string{"laravel": "php", "android": "kotlin", "react": "typescript (user only)", "": "python"}[*framework]
		if sdk == "" {
			log.Fatal("unsupported framework")
		}
		name := "notify.env.example"
		fmt.Println(name, "sdk/"+sdk, "1.0.0")
		fmt.Print(sample)
		if *dry || !*apply {
			return true
		}
		if *undo {
			b, e := os.ReadFile(name)
			must(e)
			if string(b) != sample {
				log.Fatal("modified file")
			}
			must(os.Remove(name))
			return true
		}
		file, e := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		must(e)
		_, e = file.WriteString(sample)
		must(e)
		must(file.Close())
	case "doctor", "test":
		base := os.Getenv("NEXVARY_NOTIFY_URL")
		if base == "" {
			base = "http://127.0.0.1:8080"
		}
		method, path, body := "GET", "ready", ""
		if a[0] == "test" {
			if len(a) != 4 {
				log.Fatal("test EVENT USER RESOURCE")
			}
			method = "POST"
			path = "events"
			b, _ := json.Marshal(M{"event_id": secret(), "type": a[1], "recipient": M{"user_id": a[2]}, "resource_id": a[3]})
			body = string(b)
		}
		req, e := http.NewRequest(method, base+"/api/v1/"+path, strings.NewReader(body))
		must(e)
		if req.URL.Scheme != "https" && req.URL.Hostname() != "127.0.0.1" {
			log.Fatal("TLS required")
		}
		req.Header.Set("Authorization", "Bearer "+os.Getenv("NEXVARY_NOTIFY_TOKEN"))
		r, e := client.Do(req)
		must(e)
		defer r.Body.Close()
		io.Copy(os.Stdout, io.LimitReader(r.Body, 4096))
		if r.StatusCode >= 300 {
			os.Exit(1)
		}
	default:
		return false
	}
	return true
}
