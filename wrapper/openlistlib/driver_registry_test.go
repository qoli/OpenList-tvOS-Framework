// SPDX-License-Identifier: AGPL-3.0-or-later

package openlistlib

import (
	"testing"

	archiveTool "github.com/OpenListTeam/OpenList/v4/internal/archive/tool"
	"github.com/OpenListTeam/OpenList/v4/internal/op"
)

func TestCompleteDriverRegistry(t *testing.T) {
	drivers := op.GetDriverInfoMap()
	t.Logf("registered OpenList storage drivers: %d", len(drivers))
	if len(drivers) < 80 {
		t.Fatalf("expected the complete OpenList driver registry, got %d drivers", len(drivers))
	}

	for _, name := range []string{"Local", "S3", "WebDav", "Onedrive"} {
		if _, ok := drivers[name]; !ok {
			t.Errorf("expected %s in the complete OpenList driver registry", name)
		}
	}
}

func TestCompleteArchiveRegistry(t *testing.T) {
	archiveTools := archiveTool.Tools
	t.Logf("registered OpenList archive extensions: %d", len(archiveTools))
	if len(archiveTools) == 0 {
		t.Fatal("expected the complete OpenList archive registry, got no extensions")
	}

	for _, extension := range []string{".zip", ".rar", ".7z", ".iso", ".tar"} {
		if _, ok := archiveTools[extension]; !ok {
			t.Errorf("expected %s in the complete OpenList archive registry", extension)
		}
	}
}
