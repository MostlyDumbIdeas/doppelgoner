package main

import (
	"strings"
	"testing"
)

func TestVersion(t *testing.T) {
	v := Version()
	if v == "" {
		t.Error("Version() returned empty string")
	}
}

func TestFullVersion(t *testing.T) {
	fv := FullVersion()
	if fv == "" {
		t.Error("FullVersion() returned empty string")
	}

	if !strings.Contains(fv, Version()) {
		t.Errorf("FullVersion() = %q does not contain Version() = %q", fv, Version())
	}

	if !strings.Contains(fv, "built") {
		t.Errorf("FullVersion() = %q does not contain 'built'", fv)
	}
}
