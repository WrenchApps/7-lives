package clients

import (
	"context"
	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
	"net/http"
	"net/url"
	"seven/identity/internal/domain"
	"strings"
	"time"
)

type Keycloak struct {
	config    oauth2.Config
	verifier  *oidc.IDTokenVerifier
	LogoutURL string
}

func NewKeycloak(issuer, internal, portal string) *Keycloak {
	const client = "seven-web"
	const path = "/protocol/openid-connect/"
	ctx := oidc.ClientContext(context.Background(), &http.Client{Timeout: 8 * time.Second})
	keys := oidc.NewRemoteKeySet(ctx, internal+path+"certs")
	return &Keycloak{
		config: oauth2.Config{ClientID: client, RedirectURL: portal + "/auth/callback", Scopes: []string{"openid", "email"},
			Endpoint: oauth2.Endpoint{AuthURL: issuer + path + "auth", TokenURL: internal + path + "token", AuthStyle: oauth2.AuthStyleInParams}},
		verifier:  oidc.NewVerifier(issuer, keys, &oidc.Config{ClientID: client, SupportedSigningAlgs: []string{oidc.RS256}}),
		LogoutURL: issuer + path + "logout?client_id=" + client + "&post_logout_redirect_uri=" + url.QueryEscape(portal+"/"),
	}
}

func (k *Keycloak) URL(a domain.Authorization, signup bool) string {
	cfg := k.config
	if signup {
		cfg.Endpoint.AuthURL = strings.TrimSuffix(cfg.Endpoint.AuthURL, "auth") + "registrations"
	}
	return cfg.AuthCodeURL(a.State, oauth2.S256ChallengeOption(a.Verifier), oidc.Nonce(a.Nonce), oauth2.SetAuthURLParam("response_mode", "fragment"))
}

func (k *Keycloak) Exchange(ctx context.Context, a domain.Authorization, code string) (domain.Identity, error) {
	var empty domain.Identity
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	tok, err := k.config.Exchange(ctx, code, oauth2.VerifierOption(a.Verifier))
	if err != nil {
		return empty, domain.Unauthorized
	}
	raw, _ := tok.Extra("id_token").(string)
	id, err := k.verifier.Verify(ctx, raw)
	if err != nil || id.Subject == "" || id.Nonce != a.Nonce {
		return empty, domain.Unauthorized
	}
	var claims struct {
		Email    string `json:"email"`
		Verified bool   `json:"email_verified"`
	}
	if err = id.Claims(&claims); err != nil || !claims.Verified {
		return empty, domain.Unauthorized
	}
	email, err := domain.Email(claims.Email)
	if err != nil {
		return empty, domain.Invalid
	}
	return domain.Identity{Issuer: id.Issuer, Subject: id.Subject, Email: email}, nil
}
