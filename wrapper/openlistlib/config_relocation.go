// SPDX-License-Identifier: AGPL-3.0-or-later

package openlistlib

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/OpenListTeam/OpenList/v4/cmd/flags"
)

var persistedPathFields = [][]string{
	{"temp_dir"},
	{"database", "db_file"},
	{"bleve_dir"},
	{"log", "name"},
	{"dist_dir"},
	{"scheme", "cert_file"},
	{"scheme", "key_file"},
	{"scheme", "unix_file"},
}

// relocateDataContainerConfig keeps sandbox-internal paths valid when tvOS
// assigns the app a new data-container UUID while preserving its data.
func relocateDataContainerConfig() error {
	currentContainer := dataContainerRoot(flags.DataDir)
	if currentContainer == "" {
		return nil
	}

	configPath := flags.ConfigPath
	if configPath == "" {
		configPath = filepath.Join(flags.DataDir, "config.json")
	}
	configBody, err := os.ReadFile(configPath)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("openlistlib: read configuration for data-container relocation: %w", err)
	}

	relocatedBody, changed, err := relocatePersistedPaths(configBody, currentContainer)
	if err != nil {
		return fmt.Errorf("openlistlib: inspect configuration for data-container relocation: %w", err)
	}
	if !changed {
		return nil
	}

	info, err := os.Stat(configPath)
	if err != nil {
		return fmt.Errorf("openlistlib: stat configuration for data-container relocation: %w", err)
	}
	temporaryFile, err := os.CreateTemp(filepath.Dir(configPath), ".config-relocation-*")
	if err != nil {
		return fmt.Errorf("openlistlib: create relocated configuration: %w", err)
	}
	temporaryPath := temporaryFile.Name()
	defer os.Remove(temporaryPath)

	closeWithError := func(cause error) error {
		if closeErr := temporaryFile.Close(); cause == nil {
			cause = closeErr
		}
		return cause
	}
	if err := temporaryFile.Chmod(info.Mode().Perm()); err != nil {
		return fmt.Errorf("openlistlib: preserve relocated configuration permissions: %w", closeWithError(err))
	}
	if _, err := temporaryFile.Write(relocatedBody); err != nil {
		return fmt.Errorf("openlistlib: write relocated configuration: %w", closeWithError(err))
	}
	if err := temporaryFile.Sync(); err != nil {
		return fmt.Errorf("openlistlib: sync relocated configuration: %w", closeWithError(err))
	}
	if err := temporaryFile.Close(); err != nil {
		return fmt.Errorf("openlistlib: close relocated configuration: %w", err)
	}
	if err := os.Rename(temporaryPath, configPath); err != nil {
		return fmt.Errorf("openlistlib: install relocated configuration: %w", err)
	}
	return nil
}

func relocatePersistedPaths(configBody []byte, currentContainer string) ([]byte, bool, error) {
	var config map[string]any
	decoder := json.NewDecoder(bytes.NewReader(configBody))
	decoder.UseNumber()
	if err := decoder.Decode(&config); err != nil {
		return nil, false, err
	}

	changed := false
	for _, fieldPath := range persistedPathFields {
		value, ok := nestedString(config, fieldPath)
		if !ok || value == "" {
			continue
		}
		previousContainer := dataContainerRoot(value)
		if previousContainer == "" || previousContainer == currentContainer {
			continue
		}
		relativePath, err := filepath.Rel(previousContainer, filepath.Clean(value))
		if err != nil || relativePath == ".." || strings.HasPrefix(relativePath, ".."+string(filepath.Separator)) {
			continue
		}
		setNestedString(config, fieldPath, filepath.Join(currentContainer, relativePath))
		changed = true
	}
	if !changed {
		return configBody, false, nil
	}

	relocatedBody, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return nil, false, err
	}
	return relocatedBody, true, nil
}

func dataContainerRoot(path string) string {
	const marker = "/var/mobile/Containers/Data/Application/"
	cleanPath := filepath.Clean(path)
	markerIndex := strings.Index(cleanPath, marker)
	if markerIndex < 0 {
		return ""
	}
	identifierStart := markerIndex + len(marker)
	remainingPath := cleanPath[identifierStart:]
	identifierEnd := strings.IndexRune(remainingPath, filepath.Separator)
	if identifierEnd < 0 {
		identifierEnd = len(remainingPath)
	}
	if identifierEnd == 0 {
		return ""
	}
	identifier := remainingPath[:identifierEnd]
	if !isDataContainerIdentifier(identifier) {
		return ""
	}
	return cleanPath[:identifierStart+identifierEnd]
}

func isDataContainerIdentifier(identifier string) bool {
	if len(identifier) != 36 {
		return false
	}
	for index, character := range identifier {
		switch index {
		case 8, 13, 18, 23:
			if character != '-' {
				return false
			}
		default:
			if !strings.ContainsRune("0123456789abcdefABCDEF", character) {
				return false
			}
		}
	}
	return true
}

func nestedString(config map[string]any, fieldPath []string) (string, bool) {
	var current any = config
	for _, key := range fieldPath {
		object, ok := current.(map[string]any)
		if !ok {
			return "", false
		}
		current, ok = object[key]
		if !ok {
			return "", false
		}
	}
	value, ok := current.(string)
	return value, ok
}

func setNestedString(config map[string]any, fieldPath []string, value string) {
	current := config
	for _, key := range fieldPath[:len(fieldPath)-1] {
		current = current[key].(map[string]any)
	}
	current[fieldPath[len(fieldPath)-1]] = value
}
