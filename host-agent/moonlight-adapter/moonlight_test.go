package moonlight

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"remotehub/pkg/memtransport"
	"remotehub/pkg/model"
)

func TestParseServerInfoAndClientsFixtures(t *testing.T) {
	xmlData := `<?xml version="1.0" encoding="utf-8"?>
<root status_code="200">
  <hostname>GamingRig</hostname>
  <appversion>7.1.431.-1</appversion>
  <uniqueid>SUNSHINE-UUID-001</uniqueid>
  <ServerCodecModeSupport>3843</ServerCodecModeSupport>
  <currentgame>1001</currentgame>
  <state>SUNSHINE_SERVER_BUSY</state>
</root>`
	info, err := ParseServerInfoXML([]byte(xmlData))
	if err != nil {
		t.Fatalf("parse xml: %v", err)
	}
	if info.UniqueID != "SUNSHINE-UUID-001" || !info.IsBusy() {
		t.Fatalf("unexpected serverinfo: %+v", info)
	}

	clientsRaw := `{"named_certs":[{"name":"remotehub-mac","uuid":"u1","enabled":true}],"status":true}`
	clients, err := ParseClientsListJSON([]byte(clientsRaw))
	if err != nil || len(clients) != 1 || clients[0].Name != "remotehub-mac" {
		t.Fatalf("unexpected clients: %+v err=%v", clients, err)
	}
}

func TestControllerSpecsAndNeverHBBR(t *testing.T) {
	pairArgs, err := PairSpec("192.168.1.50", "4829", []string{"198.51.100.99:21117"})
	if err != nil || !slices.Equal(pairArgs, []string{"pair", "192.168.1.50", "--pin", "4829"}) {
		t.Fatalf("unexpected pair args: %v err=%v", pairArgs, err)
	}

	streamArgs, err := StreamSpec("192.168.1.50", "Desktop", 1920, 1080, 144, 30000, "fullscreen", "HEVC", []string{"198.51.100.99"})
	if err != nil {
		t.Fatalf("stream spec: %v", err)
	}
	expected := []string{"stream", "192.168.1.50", "Desktop", "--resolution", "1920x1080", "--fps", "144", "--bitrate", "30000", "--display-mode", "fullscreen", "--video-codec", "HEVC"}
	if !slices.Equal(streamArgs, expected) {
		t.Fatalf("unexpected stream args:\n got: %v\nwant: %v", streamArgs, expected)
	}

	if _, err := StreamSpec("198.51.100.99", "Desktop", 1920, 1080, 120, 30000, "", "", []string{"198.51.100.99:21117"}); err == nil {
		t.Fatalf("expected hbbr host rejection")
	}

	// Ultra high refresh 240Hz + 40 Mbps + AV1 + YUV444 + HDR + performance overlay
	ultraArgs, err := StreamSpecOptions(StreamOptions{
		Host:               "100.64.0.9",
		App:                "Desktop",
		Width:              2560,
		Height:             1440,
		FPS:                240,
		BitrateKbps:        40000,
		DisplayMode:        "fullscreen",
		Codec:              "AV1",
		YUV444:             true,
		HDR:                true,
		PerformanceOverlay: true,
	}, []string{"198.51.100.99"})
	if err != nil {
		t.Fatalf("ultra stream spec: %v", err)
	}
	for _, flag := range []string{"2560x1440", "240", "40000", "AV1", "--yuv444", "--hdr", "--performance-overlay"} {
		if !slices.Contains(ultraArgs, flag) {
			t.Fatalf("expected flag %q in ultraArgs=%v", flag, ultraArgs)
		}
	}
	if _, err := StreamSpecOptions(StreamOptions{Host: "100.64.0.9", FPS: 999, BitrateKbps: 30000}, nil); err == nil {
		t.Fatalf("expected error for fps > 480")
	}
}

func TestSubmitPIN_DelayedPoll_IPMatch_AndNoOriginReferer(t *testing.T) {
	var mu sync.Mutex
	getCount := 0
	var gotBody map[string]string
	var sawOriginOrReferer bool

	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/pin", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		getCount++
		if getCount < 3 {
			_, _ = w.Write([]byte(`{"pairings":[]}`))
			return
		}
		_, _ = w.Write([]byte(`{"pairings":[
			{"id":"00000000000000000000000000000001","name":"roth","address":"::ffff:10.0.0.5:51234"},
			{"id":"abcdef0123456789abcdef0123456789","name":"roth","address":"::ffff:192.168.1.10:55555"}
		]}`))
	})
	mux.HandleFunc("POST /api/pin", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if r.Header.Get("Origin") != "" || r.Header.Get("Referer") != "" {
			sawOriginOrReferer = true
		}
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		_, _ = w.Write([]byte(`{"status":true}`))
	})

	sc := &SunshineClient{
		WebBaseURL:   "https://sunshine.local",
		User:         "admin",
		Password:     "pass",
		HTTPClient:   memtransport.NewClient(mux),
		PollInterval: 10 * time.Millisecond,
		MaxPairWait:  time.Second,
	}

	err := sc.SubmitPIN(context.Background(), "1234", "remotehub-ctrl1", []string{"192.168.1.10"})
	if err != nil {
		t.Fatalf("submit pin: %v", err)
	}
	if sawOriginOrReferer {
		t.Fatalf("POST /api/pin must NOT send Origin or Referer headers")
	}
	if gotBody["pairing_id"] != "abcdef0123456789abcdef0123456789" || gotBody["pin"] != "1234" || gotBody["name"] != "remotehub-ctrl1" {
		t.Fatalf("unexpected POST body: %+v", gotBody)
	}
}

func TestSubmitPIN_AmbiguousPendingAndRejected(t *testing.T) {
	// Case 1: multiple pending pairings and none match expectedClientIPs -> fail pairing_failed
	muxAmbiguous := http.NewServeMux()
	muxAmbiguous.HandleFunc("GET /api/pin", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"pairings":[
			{"id":"00000000000000000000000000000001","name":"roth","address":"10.0.0.5"},
			{"id":"00000000000000000000000000000002","name":"roth","address":"10.0.0.6"}
		]}`))
	})
	sc1 := &SunshineClient{
		WebBaseURL:   "https://sunshine.local",
		HTTPClient:   memtransport.NewClient(muxAmbiguous),
		PollInterval: 5 * time.Millisecond,
		MaxPairWait:  200 * time.Millisecond,
	}
	if err := sc1.SubmitPIN(context.Background(), "1234", "remotehub-c", []string{"192.168.1.10"}); err == nil || !strings.Contains(err.Error(), "ambiguous_pending_pairings") {
		t.Fatalf("expected ambiguous_pending_pairings error, got %v", err)
	}

	// Case 2: POST /api/pin returns {"status":false} -> fail pairing_failed
	muxReject := http.NewServeMux()
	muxReject.HandleFunc("GET /api/pin", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"pairings":[{"id":"00000000000000000000000000000001","name":"roth","address":"192.168.1.10"}]}`))
	})
	muxReject.HandleFunc("POST /api/pin", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"status":false}`))
	})
	sc2 := &SunshineClient{
		WebBaseURL:   "https://sunshine.local",
		HTTPClient:   memtransport.NewClient(muxReject),
		PollInterval: 5 * time.Millisecond,
		MaxPairWait:  200 * time.Millisecond,
	}
	if err := sc2.SubmitPIN(context.Background(), "9999", "remotehub-c", []string{"192.168.1.10"}); err == nil || !strings.Contains(err.Error(), model.ErrPairingFailed) {
		t.Fatalf("expected pairing_failed on status=false, got %v", err)
	}

	_ = os.DevNull
}
