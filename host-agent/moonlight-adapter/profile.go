package moonlight

import (
	_ "embed"
	"encoding/json"
)

//go:embed profiles/moonlight-qt.json
var moonlightProfileJSON []byte

//go:embed profiles/sunshine.json
var sunshineProfileJSON []byte

type MoonlightProfile struct {
	Upstream      string            `json:"upstream"`
	Tag           string            `json:"tag"`
	StreamAction  string            `json:"stream_action"`
	PairAction    string            `json:"pair_action"`
	QuitAction    string            `json:"quit_action"`
	ListAction    string            `json:"list_action"`
	PairSupported bool              `json:"pair_supported"`
	Args          map[string]string `json:"args"`
	DefaultPaths  map[string]string `json:"default_paths"`
}

type SunshineProfile struct {
	Upstream             string              `json:"upstream"`
	Tag                  string              `json:"tag"`
	Ports                map[string]int      `json:"ports"`
	Endpoints            map[string]string   `json:"endpoints"`
	PinRequiresPairingID bool                `json:"pin_requires_pairing_id"`
	DefaultPaths         map[string][]string `json:"default_paths"`
}

func LoadMoonlightProfile() (MoonlightProfile, error) {
	var p MoonlightProfile
	if err := json.Unmarshal(moonlightProfileJSON, &p); err != nil {
		return MoonlightProfile{}, err
	}
	return p, nil
}

func LoadSunshineProfile() (SunshineProfile, error) {
	var p SunshineProfile
	if err := json.Unmarshal(sunshineProfileJSON, &p); err != nil {
		return SunshineProfile{}, err
	}
	return p, nil
}
