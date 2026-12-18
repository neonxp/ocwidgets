package server

import (
	"strings"
	"testing"
)

func TestSaasGuards(t *testing.T) {
	SaaS = true
	if _, err := loadBytes("/tmp/.private/neonxp/weather.json", ""); err == nil || !strings.Contains(err.Error(), "saas") {
		t.Fatalf("local file must fail in saas: %v", err)
	}
	if _, err := fetchURL("http://127.0.0.1:1/x.json"); err == nil || !strings.Contains(err.Error(), "forbidden") {
		t.Fatalf("loopback must fail in saas: %v", err)
	}
	SaaS = false
	if _, err := loadBytes("/tmp/.private/neonxp/weather.json", ""); err != nil {
		t.Fatalf("local file must pass locally: %v", err)
	}
}
