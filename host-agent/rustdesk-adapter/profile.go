package rustdesk

import (
	_ "embed"
	"encoding/json"
)

//go:embed profiles/rustdesk.json
var profileJSON []byte

type Profile struct {
	Upstream     string            `json:"upstream"`
	Tag          string            `json:"tag"`
	URIScheme    string            `json:"uri_scheme"`
	Flags        map[string]string `json:"flags"`
	Options      map[string]string `json:"options"`
	DefaultPaths map[string]string `json:"default_paths"`
	ConfigPaths  map[string]string `json:"config_paths"`
}

func LoadProfile() (Profile, error) {
	var p Profile
	if err := json.Unmarshal(profileJSON, &p); err != nil {
		return Profile{}, err
	}
	return p, nil
}
