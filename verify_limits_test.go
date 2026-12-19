package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestSlowVersionDoesNotBlockIdentity(t *testing.T) {
	stopped := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/version" {
			<-r.Context().Done()
			close(stopped)
			return
		}
		fmt.Fprint(w, "{\"loggedIn\":true,\"user\":\"fixture\"}")
	}))
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	id, err := verify(ctx, srv.URL, "fixture")
	if err != nil || id.User != "fixture" || id.ServerVersion != "" || ctx.Err() != nil {
		t.Fatalf("unexpected result %v %v", id, err)
	}
	select {
	case <-stopped:
	case <-ctx.Done():
		t.Fatal("version request not cancelled")
	}
}

func TestVerifyRejectsProxyAndTruncation(t *testing.T) {
	for _, mode := range []string{"redirect", "html", "oversize"} {
		t.Run(mode, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/login" {
					t.Error("followed redirect")
					return
				}
				if r.URL.Path == "/api/v1/session/userinfo" {
					if mode == "redirect" {
						http.Redirect(w, r, "/login", 302)
						return
					}
					fmt.Fprint(w, "{\"loggedIn\":false}")
					return
				}
				if mode == "html" {
					fmt.Fprint(w, "<html>login</html>")
					return
				}
				fmt.Fprint(w, "{}"+strings.Repeat(" ", 1<<20))
			}))
			defer srv.Close()
			if _, err := verify(context.Background(), srv.URL, "fixture"); err == nil {
				t.Fatal("unexpected authentication success")
			}
		})
	}
}
