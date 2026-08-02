// SPDX-License-Identifier: AGPL-3.0-or-later

package openlistlib

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/OpenListTeam/OpenList/v4/internal/conf"
	"github.com/OpenListTeam/OpenList/v4/internal/db"
	"github.com/OpenListTeam/OpenList/v4/internal/model"
	"github.com/OpenListTeam/OpenList/v4/internal/op"
)

func TestPersistenceStateRoundTripAcrossFreshDatabase(t *testing.T) {
	const phaseEnvironment = "OPENLIST_TVOS_PERSISTENCE_PHASE"
	const rootEnvironment = "OPENLIST_TVOS_PERSISTENCE_ROOT"
	phase := os.Getenv(phaseEnvironment)
	if phase == "" {
		root := t.TempDir()
		for _, childPhase := range []string{"export", "import"} {
			command := exec.Command(os.Args[0], "-test.run=^TestPersistenceStateRoundTripAcrossFreshDatabase$")
			command.Env = append(os.Environ(), phaseEnvironment+"="+childPhase, rootEnvironment+"="+root)
			output, err := command.CombinedOutput()
			if err != nil {
				t.Fatalf("persistence %s phase failed: %v\n%s", childPhase, err, output)
			}
			for _, secret := range []string{"persisted-password", "refresh-secret", "persisted-hash"} {
				if stringContains(string(output), secret) {
					t.Fatalf("persistence %s phase exposed secret material", childPhase)
				}
			}
		}
		return
	}

	root := os.Getenv(rootEnvironment)
	if root == "" {
		t.Fatal("persistence child is missing its root directory")
	}
	dataDirectory := filepath.Join(root, phase)
	if err := os.MkdirAll(dataDirectory, 0o700); err != nil {
		t.Fatalf("create phase directory: %v", err)
	}
	SetConfigData(dataDirectory)
	SetConfigLogStd(false)
	SetConfigDebug(false)
	SetConfigNoPrefix(false)
	if err := SetConfigInitialAdminPassword("bootstrap-password"); err != nil {
		t.Fatalf("SetConfigInitialAdminPassword: %v", err)
	}
	if err := Init(contractEvent{}, contractLogCallback{}); err != nil {
		t.Fatalf("Init: %v", err)
	}

	statePath := filepath.Join(root, "state.json")
	switch phase {
	case "export":
		if err := ResetAdminCredentials("owner", "persisted-password"); err != nil {
			t.Fatalf("ResetAdminCredentials: %v", err)
		}
		admin, err := op.GetAdmin()
		if err != nil {
			t.Fatalf("GetAdmin: %v", err)
		}
		admin.PwdHash = "persisted-hash"
		admin.Salt = "persisted-salt"
		admin.Authn = `[{"credential":"opaque"}]`
		if err := op.UpdateUser(admin); err != nil {
			t.Fatalf("UpdateUser: %v", err)
		}
		storage := &model.Storage{
			MountPath: "/PikPak", Driver: "PikPak", Addition: `{"refresh_token":"refresh-secret"}`,
			Sort: model.Sort{OrderBy: "name", OrderDirection: "asc"},
		}
		if err := db.CreateStorage(storage); err != nil {
			t.Fatalf("CreateStorage: %v", err)
		}
		meta := &model.Meta{Path: "/PikPak/private", Password: "meta-password", ReadUsers: []uint{1}}
		if err := db.CreateMeta(meta); err != nil {
			t.Fatalf("CreateMeta: %v", err)
		}
		siteTitle, err := op.GetSettingItemByKey(conf.SiteTitle)
		if err != nil {
			t.Fatalf("GetSettingItemByKey: %v", err)
		}
		siteTitle.Value = "Restored OpenList"
		if err := op.SaveSettingItem(siteTitle); err != nil {
			t.Fatalf("SaveSettingItem: %v", err)
		}
		state, err := ExportPersistenceState()
		if err != nil {
			t.Fatalf("ExportPersistenceState: %v", err)
		}
		var decoded persistenceState
		if err := json.Unmarshal([]byte(state), &decoded); err != nil {
			t.Fatalf("decode exported state: %v", err)
		}
		if len(decoded.Records) != 4 {
			t.Fatalf("expected administrator, storage, meta and setting records, got %d", len(decoded.Records))
		}
		if err := os.WriteFile(statePath, []byte(state), 0o600); err != nil {
			t.Fatalf("write exported state: %v", err)
		}
	case "import":
		body, err := os.ReadFile(statePath)
		if err != nil {
			t.Fatalf("read exported state: %v", err)
		}
		if err := ImportPersistenceState(string(body)); err != nil {
			t.Fatalf("ImportPersistenceState: %v", err)
		}
		admin, err := op.GetAdmin()
		if err != nil {
			t.Fatalf("GetAdmin: %v", err)
		}
		if admin.Username != "owner" || admin.PwdHash != "persisted-hash" || admin.Salt != "persisted-salt" {
			t.Fatal("administrator identity was not restored exactly")
		}
		if admin.Authn != `[{"credential":"opaque"}]` {
			t.Fatal("administrator WebAuthn state was not restored")
		}
		storages, count, err := db.GetStorages(1, 100)
		if err != nil || count != 1 || len(storages) != 1 {
			t.Fatalf("unexpected restored storages: count=%d len=%d err=%v", count, len(storages), err)
		}
		if storages[0].MountPath != "/PikPak" || storages[0].Addition != `{"refresh_token":"refresh-secret"}` {
			t.Fatal("storage domain state was not restored")
		}
		metas, count, err := db.GetMetas(1, 100)
		if err != nil || count != 1 || len(metas) != 1 || metas[0].Path != "/PikPak/private" {
			t.Fatalf("unexpected restored metas: count=%d len=%d err=%v", count, len(metas), err)
		}
		siteTitle, err := op.GetSettingItemByKey(conf.SiteTitle)
		if err != nil || siteTitle.Value != "Restored OpenList" {
			t.Fatalf("setting override was not restored: value=%q err=%v", siteTitle.Value, err)
		}
		exportedAgain, err := ExportPersistenceState()
		if err != nil {
			t.Fatalf("re-export restored state: %v", err)
		}
		var restored persistenceState
		if err := json.Unmarshal([]byte(exportedAgain), &restored); err != nil {
			t.Fatalf("decode restored export: %v", err)
		}
		var source persistenceState
		if err := json.Unmarshal(body, &source); err != nil {
			t.Fatalf("decode source export: %v", err)
		}
		if restored.ContentDigest != source.ContentDigest {
			t.Fatalf("restored digest changed: source=%s restored=%s", source.ContentDigest, restored.ContentDigest)
		}
	default:
		t.Fatalf("unknown persistence phase: %q", phase)
	}
}

