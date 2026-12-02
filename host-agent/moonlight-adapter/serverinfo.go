package moonlight

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"strings"
)

type ServerInfo struct {
	StatusCode             string `xml:"status_code,attr"`
	Hostname               string `xml:"hostname"`
	AppVersion             string `xml:"appversion"`
	GfeVersion             string `xml:"GfeVersion"`
	UniqueID               string `xml:"uniqueid"`
	ServerCodecModeSupport string `xml:"ServerCodecModeSupport"`
	CurrentGame            string `xml:"currentgame"`
	State                  string `xml:"state"`
	PairStatus             string `xml:"PairStatus"`
}

func (s ServerInfo) IsBusy() bool {
	if s.State == "SUNSHINE_SERVER_BUSY" {
		return true
	}
	return s.CurrentGame != "" && s.CurrentGame != "0"
}

func ParseServerInfoXML(raw []byte) (ServerInfo, error) {
	var info ServerInfo
	if err := xml.Unmarshal(raw, &info); err != nil {
		return ServerInfo{}, err
	}
	if strings.TrimSpace(info.UniqueID) == "" {
		return ServerInfo{}, fmt.Errorf("sunshine serverinfo missing uniqueid")
	}
	return info, nil
}

type ClientCert struct {
	Name    string `json:"name"`
	UUID    string `json:"uuid"`
	Enabled bool   `json:"enabled"`
}

func ParseClientsListJSON(raw []byte) ([]ClientCert, error) {
	var resp struct {
		NamedCerts []ClientCert `json:"named_certs"`
		Status     bool         `json:"status"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, err
	}
	return resp.NamedCerts, nil
}

type PendingPairing struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Address string `json:"address"`
}

func ParsePendingPairingsJSON(raw []byte) ([]PendingPairing, error) {
	var resp struct {
		Pairings []PendingPairing `json:"pairings"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil {
		return nil, err
	}
	return resp.Pairings, nil
}
