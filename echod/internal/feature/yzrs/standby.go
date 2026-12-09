//go:build !dot && !spot

package yzrs

import (
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"

	"github.com/HuskerMinion/techo5/echod/internal/layout"
	core "github.com/HuskerMinion/techo5/echod/internal/yzrs"
)

// Standby (2026-12-09): a switch on the VOICE tab that keeps the screen dark
// until it is tapped. The display treats standby as night (display/yzrs.go), so
// the night's own rules apply: the backlight goes out after a quiet while, a tap
// on the dark panel only lights it, and it goes out again after the same while.
// Nothing else lights it, by the owner's choice: not a turn, not a reply, not a
// printer event. The choice lives in its own small file and survives restarts.
type standbySettings struct {
	On bool `json:"on"`
}

var (
	standbyFile = filepath.Join(layout.StateDir, "yzrs-standby.json")
	standbyOn   atomic.Bool
	standbyLoad sync.Once
)

func loadStandby() standbySettings {
	var s standbySettings
	raw, err := os.ReadFile(standbyFile)
	if err == nil && json.Unmarshal(raw, &s) != nil {
		slog.Warn("yzrs standby setting unreadable, standby off")
		s = standbySettings{}
	}
	return s
}

func saveStandby(s standbySettings) error {
	raw, err := json.Marshal(s)
	if err != nil {
		return err
	}
	tmp := standbyFile + ".tmp"
	if err := os.WriteFile(tmp, raw, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, standbyFile)
}

// StandbyOn reports whether the screen is kept dark until tapped.
func (f *Feature) StandbyOn() bool {
	standbyLoad.Do(func() { standbyOn.Store(loadStandby().On) })
	return standbyOn.Load()
}

// ToggleStandby switches standby from the VOICE tab and keeps the choice across
// restarts.
func (f *Feature) ToggleStandby() {
	s := standbySettings{On: !f.StandbyOn()}
	standbyOn.Store(s.On)
	if err := saveStandby(s); err != nil {
		slog.Warn("yzrs standby setting not saved")
	}
	slog.Info("yzrs standby switched", "on", s.On)
}

// TapStandby switches standby when a tap on the tab on screen is on its switch.
func (f *Feature) TapStandby(x, y int) bool {
	f.mu.RLock()
	mode := f.mode
	f.mu.RUnlock()
	if !core.StandbyToggleAt(mode, x, y) {
		return false
	}
	f.ToggleStandby()
	return true
}
