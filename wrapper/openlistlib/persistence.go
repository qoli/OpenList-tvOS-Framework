// SPDX-License-Identifier: AGPL-3.0-or-later

package openlistlib

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
	"sync/atomic"

	"github.com/OpenListTeam/OpenList/v4/internal/bootstrap"
	bootstrapdata "github.com/OpenListTeam/OpenList/v4/internal/bootstrap/data"
	"github.com/OpenListTeam/OpenList/v4/internal/conf"
	"github.com/OpenListTeam/OpenList/v4/internal/db"
	"github.com/OpenListTeam/OpenList/v4/internal/model"
	"github.com/OpenListTeam/OpenList/v4/internal/op"
	"gorm.io/gorm"
)

const persistenceSchemaVersion int64 = 1

var persistenceRevision atomic.Int64

type persistenceState struct {
	SchemaVersion   int64               `json:"schema_version"`
	OpenListVersion string              `json:"openlist_version"`
	Revision        int64               `json:"revision"`
	ContentDigest   string              `json:"content_digest"`
	Records         []persistenceRecord `json:"records"`
}

type persistenceRecord struct {
	Kind     string `json:"kind"`
	StableID string `json:"stable_id"`
	Payload  []byte `json:"payload"`
}

type persistenceStorage struct {
	MountPath           string `json:"mount_path"`
	Order               int    `json:"order"`
	Driver              string `json:"driver"`
	CacheExpiration     int    `json:"cache_expiration"`
	CustomCachePolicies string `json:"custom_cache_policies"`
	Addition            string `json:"addition"`
	Remark              string `json:"remark"`
	Disabled            bool   `json:"disabled"`
	DisableIndex        bool   `json:"disable_index"`
	EnableSign          bool   `json:"enable_sign"`
	OrderBy             string `json:"order_by"`
	OrderDirection      string `json:"order_direction"`
	ExtractFolder       string `json:"extract_folder"`
	WebProxy            bool   `json:"web_proxy"`
	WebdavPolicy        string `json:"webdav_policy"`
	ProxyRange          bool   `json:"proxy_range"`
	DownProxyURL        string `json:"down_proxy_url"`
	DisableProxySign    bool   `json:"disable_proxy_sign"`
}

type persistenceAdministrator struct {
	Username   string `json:"username"`
	PwdHash    string `json:"pwd_hash"`
	PwdTS      int64  `json:"pwd_ts"`
	Salt       string `json:"salt"`
	BasePath   string `json:"base_path"`
	Disabled   bool   `json:"disabled"`
	Permission int32  `json:"permission"`
	OTPSecret  string `json:"otp_secret"`
	SSOID      string `json:"sso_id"`
	Authn      string `json:"authn"`
	AllowLDAP  bool   `json:"allow_ldap"`
}

type persistenceMeta struct {
	Path          string `json:"path"`
	ReadUsers     []uint `json:"read_users"`
	ReadUsersSub  bool   `json:"read_users_sub"`
	WriteUsers    []uint `json:"write_users"`
	WriteUsersSub bool   `json:"write_users_sub"`
	Password      string `json:"password"`
	PSub          bool   `json:"p_sub"`
	Write         bool   `json:"write"`
	WSub          bool   `json:"w_sub"`
	Hide          string `json:"hide"`
	HSub          bool   `json:"h_sub"`
	Readme        string `json:"readme"`
	RSub          bool   `json:"r_sub"`
	Header        string `json:"header"`
	HeaderSub     bool   `json:"header_sub"`
}

type persistenceSetting struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

var excludedPersistenceSettings = map[string]struct{}{
	conf.Token:         {},
	conf.VERSION:       {},
	conf.IndexProgress: {},
}

// CurrentPersistenceRevision returns the process-local change revision. The
// revision is only a cheap invalidation signal; ContentDigest is authoritative.
func CurrentPersistenceRevision() int64 {
	return persistenceRevision.Load()
}

