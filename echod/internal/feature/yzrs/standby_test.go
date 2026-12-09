//go:build !dot && !spot

package yzrs

import (
	"os"
	"path/filepath"
	"sync"
	"testing"

	core "github.com/HuskerMinion/techo5/echod/internal/yzrs"
)

// Standby is off by default, survives a restart, and a bad file means off.
func TestStandbySettings(t *testing.T) {
	old := standbyFile
	standbyFile = filepath.Join(t.TempDir(), "yzrs-standby.json")
	defer func() { standbyFile = old; standbyOn.Store(false); standbyLoad = sync.Once{} }()
	standbyLoad = sync.Once{}
	f := &Feature{}
	if f.StandbyOn() || loadStandby().On {
		t.Fatal("standby on by default")
	}
	f.ToggleStandby()
	if !f.StandbyOn() || !loadStandby().On {
		t.Fatal("on not kept")
	}
	// A restart reads the file again.
	standbyOn.Store(false)
	standbyLoad = sync.Once{}
	if !f.StandbyOn() {
		t.Fatal("on lost over a restart")
	}
	f.ToggleStandby()
	if f.StandbyOn() || loadStandby().On {
		t.Fatal("off not kept")
	}
	if err := os.WriteFile(standbyFile, []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	if loadStandby().On {
		t.Fatal("a bad file turned standby on")
	}
}

// Only a tap on the switch of the VOICE tab turns it.
func TestTapStandby(t *testing.T) {
	old := standbyFile
	standbyFile = filepath.Join(t.TempDir(), "yzrs-standby.json")
	defer func() { standbyFile = old; standbyOn.Store(false); standbyLoad = sync.Once{} }()
	standbyLoad = sync.Once{}
	f := &Feature{}
	f.mode = core.ModeClock
	if f.TapStandby(700, 280) || f.StandbyOn() {
		t.Fatal("turned from CLOCK")
	}
	f.mode = core.ModeVoice
	if f.TapStandby(300, 280) || f.StandbyOn() {
		t.Fatal("turned off the switch")
	}
	if !f.TapStandby(700, 280) || !f.StandbyOn() {
		t.Fatal("tap on the switch did not turn it")
	}
}
