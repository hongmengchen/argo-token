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
)

// Report only timing and a fixed status code. No paths, identities, tokens or server messages.
type credentialAlert struct {
	ExpiresAt int64  `json:"expiresAt,omitempty"`
	IssuedAt  int64  `json:"issuedAt,omitempty"`
	Problem   string `json:"problem,omitempty"`
}

func printCredentialAlert() {
	ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
	defer cancel()
	_ = json.NewEncoder(os.Stdout).Encode(argoAlert(ctx, http.DefaultTransport))
}

func argoAlert(ctx context.Context, transport http.RoundTripper) (result credentialAlert) {
	cfg, _, ok, err := readConfig()
	if err != nil {
		return credentialAlert{Problem: "unreadable"}
	}
	if !ok {
		return result
	}
	if !filepath.IsAbs(cfg.TokenFile) {
		return credentialAlert{Problem: "unreadable"}
	}
	token, err := readToken(cfg.TokenFile)
	if errors.Is(err, os.ErrNotExist) {
		return result
	} // explicit logout
	if err != nil {
		return credentialAlert{Problem: "unreadable"}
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
				return result
			}
		}
	}
	u, err := url.Parse(cfg.Server)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		result.Problem = "offline"
		return result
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
	return result
}
