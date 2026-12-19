package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/hongmengchen/harness-core/terminal"
)

// Report only timing and a fixed status code. No paths, identities, tokens or server messages.
type credentialAlert = terminal.CredentialAlert

func printCredentialAlert() {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	_ = json.NewEncoder(os.Stdout).Encode(argoAlert(ctx, http.DefaultTransport))
}

func argoAlert(ctx context.Context, transport http.RoundTripper) credentialAlert {
	result, _ := probeArgo(ctx, transport)
	return result
}

func hdCheck() hdStatus {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	return probeArgoStatus(ctx, http.DefaultTransport)
}

func probeArgoStatus(ctx context.Context, transport http.RoundTripper) hdStatus {
	alert, checked := probeArgo(ctx, transport)
	switch {
	case alert.Problem == "invalid":
		return hdInvalid
	case alert.Problem != "":
		return hdUnknown
	case alert.ExpiresAt > 0 && alert.ExpiresAt <= time.Now().Unix():
		return hdInvalid
	case !checked:
		return hdUnknown
	case alert.ExpiresAt > 0 && time.Until(time.Unix(alert.ExpiresAt, 0)) <= 24*time.Hour:
		return hdExpiring
	default:
		return hdOK
	}
}

func probeArgo(ctx context.Context, transport http.RoundTripper) (result credentialAlert, checked bool) {
	cfg, path, ok, err := readConfig()
	if err != nil {
		return credentialAlert{Problem: "unreadable"}, false
	}
	if !ok {
		return result, false
	}
	if _, err := os.Lstat(path + ".lock"); !os.IsNotExist(err) {
		return credentialAlert{Problem: "unreadable"}, false
	}
	if !filepath.IsAbs(cfg.TokenFile) {
		return credentialAlert{Problem: "unreadable"}, false
	}
	token, err := readToken(cfg.TokenFile)
	if errors.Is(err, os.ErrNotExist) {
		return result, false
	} // explicit logout
	if err != nil {
		return credentialAlert{Problem: "unreadable"}, false
	}
	// Do not probe a new token against the previous server during replacement.
	latest, _, exists, err := readConfig()
	if err != nil || !exists || *latest != *cfg {
		return credentialAlert{Problem: "unreadable"}, false
	}
	if _, err := os.Lstat(path + ".lock"); !os.IsNotExist(err) {
		return credentialAlert{Problem: "unreadable"}, false
	}
	// Claims provide a deadline hint only. They cannot establish identity.
	parts := strings.Split(token, ".")
	if len(parts) == 3 {
		payload, _ := base64.RawURLEncoding.DecodeString(strings.TrimRight(parts[1], "="))
		var claims struct {
			Exp int64
			Iat int64
		}
		if json.Unmarshal(payload, &claims) == nil && claims.Exp > 0 {
			result.ExpiresAt, result.IssuedAt = claims.Exp, claims.Iat
			if claims.Exp <= time.Now().Unix() {
				return result, false
			}
		}
	}
	u, err := url.Parse(cfg.Server)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		result.Problem = "offline"
		return result, false
	}
	client := &http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	_, err = verifyIdentity(ctx, client, cfg.Server, token)
	switch {
	case errors.Is(err, errForbidden):
		result.Problem = "denied"
	case errors.Is(err, ErrAuth):
		result.Problem = "invalid"
	case err != nil:
		result.Problem = "offline"
	}
	return result, err == nil
}
