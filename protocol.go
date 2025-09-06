package adb

import (
	"context"
	"time"
)

type ADBProtocol struct {
	conn    *ADBConnection
	timeout time.Duration
}

func (p *ADBProtocol) SendCommand(ctx context.Context, command string) error {
}
