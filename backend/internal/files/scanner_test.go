package files

import (
	"context"
	"strings"
	"testing"
)

func TestSignatureVirusScannerDetectsEICAR(t *testing.T) {
	scanner := NewSignatureVirusScanner()

	clean, err := scanner.Scan(context.Background(), strings.NewReader(eicarSignature))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if clean {
		t.Fatal("expected EICAR signature to be detected")
	}
}

func TestSignatureVirusScannerAllowsCleanContent(t *testing.T) {
	scanner := NewSignatureVirusScanner()

	clean, err := scanner.Scan(context.Background(), strings.NewReader("ordinary vendor document content"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !clean {
		t.Fatal("expected clean content")
	}
}
