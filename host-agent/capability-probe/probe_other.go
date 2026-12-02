//go:build !darwin && !windows

package probe

import (
	"context"

	"remotehub/pkg/model"
)

func probePlatform(ctx context.Context) (string, model.Capabilities) {
	return "", model.Capabilities{
		HardwareEncoder: model.TriUnknown,
		HDR:             model.TriUnknown,
		ProbeErrors:     []string{"platform_probe_unsupported"},
	}
}
