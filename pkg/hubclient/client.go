package hubclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"remotehub/pkg/model"
)

type APIStatusError struct {
	StatusCode int
	Body       model.APIError
}

func (e *APIStatusError) Error() string {
	if e.Body.Error != "" {
		if e.Body.Detail != "" {
			return fmt.Sprintf("hub api %d: %s (%s)", e.StatusCode, e.Body.Error, e.Body.Detail)
		}
		return fmt.Sprintf("hub api %d: %s", e.StatusCode, e.Body.Error)
	}
	return fmt.Sprintf("hub api %d", e.StatusCode)
}

type Client struct {
	BaseURL    string
	Token      string
	HTTPClient *http.Client
}

func New(baseURL, token string, httpClient *http.Client) *Client {
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	return &Client{
		BaseURL:    strings.TrimRight(baseURL, "/"),
		Token:      token,
		HTTPClient: httpClient,
	}
}

func (c *Client) doJSON(ctx context.Context, method, path string, reqBody, respBody any) error {
	var bodyReader io.Reader
	if reqBody != nil {
		b, err := json.Marshal(reqBody)
		if err != nil {
			return err
		}
		bodyReader = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, bodyReader)
	if err != nil {
		return err
	}
	if reqBody != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode >= 400 {
		var apiErr model.APIError
		if err := json.Unmarshal(raw, &apiErr); err != nil || apiErr.Error == "" {
			apiErr.Error = http.StatusText(resp.StatusCode)
			apiErr.Detail = strings.TrimSpace(string(raw))
		}
		return &APIStatusError{StatusCode: resp.StatusCode, Body: apiErr}
	}
	if respBody != nil && len(raw) > 0 {
		return json.Unmarshal(raw, respBody)
	}
	return nil
}

type EnrollRequest struct {
	Code     string `json:"code"`
	DeviceID string `json:"device_id"`
	Name     string `json:"name"`
	Platform string `json:"platform"`
}

type EnrollResponse struct {
	DeviceID    string `json:"device_id"`
	DeviceToken string `json:"device_token"`
}

type EnrollmentCodeResponse struct {
	Code      string `json:"code"`
	ExpiresAt string `json:"expires_at"`
}

type HeartbeatRequest struct {
	Online              bool                 `json:"online"`
	RustDesk            model.RustDeskStatus `json:"rustdesk"`
	Sunshine            model.SunshineStatus `json:"sunshine"`
	Capabilities        *model.Capabilities  `json:"capabilities,omitempty"`
	Network             *model.NetworkInfo   `json:"network,omitempty"`
	Leases              []model.Lease        `json:"leases,omitempty"`
	LastPermissionError string               `json:"last_permission_error,omitempty"`
}

type CreateSessionRequest struct {
	DeviceID            string            `json:"device_id"`
	ControllerDeviceID  string            `json:"controller_device_id"`
	ControllerName      string            `json:"controller_name"`
	ControllerAddresses []model.Address   `json:"controller_addresses,omitempty"`
	Mode                string            `json:"mode"`
	RequestedDisplayID  string            `json:"requested_display_id,omitempty"`
	RequestedResolution string            `json:"requested_resolution,omitempty"`
	RequestedFPS        int               `json:"requested_fps,omitempty"`
	RequestedBitrateBPS int64             `json:"requested_bitrate_bps,omitempty"`
	RequestedCodec      string            `json:"requested_codec,omitempty"`
	RequestedYUV444     bool              `json:"requested_yuv444,omitempty"`
	RequestedHDR        bool              `json:"requested_hdr,omitempty"`
	PerformanceOverlay  bool              `json:"performance_overlay,omitempty"`
	Permissions         model.Permissions `json:"permissions"`
}

type ApproveSessionRequest struct {
	Approved    bool   `json:"approved"`
	LeaseID     string `json:"lease_id,omitempty"`
	ErrorCode   string `json:"error_code,omitempty"`
	ErrorDetail string `json:"error_detail,omitempty"`
}

type StopSessionRequest struct {
	Reason      string `json:"reason,omitempty"`
	ErrorCode   string `json:"error_code,omitempty"`
	ErrorDetail string `json:"error_detail,omitempty"`
	ExitCode    *int   `json:"exit_code,omitempty"`
}

func (c *Client) CreateEnrollmentCode(ctx context.Context) (EnrollmentCodeResponse, error) {
	var out EnrollmentCodeResponse
	err := c.doJSON(ctx, http.MethodPost, "/v1/enrollment-codes", struct{}{}, &out)
	return out, err
}

func (c *Client) Enroll(ctx context.Context, req EnrollRequest) (EnrollResponse, error) {
	var out EnrollResponse
	err := c.doJSON(ctx, http.MethodPost, "/v1/enroll", req, &out)
	return out, err
}

func (c *Client) RegisterDevice(ctx context.Context, dev model.DeviceRecord) (model.DeviceRecord, error) {
	var out model.DeviceRecord
	err := c.doJSON(ctx, http.MethodPost, "/v1/devices/register", dev, &out)
	return out, err
}

