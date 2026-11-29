// Copyright 2026 Kirill Scherba. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// settings.go — what a person turned on in this module.
//
// One switch for now: the rhythm (plan of the day, weekly review, monthly cleanup). It lives in the
// module's own settings folder, so "remove the module with its settings" takes it away too.
package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
)

// settingsFile is the file next to deeds.json.
func (a *app) settingsFile() string { return filepath.Join(a.settings, "settings.json") }

// moduleSettings is the file's shape.
type moduleSettings struct {
	// Review turns the three scheduled tasks on. Default true: a list of goals without a rhythm is a
	// list nobody reads.
	Review *bool `json:"review,omitempty"`
}

var settingsMu sync.Mutex

// loadSettings reads the file; a missing or broken file means the defaults.
func (a *app) loadSettings() {
	settingsMu.Lock()
	defer settingsMu.Unlock()
	a.review = true
	data, err := os.ReadFile(a.settingsFile())
	if err != nil {
		return
	}
	var s moduleSettings
	if err := json.Unmarshal(data, &s); err != nil {
		return
	}
	if s.Review != nil {
		a.review = *s.Review
	}
}

// reviewEnabled answers the switch.
func (a *app) reviewEnabled() bool { return a.review }

// setReview stores the switch.
func (a *app) setReview(on bool) error {
	settingsMu.Lock()
	a.review = on
	settingsMu.Unlock()
	if err := os.MkdirAll(a.settings, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(moduleSettings{Review: &on}, "", "  ")
	if err != nil {
		return err
	}
	tmp := a.settingsFile() + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, a.settingsFile())
}
