package model

import "time"

type Tri string

const (
	TriYes     Tri = "yes"
	TriNo      Tri = "no"
	TriUnknown Tri = "unknown"
)

const (
	ModeSupport = "support"
	ModeHighFPS = "high_fps"
)

const (
	LeaseStatePending  = "pending"
	LeaseStateHeld     = "held"
	LeaseStateReleased = "released"
)

const (
	SessionStateNew                        = "new"
	SessionStatePreparing                  = "preparing"
	SessionStateAwaitingTargetConfirmation = "awaiting_target_confirmation"
	SessionStateApproved                   = "approved"
	SessionStateActive                     = "active"
	SessionStateEnding                     = "ending"
	SessionStateEnded                      = "ended"
	SessionStateFailed                     = "failed"
)

type Address struct {
	IP   string `json:"ip"`
	Kind string `json:"kind"` // lan4, ipv6, wireguard
}

type Display struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
	RefreshHz int    `json:"refresh_hz"`
	Primary   bool   `json:"primary"`
}

type RustDeskStatus struct {
	Installed Tri    `json:"installed"`
	PeerID    string `json:"peer_id"`
	Online    bool   `json:"online"`
	Version   string `json:"version,omitempty"`
}

type SunshineStatus struct {
	Installed     Tri      `json:"installed"`
	HostID        string   `json:"host_id"`
	Running       bool     `json:"running"`
	Paired        bool     `json:"paired"`
	PairedClients []string `json:"paired_clients,omitempty"`
	Streaming     bool     `json:"streaming"`
	Version       string   `json:"version,omitempty"`
}

type Capabilities struct {
	HostModes       []string  `json:"host_modes"`
	ControllerModes []string  `json:"controller_modes"`
	Codecs          []string  `json:"codecs"`
	HardwareEncoder Tri       `json:"hardware_encoder"`
	EncoderName     string    `json:"encoder_name,omitempty"`
	MaxWidth        int       `json:"max_width"`
	MaxHeight       int       `json:"max_height"`
	MaxFPS          int       `json:"max_fps"` // 0 means unknown
	HDR             Tri       `json:"hdr"`
	Displays        []Display `json:"displays"`
	ProbedAt        time.Time `json:"probed_at"`
	ProbeErrors     []string  `json:"probe_errors,omitempty"`
}

type NetworkInfo struct {
	LAN       bool      `json:"lan"`
	IPv4      bool      `json:"ipv4"`
	IPv6      bool      `json:"ipv6"`
	WireGuard bool      `json:"wireguard"`
	Addresses []Address `json:"addresses,omitempty"`
}

type Lease struct {
	LeaseID        string     `json:"lease_id"`
	DisplayID      string     `json:"display_id"`
	OwnerSessionID string     `json:"owner_session_id"`
	Mode           string     `json:"mode"`
	State          string     `json:"state"`
	AcquiredAt     time.Time  `json:"acquired_at"`
	ExpiresAt      time.Time  `json:"expires_at"`
	ReleasedAt     *time.Time `json:"released_at,omitempty"`
}

type ModeAvailability struct {
	Available bool     `json:"available"`
	Reasons   []string `json:"reasons,omitempty"`
	Warnings  []string `json:"warnings,omitempty"`
}

type DeviceRecord struct {
	DeviceID            string                      `json:"device_id"`
	Name                string                      `json:"name"`
	Platform            string                      `json:"platform"`
	OSVersion           string                      `json:"os_version,omitempty"`
	AgentVersion        string                      `json:"agent_version"`
	Revoked             bool                        `json:"revoked"`
	LastHeartbeat       time.Time                   `json:"last_heartbeat"`
	Online              bool                        `json:"online"`
	RustDesk            RustDeskStatus              `json:"rustdesk"`
	Sunshine            SunshineStatus              `json:"sunshine"`
	Capabilities        Capabilities                `json:"capabilities"`
	Network             NetworkInfo                 `json:"network"`
	Leases              []Lease                     `json:"leases,omitempty"`
	LastPermissionError string                      `json:"last_permission_error,omitempty"`
	Modes               map[string]ModeAvailability `json:"modes,omitempty"`
}

type Permissions struct {
	View         bool `json:"view"`
	Input        bool `json:"input"`
	Clipboard    bool `json:"clipboard"`
	FileTransfer bool `json:"file_transfer"`
	Terminal     bool `json:"terminal"`
	Reboot       bool `json:"reboot"`
}

type SessionStats struct {
	CaptureFPS       *float64 `json:"capture_fps"`
	EncodeFPS        *float64 `json:"encode_fps"`
	SendFPS          *float64 `json:"send_fps"`
	ReceiveFPS       *float64 `json:"receive_fps"`
	DecodeFPS        *float64 `json:"decode_fps"`
	PresentFPS       *float64 `json:"present_fps"`
	BitrateBPS       *float64 `json:"bitrate_bps"`
	PacketLossRate   *float64 `json:"packet_loss_rate"`
	RTTMs            *float64 `json:"rtt_ms"`
	EncodeQueueMs    *float64 `json:"encode_queue_ms"`
	DecodeQueueMs    *float64 `json:"decode_queue_ms"`
	InputToPresentMs *float64 `json:"input_to_present_ms"`
	ClientState      string   `json:"client_state,omitempty"`
	PID              int      `json:"pid,omitempty"`
	ExitCode         *int     `json:"exit_code,omitempty"`
	NetworkPath      string   `json:"network_path,omitempty"`
}

