package moonlight

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"remotehub/pkg/model"
)

func LocateSunshine(override string) (string, bool) {
	if override != "" {
		if st, err := os.Stat(override); err == nil && !st.IsDir() {
			return override, true
		}
		return "", false
	}
	prof, err := LoadSunshineProfile()
	if err != nil {
		return "", false
	}
	for _, candidate := range prof.DefaultPaths[runtime.GOOS] {
		if !strings.ContainsAny(candidate, `/\`) {
			if resolved, err := exec.LookPath(candidate); err == nil {
				return resolved, true
			}
			continue
		}
		if st, err := os.Stat(candidate); err == nil && !st.IsDir() {
			return candidate, true
		}
	}
	return "", false
}

// NewLocalSunshineHTTPClient skips TLS cert verification strictly for loopback hosts (127.0.0.1/::1/localhost).
func NewLocalSunshineHTTPClient() *http.Client {
	return &http.Client{
		Timeout: 15 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify:    false,
				VerifyPeerCertificate: nil,
			},
			DialTLSContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
				host, _, err := net.SplitHostPort(addr)
				if err != nil {
					host = addr
				}
				isLoopback := host == "127.0.0.1" || host == "::1" || strings.EqualFold(host, "localhost")
				dialer := &tls.Dialer{
					Config: &tls.Config{
						InsecureSkipVerify: isLoopback,
					},
				}
				return dialer.DialContext(ctx, network, addr)
			},
		},
	}
}

type SunshineClient struct {
	BinaryOverride string
	NVHTTPBaseURL  string // default http://127.0.0.1:47989
	WebBaseURL     string // default https://127.0.0.1:47990
	User           string
	Password       string
	HTTPClient     *http.Client
	PollInterval   time.Duration
	MaxPairWait    time.Duration
}

func (c *SunshineClient) client() *http.Client {
	if c.HTTPClient != nil {
		return c.HTTPClient
	}
	return NewLocalSunshineHTTPClient()
}

func (c *SunshineClient) nvhttpURL() string {
	if c.NVHTTPBaseURL != "" {
		return strings.TrimRight(c.NVHTTPBaseURL, "/")
	}
	return "http://127.0.0.1:47989"
}

func (c *SunshineClient) webURL() string {
	if c.WebBaseURL != "" {
		return strings.TrimRight(c.WebBaseURL, "/")
	}
	return "https://127.0.0.1:47990"
}

func (c *SunshineClient) doWeb(ctx context.Context, method, path string, body any) ([]byte, int, error) {
	var bodyReader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, 0, err
		}
		bodyReader = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.webURL()+path, bodyReader)
	if err != nil {
		return nil, 0, err
	}
	// Do NOT set Origin or Referer headers: Sunshine's CSRF guard allows non-browser requests without them.
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.User != "" || c.Password != "" {
		req.SetBasicAuth(c.User, c.Password)
	}
	resp, err := c.client().Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	return raw, resp.StatusCode, err
}

func (c *SunshineClient) GetServerInfo(ctx context.Context) (ServerInfo, error) {
	prof, _ := LoadSunshineProfile()
	ep := prof.Endpoints["serverinfo"]
	if ep == "" {
		ep = "/serverinfo"
	}
	cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(cctx, http.MethodGet, c.nvhttpURL()+ep, nil)
	if err != nil {
		return ServerInfo{}, err
	}
	resp, err := c.client().Do(req)
	if err != nil {
		return ServerInfo{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return ServerInfo{}, fmt.Errorf("sunshine serverinfo status %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return ServerInfo{}, err
	}
	return ParseServerInfoXML(raw)
}

func (c *SunshineClient) GetApps(ctx context.Context) (json.RawMessage, error) {
	prof, _ := LoadSunshineProfile()
	ep := prof.Endpoints["apps"]
	if ep == "" {
		ep = "/api/apps"
	}
	raw, code, err := c.doWeb(ctx, http.MethodGet, ep, nil)
	if err != nil {
		return nil, err
	}
	if code >= 400 {
		return nil, fmt.Errorf("sunshine /api/apps status %d", code)
	}
	return raw, nil
}

func (c *SunshineClient) ListClients(ctx context.Context) ([]ClientCert, error) {
	prof, _ := LoadSunshineProfile()
	ep := prof.Endpoints["clients_list"]
	if ep == "" {
		ep = "/api/clients/list"
	}
	raw, code, err := c.doWeb(ctx, http.MethodGet, ep, nil)
	if err != nil {
		return nil, err
	}
	if code >= 400 {
		return nil, fmt.Errorf("sunshine /api/clients/list status %d", code)
	}
	return ParseClientsListJSON(raw)
}

func (c *SunshineClient) Status(ctx context.Context) model.SunshineStatus {
	_, ok := LocateSunshine(c.BinaryOverride)
	installed := model.TriNo
	if ok {
		installed = model.TriYes
	}

	info, err := c.GetServerInfo(ctx)
	if err != nil {
		return model.SunshineStatus{
			Installed: installed,
			Running:   false,
		}
	}
	st := model.SunshineStatus{
		Installed: model.TriYes,
		HostID:    info.UniqueID,
		Running:   true,
		Streaming: info.IsBusy(),
		Version:   info.AppVersion,
	}
	if clients, err := c.ListClients(ctx); err == nil {
		for _, cl := range clients {
			if cl.Enabled && cl.Name != "" {
				st.PairedClients = append(st.PairedClients, cl.Name)
			}
		}
		st.Paired = len(st.PairedClients) > 0
	}
	return st
}

func normalizePeerAddr(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	if addr, err := netip.ParseAddr(strings.Trim(s, "[]")); err == nil {
		return addr.Unmap().String()
	}
	if h, _, err := net.SplitHostPort(s); err == nil {
		s = h
	} else if strings.Contains(s, ".") {
		if idx := strings.LastIndex(s, ":"); idx > 0 {
			candidate := s[:idx]
			if addr, err := netip.ParseAddr(strings.Trim(candidate, "[]")); err == nil {
				return addr.Unmap().String()
			}
		}
	}
	s = strings.TrimPrefix(s, "[")
	s = strings.TrimSuffix(s, "]")
	if addr, err := netip.ParseAddr(s); err == nil {
		return addr.Unmap().String()
	}
	return strings.ToLower(s)
}

func selectPendingPairing(pairings []PendingPairing, expectedIPs []string) (PendingPairing, error) {
	if len(pairings) == 0 {
		return PendingPairing{}, nil
	}
	normExpected := make(map[string]bool, len(expectedIPs))
	for _, ip := range expectedIPs {
		if n := normalizePeerAddr(ip); n != "" {
			normExpected[n] = true
		}
	}
	if len(normExpected) > 0 {
		for _, p := range pairings {
			if normExpected[normalizePeerAddr(p.Address)] {
				return p, nil
			}
		}
	}
	if len(pairings) == 1 {
		return pairings[0], nil
	}
	return PendingPairing{}, fmt.Errorf("%s: ambiguous_pending_pairings", model.ErrPairingFailed)
}

func (c *SunshineClient) SubmitPIN(ctx context.Context, pin, clientName string, expectedClientIPs []string) error {
	prof, err := LoadSunshineProfile()
	if err != nil {
		return err
	}
	ep := prof.Endpoints["pin"]
	if ep == "" {
		ep = "/api/pin"
	}
	pollEvery := c.PollInterval
	if pollEvery <= 0 {
		pollEvery = time.Second
	}
	maxWait := c.MaxPairWait
	if maxWait <= 0 {
		maxWait = 60 * time.Second
	}

	if !prof.PinRequiresPairingID {
		return c.submitLegacyPIN(ctx, ep, pin, clientName, maxWait)
	}

	deadline := time.Now().Add(maxWait)
	var selected PendingPairing
	for {
		raw, code, err := c.doWeb(ctx, http.MethodGet, ep, nil)
		if err == nil && code == http.StatusNotFound {
			return c.submitLegacyPIN(ctx, ep, pin, clientName, maxWait)
		}
		if err == nil && code < 400 {
			pairings, perr := ParsePendingPairingsJSON(raw)
			if perr == nil && len(pairings) > 0 {
				picked, serr := selectPendingPairing(pairings, expectedClientIPs)
				if serr != nil {
					return serr
				}
				if picked.ID != "" {
					selected = picked
					break
				}
			}
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("%s: no pending pairing before timeout", model.ErrPairingFailed)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(pollEvery):
		}
	}

	postCtx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	payload := map[string]string{
		"pairing_id": selected.ID,
		"pin":        pin,
		"name":       clientName,
	}
	raw, code, err := c.doWeb(postCtx, http.MethodPost, ep, payload)
	if err != nil {
		return fmt.Errorf("%s: %w", model.ErrPairingFailed, err)
	}
	if code >= 400 {
		return fmt.Errorf("%s: status %d", model.ErrPairingFailed, code)
	}
	var out struct {
		Status bool `json:"status"`
	}
	if err := json.Unmarshal(raw, &out); err != nil || !out.Status {
		return fmt.Errorf("%s: sunshine rejected pairing PIN", model.ErrPairingFailed)
	}
	return nil
}

func (c *SunshineClient) submitLegacyPIN(ctx context.Context, ep, pin, clientName string, maxWait time.Duration) error {
	deadline := time.Now().Add(maxWait)
	retryEvery := c.PollInterval
	if retryEvery <= 0 {
		retryEvery = 2 * time.Second
	}
	payload := map[string]string{
		"pin":  pin,
		"name": clientName,
	}
	for {
		raw, code, err := c.doWeb(ctx, http.MethodPost, ep, payload)
		if err == nil && code < 400 {
			var out struct {
				Status bool `json:"status"`
			}
			if json.Unmarshal(raw, &out) == nil && out.Status {
				return nil
			}
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("%s: legacy pin submission failed", model.ErrPairingFailed)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(retryEvery):
		}
	}
}
