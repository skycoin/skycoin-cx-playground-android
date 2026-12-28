package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/skycoin/skycoin-cx-playground-android/modelbackend"
)

// TestFunctionalNetworkProgramsSetting starts with the files dir of an
// older version, which has no network settings: programs from the network
// are off, the user turns them on and off, a broken file means off, and the
// model settings keep their bytes.
func TestFunctionalNetworkProgramsSetting(t *testing.T) {
	dir := t.TempDir()
	want := modelbackend.Settings{Provider: modelbackend.ProviderAnthropic, Key: "k", Model: "m"}
	if err := modelbackend.SettingsWrite(dir, want); err != nil {
		t.Fatal(err)
	}
	if on, err := networkProgramsRead(dir); on || err != nil {
		t.Fatalf("without a file: on=%t err=%v, want off", on, err)
	}
	for _, set := range []bool{true, false} {
		if err := networkProgramsWrite(dir, set); err != nil {
			t.Fatal(err)
		}
		if on, err := networkProgramsRead(dir); on != set || err != nil {
			t.Fatalf("read on=%t err=%v after writing %t", on, err, set)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, networkSettingsFile), []byte("programs on"), 0o600); err != nil {
		t.Fatal(err)
	}
	if on, err := networkProgramsRead(dir); on || err == nil {
		t.Fatalf("a broken file: on=%t err=%v, want off and an error", on, err)
	}
	if got, err := modelbackend.SettingsRead(dir); got != want || err != nil {
		t.Fatalf("model settings changed: %v %v", got.Summary(), err)
	}
}

// TestFunctionalNetworkKinds names every app kind that gets its program
// from the network, and the kinds of the bundle, which are not.
func TestFunctionalNetworkKinds(t *testing.T) {
	for _, kind := range []string{"fetch", "programs", "subscribe", "thin", "loader"} {
		if !networkKind(kind) {
			t.Errorf("kind %s runs programs from the network and is not listed", kind)
		}
	}
	for _, kind := range []string{"", "gfx", "console", "benchmark", terminalKind} {
		if networkKind(kind) {
			t.Errorf("kind %q runs from the bundle and is listed as network", kind)
		}
	}
}