// ExportPersistenceState returns a canonical, versioned logical projection of
// user-authored OpenList state. SQLite tables and runtime-only fields remain an
// implementation detail of OpenList.
func ExportPersistenceState() (string, error) {
	lifecycleMu.Lock()
	defer lifecycleMu.Unlock()
	if !initialized {
		return "", errors.New("openlistlib: persistence export requires successful Init")
	}

	state, err := buildPersistenceState(db.GetDb())
	if err != nil {
		return "", err
	}
	body, err := json.Marshal(state)
	if err != nil {
		return "", fmt.Errorf("openlistlib: encode persistence state: %w", err)
	}
	return string(body), nil
}

// ImportPersistenceState atomically replaces the logical state owned by the
// persistence contract. It is only valid after Init and before any endpoint is
// started, so restored credentials are never exposed through a fresh listener.
func ImportPersistenceState(encoded string) error {
	lifecycleMu.Lock()
	defer lifecycleMu.Unlock()
	if !initialized {
		return errors.New("openlistlib: persistence import requires successful Init")
	}
	if bootstrap.IsRunning("") {
		return errors.New("openlistlib: persistence import requires all endpoints to be stopped")
	}

	state, decoded, err := decodePersistenceState(encoded)
	if err != nil {
		return err
	}
	if err := replacePersistenceState(db.GetDb(), decoded); err != nil {
		return err
	}
	if err := op.DelUserCache(decoded.administrator.Username); err != nil {
		return fmt.Errorf("openlistlib: refresh restored administrator cache: %w", err)
	}
	op.SettingCacheUpdate()
	persistenceRevision.Store(state.Revision)
	return nil
}

type decodedPersistenceState struct {
	administrator persistenceAdministrator
	storages      []persistenceStorage
	metas         []persistenceMeta
	settings      []persistenceSetting
}

