package main

import "testing"

func TestCredentialSettings(t *testing.T) {
	settings := (&DatabricksPlugin{}).CredentialSettings()
	if len(settings) != 1 || settings[0] != "token" {
		t.Fatalf("unexpected credential settings: %v", settings)
	}
}