func (c *Client) Heartbeat(ctx context.Context, deviceID string, hb HeartbeatRequest) (model.DeviceRecord, error) {
	var out model.DeviceRecord
	err := c.doJSON(ctx, http.MethodPost, "/v1/devices/"+url.PathEscape(deviceID)+"/heartbeat", hb, &out)
	return out, err
}

func (c *Client) ListDevices(ctx context.Context) ([]model.DeviceRecord, error) {
	var out struct {
		Devices []model.DeviceRecord `json:"devices"`
	}
	err := c.doJSON(ctx, http.MethodGet, "/v1/devices", nil, &out)
	return out.Devices, err
}

func (c *Client) GetDevice(ctx context.Context, deviceID string) (model.DeviceRecord, error) {
	var out model.DeviceRecord
	err := c.doJSON(ctx, http.MethodGet, "/v1/devices/"+url.PathEscape(deviceID), nil, &out)
	return out, err
}

func (c *Client) GetCapabilities(ctx context.Context, deviceID string) (model.DeviceRecord, error) {
	var out model.DeviceRecord
	err := c.doJSON(ctx, http.MethodGet, "/v1/devices/"+url.PathEscape(deviceID)+"/capabilities", nil, &out)
	return out, err
}

func (c *Client) RevokeDevice(ctx context.Context, deviceID string) (model.DeviceRecord, error) {
	var out model.DeviceRecord
	err := c.doJSON(ctx, http.MethodPost, "/v1/devices/"+url.PathEscape(deviceID)+"/revoke", struct{}{}, &out)
	return out, err
}

func (c *Client) CreateSession(ctx context.Context, req CreateSessionRequest) (model.SessionRecord, error) {
	var out model.SessionRecord
	err := c.doJSON(ctx, http.MethodPost, "/v1/sessions", req, &out)
	return out, err
}

func (c *Client) PrepareSession(ctx context.Context, sessionID string) (model.SessionRecord, error) {
	var out model.SessionRecord
	err := c.doJSON(ctx, http.MethodPost, "/v1/sessions/"+url.PathEscape(sessionID)+"/prepare", struct{}{}, &out)
	return out, err
}

func (c *Client) ApproveSession(ctx context.Context, sessionID string, req ApproveSessionRequest) (model.SessionRecord, error) {
	var out model.SessionRecord
	err := c.doJSON(ctx, http.MethodPost, "/v1/sessions/"+url.PathEscape(sessionID)+"/approve", req, &out)
	return out, err
}

func (c *Client) StartSession(ctx context.Context, sessionID string) (model.SessionTicket, error) {
	var out model.SessionTicket
	err := c.doJSON(ctx, http.MethodPost, "/v1/sessions/"+url.PathEscape(sessionID)+"/start", struct{}{}, &out)
	return out, err
}

func (c *Client) StopSession(ctx context.Context, sessionID string, req StopSessionRequest) (model.SessionRecord, error) {
	var out model.SessionRecord
	err := c.doJSON(ctx, http.MethodPost, "/v1/sessions/"+url.PathEscape(sessionID)+"/stop", req, &out)
	return out, err
}

func (c *Client) PostStats(ctx context.Context, sessionID string, stats model.SessionStats) (model.SessionRecord, error) {
	var out model.SessionRecord
	err := c.doJSON(ctx, http.MethodPost, "/v1/sessions/"+url.PathEscape(sessionID)+"/stats", stats, &out)
	return out, err
}

func (c *Client) GetSession(ctx context.Context, sessionID string) (model.SessionRecord, error) {
	var out model.SessionRecord
	err := c.doJSON(ctx, http.MethodGet, "/v1/sessions/"+url.PathEscape(sessionID), nil, &out)
	return out, err
}

func (c *Client) ListSessions(ctx context.Context) ([]model.SessionRecord, error) {
	var out struct {
		Sessions []model.SessionRecord `json:"sessions"`
	}
	err := c.doJSON(ctx, http.MethodGet, "/v1/sessions", nil, &out)
	return out.Sessions, err
}

func (c *Client) PollCommands(ctx context.Context, waitParam string) ([]model.AgentCommand, error) {
	var out struct {
		Commands []model.AgentCommand `json:"commands"`
	}
	path := "/v1/agent/commands"
	if waitParam != "" {
		path += "?wait=" + url.QueryEscape(waitParam)
	}
	err := c.doJSON(ctx, http.MethodGet, path, nil, &out)
	return out.Commands, err
}

func (c *Client) PostCommandResult(ctx context.Context, cmdID string, res model.CommandResult) error {
	return c.doJSON(ctx, http.MethodPost, "/v1/agent/commands/"+url.PathEscape(cmdID)+"/result", res, nil)
}

func (c *Client) ListAudit(ctx context.Context, limit int) ([]map[string]any, error) {
	var out struct {
		Entries []map[string]any `json:"entries"`
	}
	path := fmt.Sprintf("/v1/audit?limit=%d", limit)
	err := c.doJSON(ctx, http.MethodGet, path, nil, &out)
	return out.Entries, err
}
