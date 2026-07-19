// SPDX-License-Identifier: AGPL-3.0-or-later
// Derived from OpenList-Mobile at 04f7dbbcd03dbf440750c9a7cb83c12b26a338f2.

package openlistlib

import (
	"errors"
	"fmt"

	"github.com/OpenListTeam/OpenList/v4/cmd/flags"
	"github.com/OpenListTeam/OpenList/v4/internal/op"
)

// SetConfigData sets the OpenList data directory before Init is called.
func SetConfigData(path string) {
	flags.DataDir = path
}

// SetConfigLogStd controls whether OpenList logs to standard output.
func SetConfigLogStd(enabled bool) {
	flags.LogStd = enabled
}

// SetConfigDebug controls OpenList debug logging.
func SetConfigDebug(enabled bool) {
	flags.Debug = enabled
}

// SetConfigNoPrefix controls OpenList log prefixes.
func SetConfigNoPrefix(enabled bool) {
	flags.NoPrefix = enabled
}

// GetAdminUsername returns the initialized OpenList administrator username.
// It must be called after Init succeeds.
func GetAdminUsername() (string, error) {
	admin, err := op.GetAdmin()
	if err != nil {
		return "", fmt.Errorf("openlistlib: get admin: %w", err)
	}
	if admin.Username == "" {
		return "", errors.New("openlistlib: admin username is empty")
	}
	return admin.Username, nil
}

// SetAdminPassword updates the initialized OpenList administrator password.
// It must be called after Init succeeds and before Start is recommended.
func SetAdminPassword(password string) error {
	if password == "" {
		return errors.New("openlistlib: admin password is required")
	}

	admin, err := op.GetAdmin()
	if err != nil {
		return fmt.Errorf("openlistlib: get admin: %w", err)
	}
	admin.SetPassword(password)
	if err := op.UpdateUser(admin); err != nil {
		return fmt.Errorf("openlistlib: update admin password: %w", err)
	}
	return nil
}
