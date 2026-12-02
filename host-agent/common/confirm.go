package common

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"

	"remotehub/pkg/model"
)

type SessionPrompt struct {
	SessionID      string
	ControllerName string
	Mode           string
	Permissions    model.Permissions
}

func FormatPromptText(p SessionPrompt) string {
	var perms []string
	if p.Permissions.View {
		perms = append(perms, "查看屏幕")
	}
	if p.Permissions.Input {
		perms = append(perms, "鼠标/键盘控制")
	}
	if p.Permissions.Clipboard {
		perms = append(perms, "剪贴板")
	}
	if p.Permissions.FileTransfer {
		perms = append(perms, "文件传输")
	}
	if p.Permissions.Terminal {
		perms = append(perms, "终端")
	}
	if p.Permissions.Reboot {
		perms = append(perms, "重启")
	}
	if len(perms) == 0 {
		perms = append(perms, "仅查看")
	}
	ctrl := p.ControllerName
	if ctrl == "" {
		ctrl = "未知控制端"
	}
	return fmt.Sprintf("RemoteHub 远程会话请求\n控制端: %s\n模式: %s\n权限: %s\n是否允许此次会话？", ctrl, p.Mode, strings.Join(perms, "、"))
}

type Confirmer interface {
	Confirm(ctx context.Context, p SessionPrompt) (bool, error)
}

type AutoApproveConfirmer struct{}

func NewAutoApproveConfirmer() (*AutoApproveConfirmer, error) {
	if os.Getenv("REMOTEHUB_DEV") != "1" {
		return nil, errors.New("auto-approve confirmer is only permitted when REMOTEHUB_DEV=1")
	}
	log.Printf("WARNING: using auto-approve confirmer because REMOTEHUB_DEV=1")
	return &AutoApproveConfirmer{}, nil
}

func (a *AutoApproveConfirmer) Confirm(ctx context.Context, p SessionPrompt) (bool, error) {
	return true, nil
}
