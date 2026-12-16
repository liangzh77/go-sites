package collegehub

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const (
	DefaultHubURL = "http://127.0.0.1:9060"
)

// Client talks to college-hub's loopback /internal/v1/* RPC API.
type Client struct {
	BaseURL       string
	InternalToken string
	AppID         string
	CookieOpts    CookieOptions
	HTTPClient    *http.Client
}

// ClientFromEnv creates a Client configured from COLLEGE_HUB_URL / COLLEGE_INTERNAL_TOKEN.
func ClientFromEnv(appID string, production bool) *Client {
	baseURL := strings.TrimRight(strings.TrimSpace(os.Getenv("COLLEGE_HUB_URL")), "/")
	if baseURL == "" {
		baseURL = DefaultHubURL
	}
	token := strings.TrimSpace(os.Getenv("COLLEGE_INTERNAL_TOKEN"))
	return &Client{
		BaseURL:       baseURL,
		InternalToken: token,
		AppID:         appID,
		CookieOpts:    CookieOptionsFromEnv(production),
		HTTPClient:    &http.Client{Timeout: 10 * time.Second},
	}
}

func (c *Client) httpClient() *http.Client {
	if c != nil && c.HTTPClient != nil {
		return c.HTTPClient
	}
	return &http.Client{Timeout: 10 * time.Second}
}

func (c *Client) postJSON(ctx context.Context, path string, reqBody any, respOut any, retries int) error {
	if c == nil || strings.TrimSpace(c.BaseURL) == "" {
		return ErrHubUnavailable
	}
	raw, err := json.Marshal(reqBody)
	if err != nil {
		return err
	}
	endpoint := strings.TrimRight(c.BaseURL, "/") + path
	var lastErr error
	for attempt := 0; attempt <= retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Duration(attempt) * 120 * time.Millisecond):
			}
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(raw))
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "application/json")
		if c.InternalToken != "" {
			req.Header.Set("Authorization", "Bearer "+c.InternalToken)
		}
		resp, err := c.httpClient().Do(req)
		if err != nil {
			lastErr = fmt.Errorf("%w: %v", ErrHubUnavailable, err)
			continue
		}
		bodyBytes, readErr := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
		_ = resp.Body.Close()
		if readErr != nil {
			lastErr = fmt.Errorf("%w: %v", ErrHubUnavailable, readErr)
			continue
		}
		if resp.StatusCode >= 500 && attempt < retries {
			lastErr = fmt.Errorf("%w: status %d", ErrHubUnavailable, resp.StatusCode)
			continue
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			apiErr := &APIError{HTTPStatus: resp.StatusCode}
			if json.Unmarshal(bodyBytes, apiErr) != nil || (apiErr.Code == "" && apiErr.Message == "") {
				apiErr.Code = ErrCodeHubUnavailable
				apiErr.Message = strings.TrimSpace(string(bodyBytes))
				if apiErr.Message == "" {
					apiErr.Message = http.StatusText(resp.StatusCode)
				}
			}
			return apiErr
		}
		if respOut != nil && len(bodyBytes) > 0 {
			if err := json.Unmarshal(bodyBytes, respOut); err != nil {
				return err
			}
		}
		return nil
	}
	if lastErr != nil {
		return lastErr
	}
	return ErrHubUnavailable
}

// ResolveActor resolves the current user & balance from the incoming browser HTTP request.
func (c *Client) ResolveActor(ctx context.Context, r *http.Request) (*Actor, error) {
	req := ResolveActorRequest{
		SessionToken: ExtractSessionToken(r),
		DeviceToken:  ExtractDeviceToken(r),
		FPHash:       ExtractFPHash(r),
		HWHash:       ExtractHWHash(r),
		IP:           ClientIP(r),
		UserAgent:    r.UserAgent(),
		AppID:        c.AppID,
	}
	var out Actor
	if err := c.postJSON(ctx, "/internal/v1/actor/resolve", req, &out, 1); err != nil {
		return nil, err
	}
	return &out, nil
}

// SendCode sends a 6-digit email verification code via college-hub.
func (c *Client) SendCode(ctx context.Context, r *http.Request, email string) (*SendCodeResponse, error) {
	req := SendCodeRequest{
		Email:       strings.TrimSpace(email),
		Purpose:     "login",
		DeviceToken: ExtractDeviceToken(r),
		FPHash:      ExtractFPHash(r),
		IP:          ClientIP(r),
		UserAgent:   r.UserAgent(),
	}
	var out SendCodeResponse
	if err := c.postJSON(ctx, "/internal/v1/auth/send-code", req, &out, 0); err != nil {
		return nil, err
	}
	return &out, nil
}

