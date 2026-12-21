package scanning

import (
	"bufio"
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"strings"
)

type ClamAV struct {
	Socket string
}

func (c ClamAV) Scan(ctx context.Context, input io.Reader) (bool, error) {
	if c.Socket == "" {
		return false, fmt.Errorf("clamav socket is required")
	}
	conn, err := (&net.Dialer{}).DialContext(ctx, "unix", c.Socket)
	if err != nil {
		return false, err
	}
	defer func() { _ = conn.Close() }()
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	if _, err := io.WriteString(conn, "zINSTREAM\x00"); err != nil {
		return false, err
	}
	buffer := make([]byte, 64<<10)
	var header [4]byte
	for {
		n, readErr := input.Read(buffer)
		if n > 0 {
			binary.BigEndian.PutUint32(header[:], uint32(n))
			if _, err := conn.Write(header[:]); err != nil {
				return false, err
			}
			if _, err := conn.Write(buffer[:n]); err != nil {
				return false, err
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return false, readErr
		}
	}
	if _, err := conn.Write([]byte{0, 0, 0, 0}); err != nil {
		return false, err
	}
	reply, err := bufio.NewReader(io.LimitReader(conn, 4096)).ReadString(0)
	if err != nil {
		return false, err
	}
	reply = strings.TrimSuffix(reply, "\x00")
	switch {
	case reply == "stream: OK":
		return false, nil
	case strings.HasPrefix(reply, "stream: ") && strings.HasSuffix(reply, " FOUND"):
		return true, nil
	default:
		return false, fmt.Errorf("clamav scan did not complete")
	}
}
