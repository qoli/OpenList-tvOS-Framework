// SPDX-License-Identifier: AGPL-3.0-or-later

package openlistlib

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/OpenListTeam/OpenList/v4/cmd/flags"
	"github.com/OpenListTeam/OpenList/v4/internal/conf"
	"github.com/OpenListTeam/OpenList/v4/internal/model"
	"github.com/OpenListTeam/OpenList/v4/internal/op"
)

type contractEvent struct{}

func (contractEvent) OnStartError(string, string) {}
func (contractEvent) OnShutdown(string)           {}
func (contractEvent) OnProcessExit(int)           {}
func (contractEvent) OnPersistenceChanged(int64)  {}

type contractLogCallback struct{}

func (contractLogCallback) OnLog(int16, int64, string) {}

func TestWrapperContract(t *testing.T) {
	if err := SetConfigInitialAdminPassword(""); err == nil {
		t.Fatal("expected an empty initial admin password to fail")
	}
	if err := ConfigureHTTPListener(); err == nil {
		t.Fatal("expected listener configuration before Init to fail")
	}
	if _, err := GetInternalAPIToken(); err == nil {
		t.Fatal("expected token access before Init to fail")
	}
	if err := ForceDBSync(); err == nil {
		t.Fatal("expected database sync before Init to fail")
	}

	SetConfigData(t.TempDir())
	SetConfigLogStd(false)
	SetConfigDebug(false)
	SetConfigNoPrefix(false)
	if err := SetConfigInitialAdminPassword("admin"); err != nil {
		t.Fatalf("SetConfigInitialAdminPassword: %v", err)
	}
	if err := Init(contractEvent{}, contractLogCallback{}); err != nil {
		t.Fatalf("Init: %v", err)
	}
	if err := SetConfigInitialAdminPassword("replacement"); err == nil {
		t.Fatal("expected initial password changes after Init to fail")
	}
	if err := ConfigureHTTPListener(); err != nil {
		t.Fatalf("ConfigureHTTPListener: %v", err)
	}
	if conf.Conf.Scheme.Address != "0.0.0.0" || conf.Conf.Scheme.HttpPort != 5244 {
		t.Fatalf("unexpected listener: %s:%d", conf.Conf.Scheme.Address, conf.Conf.Scheme.HttpPort)
	}
	if conf.Conf.Scheme.HttpsPort != -1 || conf.Conf.Scheme.ForceHttps || conf.Conf.Scheme.UnixFile != "" || conf.Conf.Scheme.EnableH3 || conf.Conf.S3.Enable || conf.Conf.FTP.Enable || conf.Conf.SFTP.Enable {
		t.Fatal("ConfigureHTTPListener left an additional network listener enabled")
	}

	admin, err := op.GetAdmin()
	if err != nil {
		t.Fatalf("GetAdmin: %v", err)
	}
	if admin.Username != "admin" {
		t.Fatalf("unexpected bootstrap username: %q", admin.Username)
	}
	if err := admin.ValidateRawPassword("admin"); err != nil {
		t.Fatalf("bootstrap password did not match configured value: %v", err)
	}
	token, err := GetInternalAPIToken()
	if err != nil {
		t.Fatalf("GetInternalAPIToken: %v", err)
	}
	if strings.TrimSpace(token) == "" {
		t.Fatal("internal API token is empty")
	}

	if err := ResetAdminCredentials("owner", "changed-password"); err != nil {
		t.Fatalf("ResetAdminCredentials changed password: %v", err)
	}
	previousPwdTS := admin.PwdTS
	admin, err = op.GetAdmin()
	if err != nil {
		t.Fatalf("GetAdmin after reset: %v", err)
	}
	if err := admin.ValidateRawPassword("changed-password"); err != nil {
		t.Fatalf("reset password did not take effect: %v", err)
	}
	if admin.PwdTS == previousPwdTS {
		t.Fatal("reset did not invalidate password-based sessions")
	}
	firstResetPwdTS := admin.PwdTS
	if err := ResetAdminCredentials("owner", "changed-password-again"); err != nil {
		t.Fatalf("ResetAdminCredentials repeated reset: %v", err)
	}
	admin, err = op.GetAdmin()
	if err != nil {
		t.Fatalf("GetAdmin after repeated reset: %v", err)
	}
	if admin.PwdTS <= firstResetPwdTS {
		t.Fatal("repeated reset did not monotonically invalidate password-based sessions")
	}
	if err := ResetAdminCredentials("owner", "changed-password"); err != nil {
		t.Fatalf("ResetAdminCredentials restored collision fixture password: %v", err)
	}
	collidingUser := &model.User{
		Username:   "admin",
		Role:       model.GENERAL,
		BasePath:   "/",
		Permission: 0,
	}
	collidingUser.SetPassword("unrelated-password")
	if err := op.CreateUser(collidingUser); err != nil {
		t.Fatalf("create colliding user: %v", err)
	}
	if err := ResetAdminCredentials("admin", "admin"); err == nil {
		t.Fatal("expected reset to reject a username owned by another user")
	}
	admin, err = op.GetAdmin()
	if err != nil {
		t.Fatalf("GetAdmin after rejected collision: %v", err)
	}
	if admin.Username != "owner" {
		t.Fatalf("rejected collision partially changed admin username to %q", admin.Username)
	}
	if err := admin.ValidateRawPassword("changed-password"); err != nil {
		t.Fatalf("rejected collision partially changed admin password: %v", err)
	}
	if err := op.DeleteUserById(collidingUser.ID); err != nil {
		t.Fatalf("delete colliding user: %v", err)
	}
	if err := ResetAdminCredentials("admin", "admin"); err != nil {
		t.Fatalf("ResetAdminCredentials restored default: %v", err)
	}
	if err := ForceDBSync(); err != nil {
		t.Fatalf("ForceDBSync: %v", err)
	}
	if err := Init(contractEvent{}, contractLogCallback{}); err == nil {
		t.Fatal("expected a second Init in one process to fail")
	}
}