// VerifyCode verifies an OTP inside a workbench. Existing active users log in immediately;
// new or deactivated emails receive a short-lived ticket and redirect URL to /college/.
func (c *Client) VerifyCode(ctx context.Context, r *http.Request, email, code, returnTo string) (*VerifyCodeResponse, error) {
	req := VerifyCodeRequest{
		Email:       strings.TrimSpace(email),
		Code:        strings.TrimSpace(code),
		DeviceToken: ExtractDeviceToken(r),
		FPHash:      ExtractFPHash(r),
		HWHash:      ExtractHWHash(r),
		IP:          ClientIP(r),
		UserAgent:   r.UserAgent(),
		ReturnTo:    SanitizeReturnTo(returnTo),
		AppID:       c.AppID,
	}
	var out VerifyCodeResponse
	if err := c.postJSON(ctx, "/internal/v1/auth/verify-code", req, &out, 0); err != nil {
		return nil, err
	}
	return &out, nil
}

// Logout revokes the current session in college-hub.
func (c *Client) Logout(ctx context.Context, r *http.Request) error {
	tok := ExtractSessionToken(r)
	if tok == "" {
		return nil
	}
	return c.postJSON(ctx, "/internal/v1/auth/logout", LogoutRequest{SessionToken: tok}, nil, 1)
}

func (c *Client) GuestRadar(ctx context.Context, req GuestRadarRequest) (*GuestRadarResult, error) {
	var out GuestRadarResult
	if err := c.postJSON(ctx, "/internal/v1/trial/radar", req, &out, 1); err != nil {
		return nil, err
	}
	return &out, nil
}

// Reserve atomically freezes credits for (AppID, TaskID). Idempotent on retry.
func (c *Client) Reserve(ctx context.Context, req ReserveRequest) (*ReserveResponse, error) {
	if req.AppID == "" {
		req.AppID = c.AppID
	}
	var out ReserveResponse
	if err := c.postJSON(ctx, "/internal/v1/credits/reserve", req, &out, 2); err != nil {
		return nil, err
	}
	return &out, nil
}

// Settle converts a task's reserved credits into consumed credits. Idempotent on retry.
func (c *Client) Settle(ctx context.Context, taskID, note string) (*SettleResponse, error) {
	var out SettleResponse
	err := c.postJSON(ctx, "/internal/v1/credits/settle", SettleRequest{
		AppID:  c.AppID,
		TaskID: taskID,
		Note:   note,
	}, &out, 2)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Release refunds a task's reserved credits (issuing a 7-day compensate grant if an
// original monthly grant expired while the task was running). Idempotent on retry.
func (c *Client) Release(ctx context.Context, taskID, reason string) (*ReleaseResponse, error) {
	var out ReleaseResponse
	err := c.postJSON(ctx, "/internal/v1/credits/release", ReleaseRequest{
		AppID:  c.AppID,
		TaskID: taskID,
		Reason: reason,
	}, &out, 2)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// ScreenPrompt checks user instructions before an AI generation task is queued.
func (c *Client) ScreenPrompt(ctx context.Context, prompt string) error {
	return c.postJSON(ctx, "/internal/v1/safety/screen-prompt", map[string]string{"prompt": prompt}, nil, 0)
}

// ApplyActorCookies ensures college_did is persisted in the browser.
func (c *Client) ApplyActorCookies(w http.ResponseWriter, r *http.Request, actor *Actor) {
	if w == nil || actor == nil || actor.DeviceToken == "" {
		return
	}
	if cur := ExtractDeviceToken(r); cur != actor.DeviceToken {
		SetDeviceCookies(w, actor.DeviceToken, c.CookieOpts)
	}
}

// ApplyLoginCookies writes both college_sess and college_did cookies across suite paths.
func (c *Client) ApplyLoginCookies(w http.ResponseWriter, sessionToken, deviceToken string) {
	if sessionToken != "" {
		SetSessionCookies(w, sessionToken, c.CookieOpts)
	}
	if deviceToken != "" {
		SetDeviceCookies(w, deviceToken, c.CookieOpts)
	}
}

// ClearLoginCookies removes college_sess across all suite paths.
func (c *Client) ClearLoginCookies(w http.ResponseWriter) {
	SetSessionCookies(w, "", c.CookieOpts)
}

// IsAPIErrorCode checks whether err is an *APIError matching code.
func IsAPIErrorCode(err error, code string) (*APIError, bool) {
	var apiErr *APIError
	if errors.As(err, &apiErr) && apiErr.Code == code {
		return apiErr, true
	}
	return nil, false
}
