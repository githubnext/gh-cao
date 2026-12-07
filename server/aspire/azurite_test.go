package main

import "testing"

func TestAzuriteEnabled(t *testing.T) {
	for value, want := range map[string]bool{"": false, "false": false, "true": true} {
		got, err := azuriteEnabled(func(string) string { return value })
		if err != nil || got != want {
			t.Fatalf("CAO_ASPIRE_AZURITE=%q: got %v, %v; want %v", value, got, err, want)
		}
	}
	if _, err := azuriteEnabled(func(string) string { return "1" }); err == nil {
		t.Fatal("ambiguous CAO_ASPIRE_AZURITE value was accepted")
	}
}
