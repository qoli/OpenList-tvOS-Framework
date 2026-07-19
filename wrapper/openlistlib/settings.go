// SPDX-License-Identifier: AGPL-3.0-or-later
// Derived from OpenList-Mobile at 04f7dbbcd03dbf440750c9a7cb83c12b26a338f2.

package openlistlib

import "github.com/OpenListTeam/OpenList/v4/cmd/flags"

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
