// SPDX-License-Identifier: AGPL-3.0-or-later
// Derived from OpenList-Mobile at 04f7dbbcd03dbf440750c9a7cb83c12b26a338f2.

package openlistlib

import (
	"errors"
	"fmt"

	"github.com/OpenListTeam/OpenList/v4/cmd/flags"
	"github.com/OpenListTeam/OpenList/v4/internal/conf"
	"github.com/OpenListTeam/OpenList/v4/internal/db"
	"github.com/OpenListTeam/OpenList/v4/internal/op"
	"github.com/OpenListTeam/OpenList/v4/internal/setting"
	"gorm.io/gorm"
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

// SetConfigNoPrefix controls whether OpenList reads configuration environment
// variables without the normal OPENLIST_ prefix.
func SetConfigNoPrefix(enabled bool) {
	flags.NoPrefix = enabled
}

// SetConfigInitialAdminPassword sets the password used only if Init creates a
// previously absent administrator. It must be called before Init.
func SetConfigInitialAdminPassword(password string) error {
	if password == "" {
		return errors.New("openlistlib: initial admin password is required")
	}
	lifecycleMu.Lock()
	defer lifecycleMu.Unlock()
	if initialized {
		return errors.New("openlistlib: initial admin password must be configured before Init")
	}
	initialAdminPassword = password
	return nil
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

// GetInternalAPIToken returns OpenList's current private API token. It must be
// called after Init and the returned value must not be logged or persisted.
func GetInternalAPIToken() (string, error) {
	lifecycleMu.Lock()
	defer lifecycleMu.Unlock()
	if !initialized {
		return "", errors.New("openlistlib: internal API token requires successful Init")
	}
	token := setting.GetStr(conf.Token)
	if token == "" {
		return "", errors.New("openlistlib: internal API token is empty")
	}
	return token, nil
}

// ResetAdminCredentials atomically updates the administrator username and
// password without changing 2FA, users, storages, or other OpenList settings.
func ResetAdminCredentials(username string, password string) error {
	if username == "" {
		return errors.New("openlistlib: admin username is required")
	}
	if password == "" {
		return errors.New("openlistlib: admin password is required")
	}

	lifecycleMu.Lock()
	defer lifecycleMu.Unlock()
	if !initialized {
		return errors.New("openlistlib: reset admin credentials requires successful Init")
	}

	admin, err := op.GetAdmin()
	if err != nil {
		return fmt.Errorf("openlistlib: get admin: %w", err)
	}
	existing, err := db.GetUserByName(username)
	if err == nil && existing.ID != admin.ID {
		return fmt.Errorf("openlistlib: username %q belongs to another user", username)
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return fmt.Errorf("openlistlib: check admin username: %w", err)
	}

	updated := *admin
	updated.Username = username
	updated.SetPassword(password)
	if updated.PwdTS <= admin.PwdTS {
		updated.PwdTS = admin.PwdTS + 1
	}
	if err := op.UpdateUser(&updated); err != nil {
		return fmt.Errorf("openlistlib: reset admin credentials: %w", err)
	}
	return nil
}

// ForceDBSync checkpoints the SQLite WAL into the main database file.
func ForceDBSync() error {
	lifecycleMu.Lock()
	defer lifecycleMu.Unlock()
	if !initialized {
		return errors.New("openlistlib: database sync requires successful Init")
	}
	gormDB := db.GetDb()
	if gormDB == nil {
		return errors.New("openlistlib: database is unavailable")
	}
	sqlDB, err := gormDB.DB()
	if err != nil {
		return fmt.Errorf("openlistlib: get database connection: %w", err)
	}
	if _, err := sqlDB.Exec("PRAGMA wal_checkpoint(TRUNCATE)"); err != nil {
		return fmt.Errorf("openlistlib: checkpoint SQLite WAL: %w", err)
	}
	return nil
}
