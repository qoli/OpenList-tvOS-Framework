package openlistlib

import (
	"strings"
	"testing"
)

func TestVerifyHostnameResolutionRejectsEmptyHostname(t *testing.T) {
	err := VerifyHostnameResolution(" \n\t ")
	if err == nil {
		t.Fatal("expected an empty hostname to fail")
	}
	if !strings.Contains(err.Error(), "non-empty hostname") {
		t.Fatalf("unexpected empty-hostname error: %v", err)
	}
}