func TestRelocatePersistedPathsRebasesOnlyKnownSandboxPaths(t *testing.T) {
	const oldContainer = "/var/mobile/Containers/Data/Application/985BE08C-C78F-4D23-AEE0-1691AF4607A9"
	const currentContainer = "/var/mobile/Containers/Data/Application/4B3C864C-026D-4B9D-AA0D-ECF30A77E157"
	config := map[string]any{
		"temp_dir": oldContainer + "/Library/Caches/OpenList/temp",
		"database": map[string]any{
			"db_file": oldContainer + "/Library/Caches/OpenList/data.db",
		},
		"bleve_dir": oldContainer + "/Library/Caches/OpenList/bleve",
		"log": map[string]any{
			"name": oldContainer + "/Library/Caches/OpenList/log/log.log",
		},
		"dist_dir": "/custom/external/dist",
		"site_url": oldContainer + "/must-not-be-treated-as-a-file-path",
	}
	body, err := json.Marshal(config)
	if err != nil {
		t.Fatalf("marshal fixture: %v", err)
	}

	relocatedBody, changed, err := relocatePersistedPaths(body, currentContainer)
	if err != nil {
		t.Fatalf("relocatePersistedPaths: %v", err)
	}
	if !changed {
		t.Fatal("expected stale sandbox paths to be relocated")
	}

	var relocated map[string]any
	if err := json.Unmarshal(relocatedBody, &relocated); err != nil {
		t.Fatalf("unmarshal relocated config: %v", err)
	}
	if got, _ := nestedString(relocated, []string{"temp_dir"}); got != currentContainer+"/Library/Caches/OpenList/temp" {
		t.Fatalf("unexpected relocated temp_dir: %q", got)
	}
	if got, _ := nestedString(relocated, []string{"database", "db_file"}); got != currentContainer+"/Library/Caches/OpenList/data.db" {
		t.Fatalf("unexpected relocated database path: %q", got)
	}
	if got, _ := nestedString(relocated, []string{"dist_dir"}); got != "/custom/external/dist" {
		t.Fatalf("custom external path changed: %q", got)
	}
	if got, _ := nestedString(relocated, []string{"site_url"}); got != oldContainer+"/must-not-be-treated-as-a-file-path" {
		t.Fatalf("non-path field changed: %q", got)
	}
}

func TestDataContainerRootRequiresAContainerUUID(t *testing.T) {
	if got := dataContainerRoot("/var/mobile/Containers/Data/Application/not-a-uuid/Library/Caches/OpenList"); got != "" {
		t.Fatalf("accepted a non-UUID data container: %q", got)
	}
	if got := dataContainerRoot("/custom/985BE08C-C78F-4D23-AEE0-1691AF4607A9/OpenList"); got != "" {
		t.Fatalf("accepted a path outside the tvOS data-container root: %q", got)
	}
}

