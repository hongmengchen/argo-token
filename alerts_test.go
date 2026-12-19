package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestArgoAlertReadOnly(t *testing.T) {
	setTestHome(t)
	ctx := context.Background()
	if got := argoAlert(ctx, nil); got != (credentialAlert{}) {
		t.Fatal(got)
	}
	var calls atomic.Int32
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Header.Get("Authorization") == "" || r.Method != "GET" {
			t.Error("missing bearer")
		}
		switch r.URL.Path {
		case "/ok/api/v1/session/userinfo":
			fmt.Fprint(w, `{"loggedIn":true,"user":"private-user"}`)
		case "/redirect/api/v1/session/userinfo":
			http.Redirect(w, r, "/ok/api/v1/session/userinfo", 302)
		case "/bad/api/v1/session/userinfo":
			http.Error(w, "private-token", 401)
		case "/denied/api/v1/session/userinfo":
			http.Error(w, "private", 403)
		case "/down/api/v1/session/userinfo":
			http.Error(w, "offline", 503)
		default:
			t.Error("unexpected endpoint")
			w.WriteHeader(500)
		}
	}))
	defer srv.Close()
	cfg := defaultConfig()
	env, _ := envPath()
	if err := saveToken(cfg.TokenFile, "private-token"); err != nil {
		t.Fatal(err)
	}
	for endpoint, want := range map[string]string{"ok": "", "redirect": "offline", "bad": "invalid", "denied": "denied", "down": "offline"} {
		cfg.Server = srv.URL + "/" + endpoint
		if _, err := saveConfig(cfg); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(env, []byte("unchanged"), 0600); err != nil {
			t.Fatal(err)
		}
		got := argoAlert(ctx, srv.Client().Transport)
		status := map[string]hdStatus{"ok": hdOK, "redirect": hdUnknown, "bad": hdInvalid, "denied": hdUnknown, "down": hdUnknown}[endpoint]
		if gotStatus := probeArgoStatus(ctx, srv.Client().Transport); gotStatus != status {
			t.Fatalf("%s: %s", endpoint, gotStatus)
		}
		b, _ := json.Marshal(got)
		if got.Problem != want || strings.Contains(string(b), "private") {
			t.Fatal(endpoint, got)
		}
		if b, _ := os.ReadFile(env); string(b) != "unchanged" {
			t.Fatal("modified env")
		}
	}
	if calls.Load() != 10 {
		t.Fatal("followed redirect or probed extra endpoint")
	}
	for _, delta := range []int64{-5, 300} {
		exp := time.Now().Unix() + delta
		token := "a." + base64.RawURLEncoding.EncodeToString([]byte(fmt.Sprintf(`{"exp":%d,"iat":1}`, exp))) + ".b"
		if err := saveToken(cfg.TokenFile, token); err != nil {
			t.Fatal(err)
		}
		cfg.Server = srv.URL + "/ok"
		if _, err := saveConfig(cfg); err != nil {
			t.Fatal(err)
		}
		want := hdExpiring
		if delta < 0 {
			want = hdInvalid
		}
		if status := probeArgoStatus(ctx, srv.Client().Transport); status != want {
			t.Fatal(status)
		}
		got := argoAlert(ctx, srv.Client().Transport)
		if got.ExpiresAt != exp || got.IssuedAt != 1 {
			t.Fatal(got)
		}
	}
	if calls.Load() != 12 {
		t.Fatal("expired credential sent")
	}
	if err := os.Remove(cfg.TokenFile); err != nil {
		t.Fatal(err)
	}
	if got := argoAlert(ctx, nil); got != (credentialAlert{}) {
		t.Fatal("logout", got)
	}
	if hdCheck() != hdUnknown {
		t.Fatal("logout must be unknown")
	}
}
