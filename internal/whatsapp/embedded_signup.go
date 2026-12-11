package whatsapp

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// SMB app data sync types for numbers that stay on the WhatsApp Business app (coexistence).
const (
	SyncTypeContacts = "smb_app_state_sync"
	SyncTypeHistory  = "history"
)

// PhoneNumber is a business phone number of a WhatsApp Business Account.
type PhoneNumber struct {
	ID                 string `json:"id"`
	DisplayPhoneNumber string `json:"display_phone_number"`
	VerifiedName       string `json:"verified_name"`
	IsOnBizApp         bool   `json:"is_on_biz_app"`
	PlatformType       string `json:"platform_type"`
}

// ExchangeCode trades the code returned by Embedded Signup for a business
// integration system user token. It must run server side as it uses the app secret.
func (c *Client) ExchangeCode(ctx context.Context, version, appID, appSecret, code string) (string, error) {
	if version == "" {
		version = DefaultAPIVersion
	}
	q := url.Values{}
	q.Set("client_id", appID)
	q.Set("client_secret", appSecret)
	q.Set("code", code)
	endpoint := fmt.Sprintf("%s/%s/oauth/access_token?%s", c.baseURL, version, q.Encode())

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return "", fmt.Errorf("building request: %w", err)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("calling meta api: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("reading meta response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", parseMetaError(resp.StatusCode, body)
	}
	var out struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return "", fmt.Errorf("decoding token response: %w", err)
	}
	if out.AccessToken == "" {
		return "", fmt.Errorf("no access token in meta response")
	}
	return out.AccessToken, nil
}

// ListPhoneNumbers returns the phone numbers of the account's WABA.
func (c *Client) ListPhoneNumbers(ctx context.Context, acc Account) ([]PhoneNumber, error) {
	endpoint := fmt.Sprintf("%s/%s/%s/phone_numbers?fields=id,display_phone_number,verified_name,is_on_biz_app,platform_type&limit=100",
		c.baseURL, acc.Version(), acc.WABAID)
	body, err := c.doRequest(ctx, http.MethodGet, endpoint, nil, acc)
	if err != nil {
		return nil, err
	}
	var out struct {
		Data []PhoneNumber `json:"data"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("decoding phone number list: %w", err)
	}
	return out.Data, nil
}

// GetPhoneNumber returns the details of the account's phone number.
func (c *Client) GetPhoneNumber(ctx context.Context, acc Account) (PhoneNumber, error) {
	endpoint := fmt.Sprintf("%s/%s/%s?fields=id,display_phone_number,verified_name,is_on_biz_app,platform_type",
		c.baseURL, acc.Version(), acc.PhoneNumberID)
	body, err := c.doRequest(ctx, http.MethodGet, endpoint, nil, acc)
	if err != nil {
		return PhoneNumber{}, err
	}
	var out PhoneNumber
	if err := json.Unmarshal(body, &out); err != nil {
		return PhoneNumber{}, fmt.Errorf("decoding phone number: %w", err)
	}
	return out, nil
}

// RequestSMBAppSync asks Meta to send the WhatsApp Business app contacts or
// chat history of a coexistence number as webhooks. Meta accepts each sync
// type only once, within 24 hours of onboarding.
func (c *Client) RequestSMBAppSync(ctx context.Context, acc Account, syncType string) (string, error) {
	endpoint := fmt.Sprintf("%s/%s/%s/smb_app_data", c.baseURL, acc.Version(), acc.PhoneNumberID)
	payload := map[string]string{
		"messaging_product": "whatsapp",
		"sync_type":         syncType,
	}
	body, err := c.doRequest(ctx, http.MethodPost, endpoint, payload, acc)
	if err != nil {
		return "", err
	}
	var out struct {
		RequestID string `json:"request_id"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return "", fmt.Errorf("decoding sync response: %w", err)
	}
	return out.RequestID, nil
}
