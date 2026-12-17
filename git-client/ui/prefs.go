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

// prefsFile is the small settings file that keeps the theme between runs.
type prefsFile struct {
	Theme string `json:"theme"`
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

// readTheme loads the stored theme. A missing or malformed file means default.
func readTheme(path string) (string, bool) {
	if path == "" {
		return "", false
	}

	data, err := os.ReadFile(path) //nolint:gosec // reason: fixed ui.json path under the user config dir or a test temp dir
	if err != nil {
		return "", false
	}

	var p prefsFile
	if err := json.Unmarshal(data, &p); err != nil {
		return "", false
	}

	if p.Theme != themeLightName && p.Theme != themeDarkName {
		return "", false
	}

	return p.Theme, true
}

// writeTheme stores the theme choice for the next launch.
func writeTheme(path, theme string) error {
	if path == "" {
		return nil
	}

	if err := os.MkdirAll(filepath.Dir(path), prefsDirPerm); err != nil {
		return err
	}

	data, err := json.Marshal(prefsFile{Theme: theme})
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, prefsFilePerm)
}