func TestRelocateDataContainerConfigPersistsCurrentContainerPaths(t *testing.T) {
	const oldContainer = "/var/mobile/Containers/Data/Application/985BE08C-C78F-4D23-AEE0-1691AF4607A9"
	const currentContainer = "/var/mobile/Containers/Data/Application/4B3C864C-026D-4B9D-AA0D-ECF30A77E157"
	configDirectory := t.TempDir()
	configPath := filepath.Join(configDirectory, "config.json")
	configBody := []byte(`{"temp_dir":"` + oldContainer + `/Library/Caches/OpenList/temp"}`)
	if err := os.WriteFile(configPath, configBody, 0o600); err != nil {
		t.Fatalf("write fixture: %v", err)
	}

	previousDataDir, previousConfigPath := flags.DataDir, flags.ConfigPath
	flags.DataDir = currentContainer + "/Library/Caches/OpenList"
	flags.ConfigPath = configPath
	t.Cleanup(func() {
		flags.DataDir = previousDataDir
		flags.ConfigPath = previousConfigPath
	})

	if err := relocateDataContainerConfig(); err != nil {
		t.Fatalf("relocateDataContainerConfig: %v", err)
	}
	relocatedBody, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("read relocated fixture: %v", err)
	}
	if !strings.Contains(string(relocatedBody), currentContainer+"/Library/Caches/OpenList/temp") {
		t.Fatalf("configuration did not persist the current container path: %s", relocatedBody)
	}
	info, err := os.Stat(configPath)
	if err != nil {
		t.Fatalf("stat relocated fixture: %v", err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("configuration permissions changed: %o", info.Mode().Perm())
	}
}

func TestWrapperPersistenceContract(t *testing.T) {
	const phaseEnvironment = "OPENLIST_TVOS_WRAPPER_TEST_PHASE"
	const dataEnvironment = "OPENLIST_TVOS_WRAPPER_TEST_DATA"
	phase := os.Getenv(phaseEnvironment)
	if phase == "" {
		dataDirectory := t.TempDir()
		for _, childPhase := range []string{"create", "reopen"} {
			command := exec.Command(os.Args[0], "-test.run=^TestWrapperPersistenceContract$")
			command.Env = append(os.Environ(), phaseEnvironment+"="+childPhase, dataEnvironment+"="+dataDirectory)
			output, err := command.CombinedOutput()
			if err != nil {
				t.Fatalf("persistence phase %s failed: %v\n%s", childPhase, err, output)
			}
			for _, password := range []string{"bootstrap-password", "persisted-password", "replacement-password"} {
				if strings.Contains(string(output), password) {
					t.Fatalf("persistence phase %s exposed a password in process output", childPhase)
				}
			}
		}
		return
	}

	dataDirectory := os.Getenv(dataEnvironment)
	if dataDirectory == "" {
		t.Fatal("persistence child is missing its data directory")
	}
	SetConfigData(dataDirectory)
	SetConfigLogStd(false)
	SetConfigDebug(false)
	SetConfigNoPrefix(false)
	initialPassword := "bootstrap-password"
	if phase == "reopen" {
		initialPassword = "replacement-password"
	}
	if err := SetConfigInitialAdminPassword(initialPassword); err != nil {
		t.Fatalf("SetConfigInitialAdminPassword: %v", err)
	}
	if err := Init(contractEvent{}, contractLogCallback{}); err != nil {
		t.Fatalf("Init: %v", err)
	}

	admin, err := op.GetAdmin()
	if err != nil {
		t.Fatalf("GetAdmin: %v", err)
	}
	switch phase {
	case "create":
		if admin.Username != "admin" || admin.ValidateRawPassword("bootstrap-password") != nil {
			t.Fatal("first bootstrap did not use the configured initial credentials")
		}
		if err := ResetAdminCredentials("owner", "persisted-password"); err != nil {
			t.Fatalf("ResetAdminCredentials: %v", err)
		}
	case "reopen":
		if admin.Username != "owner" {
			t.Fatalf("reopen overwrote the persisted admin username: %q", admin.Username)
		}
		if err := admin.ValidateRawPassword("persisted-password"); err != nil {
			t.Fatalf("reopen overwrote the persisted admin password: %v", err)
		}
		if err := admin.ValidateRawPassword("replacement-password"); err == nil {
			t.Fatal("reopen applied the initial password to an existing admin")
		}
	default:
		t.Fatalf("unknown persistence phase: %q", phase)
	}
	if err := ForceDBSync(); err != nil {
		t.Fatalf("ForceDBSync: %v", err)
	}
}
