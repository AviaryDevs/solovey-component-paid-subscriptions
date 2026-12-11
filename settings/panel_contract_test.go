//go:build !minimal

package settings

import (
	"encoding/json"
	"os"
	"slices"
	"sort"
	"testing"
)

func TestManifestDurableSettingsMatchRuntimeOwnership(t *testing.T) {
	raw, err := os.ReadFile("../component.json")
	if err != nil {
		t.Fatal(err)
	}
	var componentManifest struct {
		Database struct {
			Tables, Settings, Secrets []string
		}
	}
	if err := json.Unmarshal(raw, &componentManifest); err != nil {
		t.Fatal(err)
	}
	wantTables := []string{"paidsub_bindings", "paidsub_invoice_cancellations", "paidsub_provider_cursors", "payment_orders", "tariffs"}
	if !slices.Equal(componentManifest.Database.Tables, wantTables) {
		t.Fatalf("manifest tables = %v, runtime ownership = %v", componentManifest.Database.Tables, wantTables)
	}
	secrets := EncryptedKeys()
	wantSecrets := make([]string, 0, len(secrets))
	for key := range secrets {
		wantSecrets = append(wantSecrets, key)
	}
	wantSettings := make([]string, 0, len(Defaults())-len(secrets))
	for key := range Defaults() {
		if _, secret := secrets[key]; !secret {
			wantSettings = append(wantSettings, key)
		}
	}
	sort.Strings(wantSecrets)
	sort.Strings(wantSettings)
	if !slices.Equal(componentManifest.Database.Secrets, wantSecrets) {
		t.Fatalf("manifest secrets = %v, runtime ownership = %v", componentManifest.Database.Secrets, wantSecrets)
	}
	if !slices.Equal(componentManifest.Database.Settings, wantSettings) {
		t.Fatalf("manifest settings = %v, runtime ownership = %v", componentManifest.Database.Settings, wantSettings)
	}
}

func TestPaidSubClientCapCannotDisableAutoRegisterProtection(t *testing.T) {
	if err := Validate(MaxClientsKey, "0", ""); err == nil {
		t.Fatal("paidSubMaxClients accepted a disabled client cap")
	}
}
