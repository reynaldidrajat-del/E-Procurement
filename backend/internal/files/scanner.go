package files

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"time"
)

const eicarSignature = "X5O!P%@AP[4\\PZX54(P^)7CC)7}$EICAR-STANDARD-ANTIVIRUS-TEST-FILE!$H+H*"

// SignatureVirusScanner performs deterministic local signature checks and can be
// used when an external antivirus daemon is not available.
type SignatureVirusScanner struct {
	signatures [][]byte
}

func NewSignatureVirusScanner() *SignatureVirusScanner {
	return &SignatureVirusScanner{
		signatures: [][]byte{
			[]byte(eicarSignature),
		},
	}
}

func (s *SignatureVirusScanner) Scan(ctx context.Context, reader io.Reader) (bool, error) {
	_ = ctx
	content, err := io.ReadAll(reader)
	if err != nil {
		return false, fmt.Errorf("read scan content: %w", err)
	}
	for _, signature := range s.signatures {
		if bytes.Contains(content, signature) {
			return false, nil
		}
	}
	return true, nil
}

// ClamAVScanner scans files using a ClamAV clamd TCP socket.
type ClamAVScanner struct {
	address string
	timeout time.Duration
}

func NewClamAVScanner(address string, timeout time.Duration) *ClamAVScanner {
	return &ClamAVScanner{address: address, timeout: timeout}
}

func (s *ClamAVScanner) Scan(ctx context.Context, reader io.Reader) (bool, error) {
	if strings.TrimSpace(s.address) == "" {
		return false, errors.New("clamav address is empty")
	}

	var dialer net.Dialer
	conn, err := dialer.DialContext(ctx, "tcp", s.address)
	if err != nil {
		return false, fmt.Errorf("connect clamav: %w", err)
	}
	defer conn.Close()

	if s.timeout > 0 {
		deadline := time.Now().Add(s.timeout)
		_ = conn.SetDeadline(deadline)
	}

	if _, err := io.WriteString(conn, "zINSTREAM\x00"); err != nil {
		return false, fmt.Errorf("start clamav stream: %w", err)
	}

	buf := make([]byte, 32*1024)
	for {
		n, readErr := reader.Read(buf)
		if n > 0 {
			size := []byte{byte(n >> 24), byte(n >> 16), byte(n >> 8), byte(n)}
			if _, err := conn.Write(size); err != nil {
				return false, fmt.Errorf("write clamav chunk size: %w", err)
			}
			if _, err := conn.Write(buf[:n]); err != nil {
				return false, fmt.Errorf("write clamav chunk: %w", err)
			}
		}
		if errors.Is(readErr, io.EOF) {
			break
		}
		if readErr != nil {
			return false, fmt.Errorf("read scan stream: %w", readErr)
		}
	}

	if _, err := conn.Write([]byte{0, 0, 0, 0}); err != nil {
		return false, fmt.Errorf("finish clamav stream: %w", err)
	}

	response, err := bufio.NewReader(conn).ReadString('\x00')
	if err != nil && !errors.Is(err, io.EOF) {
		return false, fmt.Errorf("read clamav response: %w", err)
	}
	response = strings.TrimSpace(strings.TrimRight(response, "\x00"))
	if strings.Contains(response, "FOUND") {
		return false, nil
	}
	if strings.Contains(response, "OK") {
		return true, nil
	}
	return false, fmt.Errorf("unexpected clamav response: %s", response)
}
