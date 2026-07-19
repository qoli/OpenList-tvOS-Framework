// SPDX-License-Identifier: AGPL-3.0-or-later
// Derived from OpenList-Mobile at 04f7dbbcd03dbf440750c9a7cb83c12b26a338f2.

package internal

import log "github.com/sirupsen/logrus"

// MyFormatter forwards log entries to the required mobile callback.
type MyFormatter struct {
	log.Formatter
	OnLog func(entry *log.Entry)
}

func (formatter *MyFormatter) Format(entry *log.Entry) ([]byte, error) {
	formatter.OnLog(entry)
	return nil, nil
}
