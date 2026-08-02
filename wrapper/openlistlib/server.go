// SPDX-License-Identifier: AGPL-3.0-or-later
// Derived from OpenList-Mobile at 04f7dbbcd03dbf440750c9a7cb83c12b26a338f2.

package openlistlib

import (
	"errors"
	"fmt"
	"os"
	"sync"
	"time"

	// The wrapper invokes bootstrap directly, so it must link the normal cmd
	// entrypoint's storage-driver and archive registries itself.
	_ "github.com/OpenListTeam/OpenList/v4/drivers"
	_ "github.com/OpenListTeam/OpenList/v4/internal/archive"
	"github.com/OpenListTeam/OpenList/v4/internal/bootstrap"
	"github.com/OpenListTeam/OpenList/v4/internal/conf"
	"github.com/OpenListTeam/OpenList/v4/openlistlib/internal"
	"github.com/OpenListTeam/OpenList/v4/pkg/utils"
	log "github.com/sirupsen/logrus"
)

// LogCallback receives OpenList log events.
type LogCallback interface {
	OnLog(level int16, timestamp int64, message string)
}

// Event receives OpenList lifecycle events.
type Event interface {
	OnStartError(target string, err string)
	OnShutdown(target string)
	OnProcessExit(code int)
	OnPersistenceChanged(revision int64)
}

var startFailedHookUUID string
var shutdownHookUUID string
var lifecycleMu sync.Mutex
var initialized bool
var initialAdminPassword string

// Init configures lifecycle hooks and log forwarding. Callers must provide
// non-nil Event and LogCallback implementations.
func Init(event Event, callback LogCallback) (resultErr error) {
	lifecycleMu.Lock()
	defer lifecycleMu.Unlock()

	if event == nil {
		return errors.New("openlistlib: event callback is required")
	}
	if callback == nil {
		return errors.New("openlistlib: log callback is required")
	}
	if initialized {
		return errors.New("openlistlib: Init may only be called once per process")
	}
	if initialAdminPassword == "" {
		return errors.New("openlistlib: initial admin password must be configured before Init")
	}
	if err := relocateDataContainerConfig(); err != nil {
		return err
	}

	configuredPassword := initialAdminPassword
	initialAdminPassword = ""
	previousPassword, hadPreviousPassword := os.LookupEnv("OPENLIST_ADMIN_PASSWORD")
	if err := os.Setenv("OPENLIST_ADMIN_PASSWORD", configuredPassword); err != nil {
		return fmt.Errorf("openlistlib: set initial admin password environment: %w", err)
	}
	restoreInitialPassword := func() error {
		if hadPreviousPassword {
			if err := os.Setenv("OPENLIST_ADMIN_PASSWORD", previousPassword); err != nil {
				return fmt.Errorf("openlistlib: restore initial admin password environment: %w", err)
			}
			return nil
		}
		if err := os.Unsetenv("OPENLIST_ADMIN_PASSWORD"); err != nil {
			return fmt.Errorf("openlistlib: clear initial admin password environment: %w", err)
		}
		return nil
	}
	defer func() {
		if err := restoreInitialPassword(); err != nil && resultErr == nil {
			resultErr = err
		}
	}()

	if startFailedHookUUID != "" {
		bootstrap.RemoveEndpointStartFailedHook(startFailedHookUUID)
		startFailedHookUUID = ""
	}
	if shutdownHookUUID != "" {
		bootstrap.RemoveEndpointShutdownHook(shutdownHookUUID)
		shutdownHookUUID = ""
	}

	bootstrap.Init()
	initialized = true
	installPersistenceChangeTracking(event)
	startFailedHookUUID = bootstrap.RegisterEndpointStartFailedHook(event.OnStartError)
	shutdownHookUUID = bootstrap.RegisterEndpointShutdownHook(event.OnShutdown)

	if utils.Log == nil {
		return errors.New("openlistlib: utils.Log is nil after bootstrap.Init")
	}
	utils.Log.SetFormatter(&internal.MyFormatter{
		OnLog: func(entry *log.Entry) {
			callback.OnLog(int16(entry.Level), entry.Time.UnixMilli(), entry.Message)
		},
	})
	utils.Log.ExitFunc = event.OnProcessExit
	return nil
}

// ConfigureHTTPListener fixes the embedded HTTP listener at 0.0.0.0:5244.
// It must be called after Init succeeds and before Start.
func ConfigureHTTPListener() error {
	lifecycleMu.Lock()
	defer lifecycleMu.Unlock()

	if !initialized {
		return errors.New("openlistlib: ConfigureHTTPListener requires successful Init")
	}
	if bootstrap.IsRunning("") {
		return errors.New("openlistlib: cannot configure listeners while OpenList is running")
	}
	if conf.Conf == nil {
		return errors.New("openlistlib: OpenList configuration is unavailable")
	}
	conf.Conf.Scheme.Address = "0.0.0.0"
	conf.Conf.Scheme.HttpPort = 5244
	conf.Conf.Scheme.HttpsPort = -1
	conf.Conf.Scheme.ForceHttps = false
	conf.Conf.Scheme.UnixFile = ""
	conf.Conf.Scheme.EnableH3 = false
	conf.Conf.S3.Enable = false
	conf.Conf.FTP.Enable = false
	conf.Conf.SFTP.Enable = false
	if conf.Conf.Scheme.Address != "0.0.0.0" ||
		conf.Conf.Scheme.HttpPort != 5244 ||
		conf.Conf.Scheme.HttpsPort != -1 ||
		conf.Conf.Scheme.ForceHttps ||
		conf.Conf.Scheme.UnixFile != "" ||
		conf.Conf.Scheme.EnableH3 ||
		conf.Conf.S3.Enable ||
		conf.Conf.FTP.Enable ||
		conf.Conf.SFTP.Enable {
		return errors.New("openlistlib: failed to enforce the exclusive HTTP listener 0.0.0.0:5244")
	}
	return nil
}

// IsRunning reports whether OpenList is running for target.
func IsRunning(target string) bool {
	return bootstrap.IsRunning(target)
}

// Start starts OpenList. Lifecycle failures are delivered to Event.
func Start() {
	bootstrap.Start()
}

// Shutdown stops OpenList within timeoutMilliseconds.
func Shutdown(timeoutMilliseconds int64) {
	bootstrap.Shutdown(time.Duration(timeoutMilliseconds) * time.Millisecond)
}