type SessionRecord struct {
	SessionID           string        `json:"session_id"`
	DeviceID            string        `json:"device_id"`
	ControllerDeviceID  string        `json:"controller_device_id"`
	ControllerName      string        `json:"controller_name,omitempty"`
	ControllerAddresses []Address     `json:"controller_addresses,omitempty"`
	Mode                string        `json:"mode"`
	State               string        `json:"state"`
	RequestedDisplayID  string        `json:"requested_display_id"`
	RequestedResolution string        `json:"requested_resolution"`
	RequestedFPS        int           `json:"requested_fps"`
	RequestedBitrateBPS int64         `json:"requested_bitrate_bps"`
	RequestedCodec      string        `json:"requested_codec,omitempty"`
	RequestedYUV444     bool          `json:"requested_yuv444,omitempty"`
	RequestedHDR        bool          `json:"requested_hdr,omitempty"`
	PerformanceOverlay  bool          `json:"performance_overlay,omitempty"`
	Permissions         Permissions   `json:"permissions"`
	Adapter             string        `json:"adapter"`
	NetworkPath         string        `json:"network_path,omitempty"`
	TargetHostIP        string        `json:"target_host_ip,omitempty"`
	ErrorCode           string        `json:"error_code,omitempty"`
	ErrorDetail         string        `json:"error_detail,omitempty"`
	LeaseID             string        `json:"lease_id,omitempty"`
	CreatedBy           string        `json:"created_by,omitempty"`
	CreatedAt           time.Time     `json:"created_at"`
	ExpiresAt           time.Time     `json:"expires_at"`
	StartedAt           *time.Time    `json:"started_at,omitempty"`
	EndedAt             *time.Time    `json:"ended_at,omitempty"`
	UpdatedAt           time.Time     `json:"updated_at"`
	Stats               *SessionStats `json:"stats,omitempty"`
	PairRequired        bool          `json:"pair_required,omitempty"`
	PairedClientName    string        `json:"paired_client_name,omitempty"`
}

type APIError struct {
	Error          string                      `json:"error"`
	Detail         string                      `json:"detail,omitempty"`
	Reasons        []string                    `json:"reasons,omitempty"`
	AvailableModes map[string]ModeAvailability `json:"available_modes,omitempty"`
}

type SessionTicket struct {
	Ticket             string    `json:"ticket"`
	SessionID          string    `json:"session_id"`
	DeviceID           string    `json:"device_id"`
	Mode               string    `json:"mode"`
	Adapter            string    `json:"adapter"`
	TargetPeerID       string    `json:"target_peer_id,omitempty"`
	TargetHostIP       string    `json:"target_host_ip,omitempty"`
	TargetHostID       string    `json:"target_host_id,omitempty"`
	NetworkPath        string    `json:"network_path,omitempty"`
	PairRequired       bool      `json:"pair_required,omitempty"`
	PairingPIN         string    `json:"pairing_pin,omitempty"`
	PairedClientName   string    `json:"paired_client_name,omitempty"`
	RequestedWidth     int       `json:"requested_width,omitempty"`
	RequestedHeight    int       `json:"requested_height,omitempty"`
	RequestedFPS       int       `json:"requested_fps,omitempty"`
	RequestedBitrateKB int64     `json:"requested_bitrate_kbps,omitempty"`
	RequestedCodec     string    `json:"requested_codec,omitempty"`
	RequestedYUV444    bool      `json:"requested_yuv444,omitempty"`
	RequestedHDR       bool      `json:"requested_hdr,omitempty"`
	PerformanceOverlay bool      `json:"performance_overlay,omitempty"`
	ExpiresAt          time.Time `json:"expires_at"`
}

type AgentCommand struct {
	CommandID       string         `json:"command_id"`
	Type            string         `json:"type"` // prepare_session, release_session, submit_pin
	DeviceID        string         `json:"device_id"`
	SessionID       string         `json:"session_id"`
	Mode            string         `json:"mode,omitempty"`
	DisplayID       string         `json:"display_id,omitempty"`
	ControllerName  string         `json:"controller_name,omitempty"`
	Permissions     *Permissions   `json:"permissions,omitempty"`
	PIN             string         `json:"pin,omitempty"`
	ClientName      string         `json:"client_name,omitempty"`
	ExpectedClientI []string       `json:"expected_client_ips,omitempty"`
	CapabilityToken string         `json:"capability_token"`
	ExpiresAt       time.Time      `json:"expires_at"`
	Metadata        map[string]any `json:"metadata,omitempty"`
}

type CommandResult struct {
	CommandID string `json:"command_id"`
	Success   bool   `json:"success"`
	ErrorCode string `json:"error_code,omitempty"`
	Detail    string `json:"detail,omitempty"`
}