func buildPersistenceState(database *gorm.DB) (*persistenceState, error) {
	if database == nil {
		return nil, errors.New("openlistlib: persistence database is unavailable")
	}
	var records []persistenceRecord
	err := database.Transaction(func(tx *gorm.DB) error {
		admin, err := findAdministrator(tx)
		if err != nil {
			return err
		}
		adminRecord, err := makePersistenceRecord("administrator", "primary", persistenceAdministrator{
			Username: admin.Username, PwdHash: admin.PwdHash, PwdTS: admin.PwdTS,
			Salt: admin.Salt, BasePath: admin.BasePath, Disabled: admin.Disabled,
			Permission: admin.Permission, OTPSecret: admin.OtpSecret, SSOID: admin.SsoID,
			Authn: admin.Authn, AllowLDAP: admin.AllowLdap,
		})
		if err != nil {
			return err
		}
		records = append(records, adminRecord)

		var storages []model.Storage
		if err := tx.Order("mount_path").Find(&storages).Error; err != nil {
			return fmt.Errorf("openlistlib: export storages: %w", err)
		}
		for _, storage := range storages {
			payload := persistenceStorage{
				MountPath: storage.MountPath, Order: storage.Order, Driver: storage.Driver,
				CacheExpiration: storage.CacheExpiration, CustomCachePolicies: storage.CustomCachePolicies,
				Addition: storage.Addition, Remark: storage.Remark, Disabled: storage.Disabled,
				DisableIndex: storage.DisableIndex, EnableSign: storage.EnableSign,
				OrderBy: storage.OrderBy, OrderDirection: storage.OrderDirection,
				ExtractFolder: storage.ExtractFolder, WebProxy: storage.WebProxy,
				WebdavPolicy: storage.WebdavPolicy, ProxyRange: storage.ProxyRange,
				DownProxyURL: storage.DownProxyURL, DisableProxySign: storage.DisableProxySign,
			}
			record, err := makePersistenceRecord("storage", stableID(storage.MountPath), payload)
			if err != nil {
				return err
			}
			records = append(records, record)
		}

		var metas []model.Meta
		if err := tx.Order("path").Find(&metas).Error; err != nil {
			return fmt.Errorf("openlistlib: export metas: %w", err)
		}
		for _, meta := range metas {
			payload := persistenceMeta{
				Path: meta.Path, ReadUsers: meta.ReadUsers, ReadUsersSub: meta.ReadUsersSub,
				WriteUsers: meta.WriteUsers, WriteUsersSub: meta.WriteUsersSub,
				Password: meta.Password, PSub: meta.PSub, Write: meta.Write, WSub: meta.WSub,
				Hide: meta.Hide, HSub: meta.HSub, Readme: meta.Readme, RSub: meta.RSub,
				Header: meta.Header, HeaderSub: meta.HeaderSub,
			}
			record, err := makePersistenceRecord("meta", stableID(meta.Path), payload)
			if err != nil {
				return err
			}
			records = append(records, record)
		}

		defaults := persistenceSettingDefaults()
		var settings []model.SettingItem
		if err := tx.Order("key").Find(&settings).Error; err != nil {
			return fmt.Errorf("openlistlib: export settings: %w", err)
		}
		for _, setting := range settings {
			defaultValue, known := defaults[setting.Key]
			if _, excluded := excludedPersistenceSettings[setting.Key]; excluded || !known || setting.Value == defaultValue {
				continue
			}
			record, err := makePersistenceRecord("setting", setting.Key, persistenceSetting{Key: setting.Key, Value: setting.Value})
			if err != nil {
				return err
			}
			records = append(records, record)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sortPersistenceRecords(records)
	return &persistenceState{
		SchemaVersion: persistenceSchemaVersion, OpenListVersion: conf.Version,
		Revision: persistenceRevision.Load(), ContentDigest: persistenceDigest(records), Records: records,
	}, nil
}

func decodePersistenceState(encoded string) (*persistenceState, *decodedPersistenceState, error) {
	if strings.TrimSpace(encoded) == "" {
		return nil, nil, errors.New("openlistlib: persistence state is empty")
	}
	var state persistenceState
	decoder := json.NewDecoder(strings.NewReader(encoded))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&state); err != nil {
		return nil, nil, fmt.Errorf("openlistlib: decode persistence state: %w", err)
	}
	if err := requireJSONEnd(decoder); err != nil {
		return nil, nil, fmt.Errorf("openlistlib: decode persistence state: %w", err)
	}
	if state.SchemaVersion != persistenceSchemaVersion {
		return nil, nil, fmt.Errorf("openlistlib: unsupported persistence schema version: %d", state.SchemaVersion)
	}
	if strings.TrimSpace(state.OpenListVersion) == "" {
		return nil, nil, errors.New("openlistlib: persistence state is missing OpenList version")
	}
	sortPersistenceRecords(state.Records)
	if got := persistenceDigest(state.Records); got != state.ContentDigest {
		return nil, nil, fmt.Errorf("openlistlib: persistence content digest mismatch: expected %s got %s", state.ContentDigest, got)
	}

	decoded := &decodedPersistenceState{}
	seen := map[string]struct{}{}
	for _, record := range state.Records {
		key := record.Kind + "\x00" + record.StableID
		if _, exists := seen[key]; exists {
			return nil, nil, fmt.Errorf("openlistlib: duplicate persistence record: %s/%s", record.Kind, record.StableID)
		}
		seen[key] = struct{}{}
		switch record.Kind {
		case "administrator":
			if record.StableID != "primary" || decoded.administrator.Username != "" {
				return nil, nil, errors.New("openlistlib: persistence state must contain exactly one primary administrator")
			}
			if err := strictUnmarshal(record.Payload, &decoded.administrator); err != nil {
				return nil, nil, fmt.Errorf("openlistlib: decode administrator payload: %w", err)
			}
		case "storage":
			var payload persistenceStorage
			if err := strictUnmarshal(record.Payload, &payload); err != nil {
				return nil, nil, fmt.Errorf("openlistlib: decode storage payload: %w", err)
			}
			if record.StableID != stableID(payload.MountPath) {
				return nil, nil, errors.New("openlistlib: storage stable ID does not match mount path")
			}
			decoded.storages = append(decoded.storages, payload)
		case "meta":
			var payload persistenceMeta
			if err := strictUnmarshal(record.Payload, &payload); err != nil {
				return nil, nil, fmt.Errorf("openlistlib: decode meta payload: %w", err)
			}
			if record.StableID != stableID(payload.Path) {
				return nil, nil, errors.New("openlistlib: meta stable ID does not match path")
			}
			decoded.metas = append(decoded.metas, payload)
		case "setting":
			var payload persistenceSetting
			if err := strictUnmarshal(record.Payload, &payload); err != nil {
				return nil, nil, fmt.Errorf("openlistlib: decode setting payload: %w", err)
			}
			if record.StableID != payload.Key {
				return nil, nil, errors.New("openlistlib: setting stable ID does not match key")
			}
			if _, excluded := excludedPersistenceSettings[payload.Key]; excluded {
				return nil, nil, fmt.Errorf("openlistlib: runtime setting cannot be imported: %s", payload.Key)
			}
			if _, known := persistenceSettingDefaults()[payload.Key]; !known {
				return nil, nil, fmt.Errorf("openlistlib: unknown setting cannot be imported: %s", payload.Key)
			}
			decoded.settings = append(decoded.settings, payload)
		default:
			return nil, nil, fmt.Errorf("openlistlib: unsupported persistence record kind: %s", record.Kind)
		}
	}
	if decoded.administrator.Username == "" || decoded.administrator.PwdHash == "" || decoded.administrator.Salt == "" {
		return nil, nil, errors.New("openlistlib: persistence administrator credentials are incomplete")
	}
	return &state, decoded, nil
}

func replacePersistenceState(database *gorm.DB, state *decodedPersistenceState) error {
	if database == nil {
		return errors.New("openlistlib: persistence database is unavailable")
	}
	return database.Transaction(func(tx *gorm.DB) error {
		if err := tx.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(&model.Storage{}).Error; err != nil {
			return fmt.Errorf("openlistlib: clear persisted storages: %w", err)
		}
		if err := tx.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(&model.Meta{}).Error; err != nil {
			return fmt.Errorf("openlistlib: clear persisted metas: %w", err)
		}
		for _, payload := range state.storages {
			storage := model.Storage{
				MountPath: payload.MountPath, Order: payload.Order, Driver: payload.Driver,
				CacheExpiration: payload.CacheExpiration, CustomCachePolicies: payload.CustomCachePolicies,
				Addition: payload.Addition, Remark: payload.Remark, Disabled: payload.Disabled,
				DisableIndex: payload.DisableIndex, EnableSign: payload.EnableSign,
				Sort:  model.Sort{OrderBy: payload.OrderBy, OrderDirection: payload.OrderDirection, ExtractFolder: payload.ExtractFolder},
				Proxy: model.Proxy{WebProxy: payload.WebProxy, WebdavPolicy: payload.WebdavPolicy, ProxyRange: payload.ProxyRange, DownProxyURL: payload.DownProxyURL, DisableProxySign: payload.DisableProxySign},
			}
			if err := tx.Create(&storage).Error; err != nil {
				return fmt.Errorf("openlistlib: restore storage %s: %w", payload.MountPath, err)
			}
		}
		for _, payload := range state.metas {
			meta := model.Meta{
				Path: payload.Path, ReadUsers: payload.ReadUsers, ReadUsersSub: payload.ReadUsersSub,
				WriteUsers: payload.WriteUsers, WriteUsersSub: payload.WriteUsersSub,
				Password: payload.Password, PSub: payload.PSub, Write: payload.Write, WSub: payload.WSub,
				Hide: payload.Hide, HSub: payload.HSub, Readme: payload.Readme, RSub: payload.RSub,
				Header: payload.Header, HeaderSub: payload.HeaderSub,
			}
			if err := tx.Create(&meta).Error; err != nil {
				return fmt.Errorf("openlistlib: restore meta %s: %w", payload.Path, err)
			}
		}
		adminValues := map[string]any{
			"username": state.administrator.Username, "pwd_hash": state.administrator.PwdHash,
			"pwd_ts": state.administrator.PwdTS, "salt": state.administrator.Salt,
			"base_path": state.administrator.BasePath, "disabled": state.administrator.Disabled,
			"permission": state.administrator.Permission, "otp_secret": state.administrator.OTPSecret,
			"sso_id": state.administrator.SSOID, "authn": state.administrator.Authn,
			"allow_ldap": state.administrator.AllowLDAP,
		}
		result := tx.Model(&model.User{}).Where("role = ?", model.ADMIN).Updates(adminValues)
		if result.Error != nil {
			return fmt.Errorf("openlistlib: restore administrator: %w", result.Error)
		}
		if result.RowsAffected != 1 {
			return fmt.Errorf("openlistlib: restore administrator affected %d rows", result.RowsAffected)
		}

		defaults := bootstrapdata.InitialSettings()
		for index := range defaults {
			item := defaults[index]
			if _, excluded := excludedPersistenceSettings[item.Key]; excluded {
				continue
			}
			if err := tx.Model(&model.SettingItem{}).Where("key = ?", item.Key).Update("value", item.Value).Error; err != nil {
				return fmt.Errorf("openlistlib: reset setting %s: %w", item.Key, err)
			}
		}
		for _, setting := range state.settings {
			if err := tx.Model(&model.SettingItem{}).Where("key = ?", setting.Key).Update("value", setting.Value).Error; err != nil {
				return fmt.Errorf("openlistlib: restore setting %s: %w", setting.Key, err)
			}
		}
		return nil
	})
}

func findAdministrator(tx *gorm.DB) (*model.User, error) {
	var admins []model.User
	if err := tx.Where("role = ?", model.ADMIN).Find(&admins).Error; err != nil {
		return nil, fmt.Errorf("openlistlib: export administrator: %w", err)
	}
	if len(admins) != 1 {
		return nil, fmt.Errorf("openlistlib: expected exactly one administrator, got %d", len(admins))
	}
	return &admins[0], nil
}

func persistenceSettingDefaults() map[string]string {
	result := map[string]string{}
	for _, item := range bootstrapdata.InitialSettings() {
		if _, excluded := excludedPersistenceSettings[item.Key]; excluded {
			continue
		}
		result[item.Key] = item.Value
	}
	return result
}

func makePersistenceRecord(kind, id string, payload any) (persistenceRecord, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return persistenceRecord{}, fmt.Errorf("openlistlib: encode %s persistence payload: %w", kind, err)
	}
	return persistenceRecord{Kind: kind, StableID: id, Payload: body}, nil
}

func stableID(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

func persistenceDigest(records []persistenceRecord) string {
	hash := sha256.New()
	for _, record := range records {
		hash.Write([]byte(record.Kind))
		hash.Write([]byte{0})
		hash.Write([]byte(record.StableID))
		hash.Write([]byte{0})
		hash.Write(record.Payload)
		hash.Write([]byte{0})
	}
	return hex.EncodeToString(hash.Sum(nil))
}

func sortPersistenceRecords(records []persistenceRecord) {
	sort.Slice(records, func(i, j int) bool {
		if records[i].Kind == records[j].Kind {
			return records[i].StableID < records[j].StableID
		}
		return records[i].Kind < records[j].Kind
	})
}

func strictUnmarshal(body []byte, target any) error {
	decoder := json.NewDecoder(strings.NewReader(string(body)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return err
	}
	return requireJSONEnd(decoder)
}

func requireJSONEnd(decoder *json.Decoder) error {
	var trailing any
	if err := decoder.Decode(&trailing); err != io.EOF {
		if err == nil {
			return errors.New("unexpected trailing JSON value")
		}
		return err
	}
	return nil
}

func installPersistenceChangeTracking(event Event) {
	database := db.GetDb()
	if database == nil {
		return
	}
	notify := func(tx *gorm.DB) {
		if tx == nil || tx.Statement == nil || !isPersistedTable(tx.Statement.Table) {
			return
		}
		revision := persistenceRevision.Add(1)
		event.OnPersistenceChanged(revision)
	}
	database.Callback().Create().After("gorm:create").Register("openlistlib:persistence:create", notify)
	database.Callback().Update().After("gorm:update").Register("openlistlib:persistence:update", notify)
	database.Callback().Delete().After("gorm:delete").Register("openlistlib:persistence:delete", notify)
}

func isPersistedTable(table string) bool {
	prefix := conf.Conf.Database.TablePrefix
	switch table {
	case prefix + "storages", prefix + "users", prefix + "meta", prefix + "setting_items":
		return true
	default:
		return false
	}
}
