package main

import (
	"encoding/base64"
	"testing"
)

func TestResolveAzurite(t *testing.T) {
	for _, value := range []string{"", "false"} {
		emulator, err := resolveAzurite(func(string) string { return value })
		if err != nil || emulator != nil {
			t.Fatalf("CAO_ASPIRE_AZURITE=%q: got %v, %v; want disabled", value, emulator, err)
		}
	}
	if _, err := resolveAzurite(func(string) string { return "1" }); err == nil {
		t.Fatal("ambiguous CAO_ASPIRE_AZURITE value was accepted")
	}
	first, err := resolveAzurite(func(string) string { return "true" })
	if err != nil || first == nil || first.account != azuriteAccount {
		t.Fatalf("enabled emulator: got %v, %v", first, err)
	}
	key, err := base64.StdEncoding.DecodeString(first.key)
	if err != nil || len(key) != 32 {
		t.Fatalf("account key must be 32 random bytes, got %d bytes (%v)", len(key), err)
	}
	second, _ := resolveAzurite(func(string) string { return "true" })
	if second.key == first.key {
		t.Fatal("account key was reused across runs")
	}
}
