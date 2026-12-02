package iam

import (
	"context"
	"net/url"
	"strings"
)

// UpdateAccount writes username and/or a profile merge for a user in this project.
func (c *Client) UpdateAccount(ctx context.Context, userID string, in UpdateAccount) (Account, error) {
	if c == nil {
		return Account{}, ErrNotConfigured
	}
	body := map[string]any{}
	if in.Username != nil {
		body["username"] = *in.Username
	}
	if in.Profile != nil {
		body["profile"] = in.Profile
	}
	var out Account
	err := c.post(ctx, "/api/v1/users/"+url.PathEscape(strings.TrimSpace(userID))+"/account", body, true, &out)
	return out, err
}

// ChangePassword replaces every password after current matches.
func (c *Client) ChangePassword(ctx context.Context, userID, current, next string) error {
	if c == nil {
		return ErrNotConfigured
	}
	return c.post(ctx, "/api/v1/users/"+url.PathEscape(strings.TrimSpace(userID))+"/password", map[string]string{
		"current_password": current,
		"password":         next,
	}, true, nil)
}

// SetFirstPassword stores a password when the person has none.
func (c *Client) SetFirstPassword(ctx context.Context, userID, password string) error {
	if c == nil {
		return ErrNotConfigured
	}
	return c.post(ctx, "/api/v1/users/"+url.PathEscape(strings.TrimSpace(userID))+"/password/first", map[string]string{
		"password": password,
	}, true, nil)
}

// CredentialState reads whether a password exists and the TOTP stage, without secrets.
func (c *Client) CredentialState(ctx context.Context, userID string) (CredentialState, error) {
	if c == nil {
		return CredentialState{}, ErrNotConfigured
	}
	var out CredentialState
	err := c.get(ctx, "/api/v1/users/"+url.PathEscape(strings.TrimSpace(userID))+"/credentials/state", nil, true, &out)
	return out, err
}

// StartTOTP begins enrollment. The secret is returned once.
func (c *Client) StartTOTP(ctx context.Context, userID, currentPassword string) (TOTPSetup, error) {
	if c == nil {
		return TOTPSetup{}, ErrNotConfigured
	}
	var out TOTPSetup
	err := c.post(ctx, "/api/v1/users/"+url.PathEscape(strings.TrimSpace(userID))+"/totp/start", map[string]string{
		"current_password": currentPassword,
	}, true, &out)
	return out, err
}

// ConfirmTOTP activates the pending secret with a 6-digit code.
func (c *Client) ConfirmTOTP(ctx context.Context, userID, code string) (CredentialState, error) {
	return c.postCode(ctx, userID, "confirm", code)
}

// DisableTOTP removes the active secret after a valid code.
func (c *Client) DisableTOTP(ctx context.Context, userID, code string) (CredentialState, error) {
	return c.postCode(ctx, userID, "disable", code)
}

func (c *Client) postCode(ctx context.Context, userID, action, code string) (CredentialState, error) {
	if c == nil {
		return CredentialState{}, ErrNotConfigured
	}
	var out CredentialState
	err := c.post(ctx, "/api/v1/users/"+url.PathEscape(strings.TrimSpace(userID))+"/totp/"+action, map[string]string{
		"code": code,
	}, true, &out)
	return out, err
}

// OAuthStartURL is the browser address for GET /api/v1/oauth/{provider}/start.
func (c *Client) OAuthStartURL(in OAuthStart) (string, error) {
	if c == nil {
		return "", ErrNotConfigured
	}
	base, err := c.baseURL()
	if err != nil {
		return "", err
	}
	orgID := strings.TrimSpace(in.OrgID)
	if orgID == "" {
		orgID = c.OrgID
	}
	roleID := strings.TrimSpace(in.RoleID)
	if roleID == "" {
		roleID = c.RoleID
	}
	q := url.Values{}
	q.Set("project_id", c.ProjectID)
	q.Set("client_id", c.ClientID)
	q.Set("redirect_uri", in.RedirectURI)
	q.Set("state", in.State)
	q.Set("org_id", orgID)
	q.Set("role_id", roleID)
	return base + "/api/v1/oauth/" + url.PathEscape(strings.TrimSpace(in.Provider)) + "/start?" + q.Encode(), nil
}

// ExchangeOAuthCode turns the one-time code into the same token pair as Login.
func (c *Client) ExchangeOAuthCode(ctx context.Context, code string) (Tokens, error) {
	if c == nil {
		return Tokens{}, ErrNotConfigured
	}
	var tokens Tokens
	err := c.post(ctx, "/api/v1/oauth/token", map[string]string{
		"project_id":    c.ProjectID,
		"client_id":     c.ClientID,
		"client_secret": c.ClientSecret,
		"code":          code,
	}, false, &tokens)
	return tokens, err
}
