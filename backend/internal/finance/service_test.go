package finance

import "testing"

func TestRoundMoney(t *testing.T) {
	if got := roundMoney(10.129); got != 10.13 {
		t.Fatalf("expected 10.13, got %f", got)
	}
}

func TestMapPostingStatusToEvent(t *testing.T) {
	if got := mapPostingStatusToEvent("posted"); got != "sent" {
		t.Fatalf("expected sent, got %s", got)
	}
	if got := mapPostingStatusToEvent("failed"); got != "failed" {
		t.Fatalf("expected failed, got %s", got)
	}
}

func TestParseDateRejectsInvalidFormat(t *testing.T) {
	if _, err := parseDate("01-06-2026"); err == nil {
		t.Fatal("expected invalid date format error")
	}
}
