package rustdesk

import (
	"fmt"
	"strings"
)

// LaunchSpec returns structured CLI arguments to launch the RustDesk controller
// without ever passing a password. Per D4/Correction 2, --request-approval is only
// appended when requestApproval is explicitly true.
func LaunchSpec(peerID string, requestApproval bool) ([]string, error) {
	if err := ValidatePeerID(peerID); err != nil {
		return nil, err
	}
	prof, err := LoadProfile()
	if err != nil {
		return nil, err
	}
	connectFlag := prof.Flags["connect"]
	if connectFlag == "" {
		connectFlag = "--connect"
	}
	args := []string{connectFlag, peerID}
	if requestApproval {
		reqFlag := prof.Flags["request_approval"]
		if reqFlag == "" {
			reqFlag = "--request-approval"
		}
		args = append(args, reqFlag)
	}
	return args, nil
}

// DeepLinkURI builds a rustdesk:// URI for mobile external-client handoff.
func DeepLinkURI(peerID string, requestApproval bool) (string, error) {
	if err := ValidatePeerID(peerID); err != nil {
		return "", err
	}
	prof, err := LoadProfile()
	if err != nil {
		return "", err
	}
	scheme := prof.URIScheme
	if scheme == "" {
		scheme = "rustdesk://"
	}
	uri := strings.TrimRight(scheme, "/") + "//" + peerID
	if requestApproval {
		uri += "?request-approval=true"
	}
	return fmt.Sprintf("%s", uri), nil
}
