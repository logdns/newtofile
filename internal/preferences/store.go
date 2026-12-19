package preferences

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"

	"newtofile/internal/appui"
)

const maxPreferencesBytes = 64 * 1024

func Load(path string, defaults appui.Preferences) (appui.Preferences, error) {
	file, err := os.Open(path)
	if os.IsNotExist(err) {
		return defaults, nil
	}
	if err != nil {
		return defaults, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxPreferencesBytes+1))
	if err != nil {
		return defaults, err
	}
	if len(data) > maxPreferencesBytes {
		return defaults, errors.New("preferences exceed size limit")
	}
	result := defaults
	if err := json.Unmarshal(data, &result); err != nil {
		return defaults, err
	}
	if !filepath.IsAbs(result.Directory) || strings.ContainsRune(result.Directory, 0) {
		result.Directory = defaults.Directory
	}
	if result.Appearance < 0 || result.Appearance > 2 {
		result.Appearance = 0
	}
	return result, nil
}

func Save(path string, preferences appui.Preferences) error {
	data, err := json.MarshalIndent(preferences, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".preferences-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
