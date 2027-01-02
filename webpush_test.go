package main

import (
	"bytes"
	"crypto/ecdh"
	"crypto/rand"
	"encoding/base64"
	push "github.com/SherClockHolmes/webpush-go"
	"io"
	"net/http"
	"strings"
	"testing"
)

type capture func(*http.Request) (*http.Response, error)

func (f capture) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestWebPush(t *testing.T) {
	var lab PushLab
	lab.Private, lab.Public, _ = push.GenerateVAPIDKeys()
	k, e := ecdh.P256().GenerateKey(rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	lab.Keys.P256dh = base64.RawURLEncoding.EncodeToString(k.PublicKey().Bytes())
	lab.Keys.Auth = base64.RawURLEncoding.EncodeToString([]byte(secret()[:16]))
	c := &http.Client{Transport: capture(func(r *http.Request) (*http.Response, error) {
		b, _ := io.ReadAll(r.Body)
		if len(b) < 100 || bytes.Contains(b, []byte("New notification")) || r.Header.Get("Content-Encoding") != "aes128gcm" || !strings.HasPrefix(r.Header.Get("Authorization"), "vapid ") {
			t.Error("invalid push envelope")
		}
		return &http.Response{StatusCode: 201, Body: http.NoBody}, nil
	})}
	if !webNotice(lab, c) {
		t.Fatal("push rejected")
	}
}
