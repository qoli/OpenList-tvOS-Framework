// SPDX-License-Identifier: AGPL-3.0-or-later
// Derived from OpenList-Mobile at 04f7dbbcd03dbf440750c9a7cb83c12b26a338f2.

package openlistlib

import (
	"errors"
	"time"

	// The wrapper invokes bootstrap directly, so it must link the normal cmd
	// entrypoint's complete storage-driver registry itself.
	_ "github.com/OpenListTeam/OpenList/v4/drivers"
	"github.com/OpenListTeam/OpenList/v4/internal/bootstrap"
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
}

var startFailedHookUUID string
var shutdownHookUUID string

// Init configures lifecycle hooks and log forwarding. Callers must provide
// non-nil Event and LogCallback implementations.
func Init(event Event, callback LogCallback) error {
	if event == nil {
		return errors.New("openlistlib: event callback is required")
	}
	if callback == nil {
		return errors.New("openlistlib: log callback is required")
	}
	if startFailedHookUUID != "" {
		bootstrap.RemoveEndpointStartFailedHook(startFailedHookUUID)
		startFailedHookUUID = ""
	}
	if shutdownHookUUID != "" {
		bootstrap.RemoveEndpointShutdownHook(shutdownHookUUID)
		shutdownHookUUID = ""
	}

	bootstrap.Init()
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