func TestPersistenceStateRejectsDigestMismatchAndRuntimeSettings(t *testing.T) {
	record, err := makePersistenceRecord("administrator", "primary", persistenceAdministrator{
		Username: "admin", PwdHash: "hash", Salt: "salt",
	})
	if err != nil {
		t.Fatalf("make administrator record: %v", err)
	}
	state := persistenceState{
		SchemaVersion: persistenceSchemaVersion, OpenListVersion: "v4.2.3",
		ContentDigest: "wrong", Records: []persistenceRecord{record},
	}
	body, err := json.Marshal(state)
	if err != nil {
		t.Fatalf("marshal invalid state: %v", err)
	}
	if _, _, err := decodePersistenceState(string(body)); err == nil {
		t.Fatal("expected a digest mismatch to fail")
	}

	settingRecord, err := makePersistenceRecord("setting", conf.Token, persistenceSetting{Key: conf.Token, Value: "secret"})
	if err != nil {
		t.Fatalf("make setting record: %v", err)
	}
	state.Records = []persistenceRecord{record, settingRecord}
	sortPersistenceRecords(state.Records)
	state.ContentDigest = persistenceDigest(state.Records)
	body, err = json.Marshal(state)
	if err != nil {
		t.Fatalf("marshal runtime-setting state: %v", err)
	}
	if _, _, err := decodePersistenceState(string(body)); err == nil {
		t.Fatal("expected a runtime setting to fail import")
	}
}

func stringContains(value, needle string) bool {
	for index := 0; index+len(needle) <= len(value); index++ {
		if value[index:index+len(needle)] == needle {
			return true
		}
	}
	return false
}
