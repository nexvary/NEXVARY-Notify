package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
)

type Translation struct {
	Ar string `json:"ar"`
	En string `json:"en"`
}

var catalog = map[string]Translation{
	"notice":              {"إشعار جديد", "New notification"},
	"balance_low":         {"الرصيد منخفض", "Low balance"},
	"mail_received":       {"وصلت رسالة جديدة", "New mail"},
	"recording_completed": {"اكتمل التسجيل", "Recording completed"},
}

func templateOK(k string) bool { _, ok := catalog[k]; return k == "" || ok }
func validateTemplate(path string) error {
	b, e := os.ReadFile(path)
	if e != nil {
		return e
	}
	var v struct {
		Version  int
		Template string
		Locale   string
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if d.Decode(&v) != nil || d.Decode(new(any)) != io.EOF || v.Version != 1 || v.Template == "" || !templateOK(v.Template) || v.Locale != "ar" && v.Locale != "en" {
		return errors.New("unsupported template descriptor")
	}
	t := catalog[v.Template]
	if v.Locale == "ar" {
		fmt.Println(t.Ar)
	} else {
		fmt.Println(t.En)
	}
	return nil
}
