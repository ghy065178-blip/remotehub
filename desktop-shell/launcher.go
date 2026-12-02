package shell

import (
	"context"
	"errors"
	"os"
	"os/exec"

	"remotehub/host-agent/moonlight-adapter"
	"remotehub/host-agent/rustdesk-adapter"
	"remotehub/pkg/model"
)

type Launcher struct {
	RustDeskPath            string
	MoonlightPath           string
	RustDeskRequestApproval bool
	RustDeskEnv             []string
	MoonlightEnv            []string
	ForbiddenHosts          []string
}

func (l *Launcher) PairMoonlight(ctx context.Context, ticket model.SessionTicket) error {
	bin, ok := moonlight.LocateMoonlight(l.MoonlightPath)
	if !ok {
		return errors.New(model.ErrUpstreamNotInstalled)
	}
	args, err := moonlight.PairSpec(ticket.TargetHostIP, ticket.PairingPIN, l.ForbiddenHosts)
	if err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, bin, args...)
	if len(l.MoonlightEnv) > 0 {
		cmd.Env = append(os.Environ(), l.MoonlightEnv...)
	}
	if out, err := cmd.CombinedOutput(); err != nil {
		return errors.New(model.ErrPairingFailed + ": " + string(out))
	}
	return nil
}

func (l *Launcher) StartClient(ticket model.SessionTicket) (*exec.Cmd, error) {
	switch ticket.Mode {
	case model.ModeSupport:
		bin, ok := rustdesk.Locate(l.RustDeskPath)
		if !ok {
			return nil, errors.New(model.ErrUpstreamNotInstalled)
		}
		args, err := rustdesk.LaunchSpec(ticket.TargetPeerID, l.RustDeskRequestApproval)
		if err != nil {
			return nil, err
		}
		cmd := exec.Command(bin, args...)
		if len(l.RustDeskEnv) > 0 {
			cmd.Env = append(os.Environ(), l.RustDeskEnv...)
		}
		if err := cmd.Start(); err != nil {
			return nil, err
		}
		return cmd, nil

	case model.ModeHighFPS:
		bin, ok := moonlight.LocateMoonlight(l.MoonlightPath)
		if !ok {
			return nil, errors.New(model.ErrUpstreamNotInstalled)
		}
		args, err := moonlight.StreamSpecOptions(moonlight.StreamOptions{
			Host:               ticket.TargetHostIP,
			App:                "Desktop",
			Width:              ticket.RequestedWidth,
			Height:             ticket.RequestedHeight,
			FPS:                ticket.RequestedFPS,
			BitrateKbps:        ticket.RequestedBitrateKB,
			DisplayMode:        "fullscreen",
			Codec:              ticket.RequestedCodec,
			YUV444:             ticket.RequestedYUV444,
			HDR:                ticket.RequestedHDR,
			PerformanceOverlay: ticket.PerformanceOverlay,
		}, l.ForbiddenHosts)
		if err != nil {
			return nil, err
		}
		cmd := exec.Command(bin, args...)
		if len(l.MoonlightEnv) > 0 {
			cmd.Env = append(os.Environ(), l.MoonlightEnv...)
		}
		if err := cmd.Start(); err != nil {
			return nil, err
		}
		return cmd, nil

	default:
		return nil, errors.New(model.ErrModeUnavailable)
	}
}
