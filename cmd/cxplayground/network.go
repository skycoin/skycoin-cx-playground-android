package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/0magnet/gio/app"

	"github.com/skycoin/skycoin-cx-playground-android/programloader"
	"github.com/skycoin/skycoin-cx-playground-android/textform"
)

// networkSettingsFile holds whether programs from the network may run.
const networkSettingsFile = "network-settings.txt"

var errNetworkProgramsOff = errors.New("programs from the network are off, so nothing was fetched. Turn them on in settings, on the list of apps")

// networkKind reports whether an app of this kind gets its program from the
// network instead of the bundle.
func networkKind(kind string) bool {
	switch kind {
	case fetchKind, programsKind, subscribeKind, thinKind, programloader.Kind:
		return true
	}
	return false
}

// networkProgramsRead returns whether the user turned programs from the
// network on. They are off when the file is missing or cannot be read.
func networkProgramsRead(dir string) (bool, error) {
	b, err := os.ReadFile(filepath.Join(dir, networkSettingsFile))
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	d, err := textform.Parse(string(b))
	if err != nil {
		return false, err
	}
	section, found := d.Section("network")
	if !found {
		return false, fmt.Errorf("%s: no [network] section", networkSettingsFile)
	}
	keys, err := section.Keys("programs")
	if err != nil {
		return false, err
	}
	return keys["programs"] == "on", nil
}

func networkProgramsWrite(dir string, on bool) error {
	value := "off"
	if on {
		value = "on"
	}
	var w textform.Writer
	w.Comment("Whether CX programs from the network may run.")
	w.Section("network")
	w.Key("programs", value)
	return os.WriteFile(filepath.Join(dir, networkSettingsFile), w.Bytes(), 0o600)
}

// networkProgramsOn reads the setting before each run. The emulator tests
// turn it on with a property, in test mode only.
func (u *ui) networkProgramsOn() bool {
	if u.test.networkPrograms {
		return true
	}
	dir, err := app.DataDir()
	if err != nil {
		log.Printf("cxplayground: %v", err)
		return false
	}
	on, err := networkProgramsRead(dir)
	if err != nil {
		log.Printf("cxplayground: %v", err)
	}
	return on
}
