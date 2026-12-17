package ui

import (
	"encoding/json"
	"os"
	"path/filepath"
)

const (
	prefsFilePerm = 0o600
	prefsDirPerm  = 0o750
	prefsName     = "ui.json"
)

// prefsFile is the small settings file that keeps the theme and pane widths
// between runs. A zero width means that pane still uses its default.
type prefsFile struct {
	Theme    string `json:"theme"`
	SidebarW int    `json:"sidebar_w,omitempty"`
	DetailW  int    `json:"detail_w,omitempty"`
}

// themePath returns the preference file path, or "" when no config directory
// is available.
func themePath(dataDir string) string {
	if dataDir == "" {
		dir, err := os.UserConfigDir()
		if err != nil {
			return ""
		}

		dataDir = filepath.Join(dir, "ownframe", "git-client")
	}

	return filepath.Join(dataDir, prefsName)
}

// readPrefs loads the settings file. A missing or malformed file is not ok.
func readPrefs(path string) (prefsFile, bool) {
	if path == "" {
		return prefsFile{}, false
	}

	data, err := os.ReadFile(path) //nolint:gosec // reason: ui.json is under the user config dir or a test temp dir
	if err != nil {
		return prefsFile{}, false
	}

	var p prefsFile
	if err := json.Unmarshal(data, &p); err != nil {
		return prefsFile{}, false
	}

	return p, true
}

// readTheme loads the stored theme. A missing or malformed file means default.
func readTheme(path string) (string, bool) {
	p, ok := readPrefs(path)
	if !ok {
		return "", false
	}

	if p.Theme != themeLightName && p.Theme != themeDarkName {
		return "", false
	}

	return p.Theme, true
}

// writePrefs replaces the settings file. An empty path is a no-op.
func writePrefs(path string, p prefsFile) error {
	if path == "" {
		return nil
	}

	if err := os.MkdirAll(filepath.Dir(path), prefsDirPerm); err != nil {
		return err
	}

	data, err := json.Marshal(p)
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, prefsFilePerm)
}

// writeTheme stores the theme choice and keeps any saved pane widths.
func writeTheme(path, theme string) error {
	p, _ := readPrefs(path)
	p.Theme = theme

	return writePrefs(path, p)
}

// writeWidths stores the pane widths and keeps the saved theme.
func writeWidths(path string, sidebarW, detailW int) error {
	p, _ := readPrefs(path)
	p.SidebarW = sidebarW
	p.DetailW = detailW

	return writePrefs(path, p)
}
