package iam

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAccountAndOAuthClient(t *testing.T) {
	const userID = "44444444-4444-4444-8444-444444444444"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Client-ID") == "" && !strings.Contains(r.URL.Path, "/oauth/token") && r.URL.Path != "/api/v1/login" {
			t.Errorf("missing client header on %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/api/v1/login":
			body, _ := io.ReadAll(r.Body)
			if !strings.Contains(string(body), `"code":"123456"`) {
				t.Errorf("login body %s", body)
			}
			_, _ = w.Write([]byte(`{"access_token":"a","refresh_token":"r","token_type":"Bearer","expires_in":180}`))
		case strings.HasSuffix(r.URL.Path, "/credentials/state"):
			_, _ = w.Write([]byte(`{"password":true,"totp":"active"}`))
		case strings.HasSuffix(r.URL.Path, "/totp/start"):
			_, _ = w.Write([]byte(`{"secret":"ABC","otpauth":"otpauth://totp/IAM"}`))
		case r.URL.Path == "/api/v1/oauth/token":
			_, _ = w.Write([]byte(`{"access_token":"oa","refresh_token":"or","token_type":"Bearer","expires_in":180}`))
		default:
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"username":"ada","profile":{},"status":"ok","password":true,"totp":"off"}`))
		}
	}))
	defer srv.Close()

	c := &Client{Base: srv.URL, ProjectID: "11111111-1111-4111-8111-111111111111", OrgID: "22222222-2222-4222-8222-222222222222", RoleID: "33333333-3333-4333-8333-333333333333", ClientID: "app", ClientSecret: "secret"}
	ctx := context.Background()
	if _, err := c.LoginWith(ctx, "a@b.c", "pw", "123456"); err != nil {
		t.Fatal(err)
	}
	name := "ada"
	if _, err := c.UpdateAccount(ctx, userID, UpdateAccount{Username: &name, Profile: map[string]any{"city": "msk"}}); err != nil {
		t.Fatal(err)
	}
	if err := c.ChangePassword(ctx, userID, "old", "new"); err != nil {
		t.Fatal(err)
	}
	if err := c.SetFirstPassword(ctx, userID, "first"); err != nil {
		t.Fatal(err)
	}
	state, err := c.CredentialState(ctx, userID)
	if err != nil || !state.Password || state.TOTP != "active" {
		t.Fatalf("%+v %v", state, err)
	}
	setup, err := c.StartTOTP(ctx, userID, "pw")
	if err != nil || setup.Secret != "ABC" {
		t.Fatalf("%+v %v", setup, err)
	}
	if _, err := c.ConfirmTOTP(ctx, userID, "123456"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.DisableTOTP(ctx, userID, "123456"); err != nil {
		t.Fatal(err)
	}
	start, err := c.OAuthStartURL(OAuthStart{Provider: "fake", RedirectURI: "http://app.example/cb", State: "s"})
	if err != nil || !strings.Contains(start, "/api/v1/oauth/fake/start") || !strings.Contains(start, "client_id=app") {
		t.Fatal(start, err)
	}
	tok, err := c.ExchangeOAuthCode(ctx, "one-time")
	if err != nil || tok.AccessToken != "oa" {
		t.Fatal(tok, err)
	}
}
