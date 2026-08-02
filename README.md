# OpenList tvOS Framework

此資料夾承載新版 OpenList tvOS framework 的獨立探索與交付，不再延續
`alist-ios-tvos-shallow-framework` 的歷史或工作樹。

目前是公開 bootstrap；尚未宣告任何可供消費的 XCFramework release。

## 目標

以固定且可驗證的 OpenList release 建置 tvOS XCFramework，並讓 device 與
Apple Silicon simulator slices 可重現。本倉庫目前只驗證 framework 產物；不會
修改、連結或啟動 Syncnext。

wrapper 會明確載入 OpenList 完整 storage-driver 與 archive registries；tvOS build
以 `mobile` tag 編譯並使用 Apple system resolver。產生的 static XCFramework
module map 會明確連結 `libresolv`，避免 pure-Go resolver 將 tvOS 的 loopback
resolver 設定誤當成可直接連線的 DNS server。

## 固定來源契約

- Core：OpenList `v4.2.3` / `a92d59d35c6c24930fba95a24e10d949480efe67`。
  此 pin 會套用兩份 SHA-256 鎖定的小型 patches：移除首次建立管理員時將
  明文初始密碼寫到 stdout 的行為，以及完整移除 `GET /i/:link_name` app
  installation manifest route 與 plist generator。
- Frontend：OpenList-Frontend `v4.2.3` full asset，先驗證原始 release SHA-256，
  再依鎖定檔名與逐檔 SHA-256 刪除 IPA／TIPA／plist app installer preview
  chunks，並移除語言資產中的 TrollStore installation labels。
  sanitizer 內容本身亦受 SHA-256 鎖定；任何 frontend 漂移均直接失敗。
- Wrapper：從 OpenList-Mobile `04f7dbbcd03dbf440750c9a7cb83c12b26a338f2`
  衍生的 `Openlistlib` Go package。
- tvOS binder：netbird gomobile fork
  `a56582c0e7c97feda06c4f8a74995129e6b3f89a`。
- Toolchain：Go 1.26.4、最低 tvOS 18.0；slice 只允許 device arm64 與
  simulator arm64。

完整可機器讀取的契約在 [sources.lock.json](sources.lock.json)。

## 建置 XCFramework

### 前置條件

使用 macOS，並確定下列命令可用：

- Xcode 26.4（含 tvOS 與 tvOS Simulator SDK）及 command-line tools：`xcodebuild`、
  `xcrun`、`lipo`、`ar`、`plutil`。
- Git、curl、tar、`shasum`；macOS 已內建。
- Go 命令與 `jq`。例如使用 Homebrew：

  ```sh
  brew install go jq
  ```

建置機需要可連線至 GitHub 和 Go module proxy，因為流程會下載鎖定的 OpenList
source、frontend asset、gomobile fork 及 Go dependencies。無需自行安裝或初始化
`gomobile`／`gobind`：腳本會在本專案的忽略目錄內安裝鎖定 commit 的版本。

### 快速開始

```sh
git clone https://github.com/qoli/OpenList-tvOS-Framework.git
cd OpenList-tvOS-Framework
./scripts/run-qualification.sh
```

建置腳本會要求並使用 `go1.26.4`。若本機 Go 支援 toolchain auto-download，會自動
取得該精確版本；否則請先安裝可執行 `go1.26.4` toolchain 的 Go 發行版。

成功後的可消費產物為：

```text
artifacts/Openlistlib.xcframework
artifacts/provenance.json
```

`Openlistlib.xcframework` 僅包含這兩個 slices：

- tvOS device：arm64
- tvOS Simulator（Apple Silicon）：arm64

`provenance.json` 記錄本次使用的 sources、工具版本、完整建置命令、slice 驗證結果
與 artifact SHA-256。artifact identity 使用 `sha256-manifest-v1-relative-paths`：先按
XCFramework 根目錄內的相對路徑排序，再為每個檔案記錄 SHA-256，最後雜湊該 manifest。
因此完全相同的 XCFramework 搬移至其他 checkout 或以相對／絕對路徑驗證時，digest
保持一致；檔名、內容或成員集合改變仍會產生不同 digest。它與 XCFramework 都是
本地產物，預設不會被 Git 追蹤。

### 流程與失敗處理

`run-qualification.sh` 依序驗證 lock、materialize 固定來源、套用受鎖定的 frontend
合規清洗、安裝私有 toolchain、
執行 wrapper Go contract tests、以 `mobile` bind，然後檢查 XCFramework 的
platforms、最低 tvOS 版本、架構、module map、`libresolv` linkage 與 public
headers。兩個 framework binary slices 會各自直接掃描並拒絕 `itms-services`、
`apple-magnifier`、`download-manifest`、`TrollStore`、`/i/:link_name`、
`software-package` 與 `org.oplist.`；最後實際連結 SwiftUI tvOS Simulator smoke app。

```sh
./scripts/run-qualification.sh
```

此命令會直接從官方 GitHub materialize 鎖定的來源、在專案私有工具鏈中建置、
並於 `artifacts/Openlistlib.xcframework` 生成成功後寫入
`artifacts/provenance.json`。下載、工具鏈、工作區及二進位均不受版控。

建置會在私有 `go.work` 同時引用 materialized OpenList 與固定的 gomobile fork，
只讓 gobind 解析其自身的 binding support packages；不修改 OpenList 的 `go.mod` 或
`go.sum`，也不替換任何 core dependency。fork 的 workspace propagation 缺口由一份
受 SHA-256 鎖定的本地 patch 修正：生成的 temporary module 關閉 `GOWORK`，仍使用
gomobile 生成的精確 local replacements。

若任何 pin、digest、工具版本、module metadata 或 tvOS slice 不符合契約，命令會
以非零狀態結束；它不會切換版本、重試其他來源、呼叫 `gomobile init`，或產生看似
有效的替代產物。

### Frontend App Store compliance

上游 full frontend 的 IPA／TIPA 與 plist preview modules 原本會產生 app
installation URL。這些能力不屬於 tvOS framework 契約；materialization 會在 Go
`embed` 前，僅於 10 個鎖定資產的原始 SHA-256 完全相符時刪除四個 installer
preview chunks，並移除六個語言資產中的 TrollStore installation labels。它不保留
無操作 preview module，也不以字串混淆掩蓋原功能。

上游 core 的 `GET /i/:link_name` route 與 software-package plist generator 亦在
compile 前由獨立受鎖定 patch 刪除。materialization 會直接驗證 route registration、
handler 及 manifest markers 已不存在，否則停止建置。

`scripts/verify-frontend-compliance.sh` 同時用於 materialized frontend 與最終兩個
XCFramework binary slices。升級 core 或 frontend 時若檔名、route 或內容改變，必須
重新審核完整 installer surface 並明確更新 `sources.lock.json`；構建不得跳過、
模糊匹配或沿用舊清洗結果。Syncnext 的正式 release flow 另在 `build_app` 後、任何
upload 前掃描最終輸出的 IPA；framework qualification 不能取代最終 IPA gate。

## Wrapper lifecycle contract

供 app 使用的新增介面維持在 `Openlistlib` module 內：

- `SetConfigInitialAdminPassword(password)`：必須在 `Init` 前呼叫，且只在資料庫
  尚無管理員時由 OpenList bootstrap 使用；既有管理員帳密不會被覆寫。
- `ConfigureHTTPListener()`：`Init` 後、`Start` 前固定唯一 listener 為
  `0.0.0.0:5244`，並關閉 HTTPS、Unix、S3、FTP 與 SFTP listeners。
- `GetInternalAPIToken()`：讀取當前 private token；callers 不得記錄、顯示或持久化。
- `ResetAdminCredentials(username, password)`：以單次資料庫 update 同時更新管理員
  username/password，保留 2FA、其他 users、storages 與 settings；username collision
  明確失敗且不得部分更新。
- `ForceDBSync()`：對已初始化的 SQLite database 執行 WAL checkpoint。
- `ExportPersistenceState()`：輸出 canonical、versioned 的 logical state；V1 包含
  唯一管理員身分與 credential state、storages、metas，以及相對於目前 OpenList
  defaults 的 setting overrides。SQLite IDs、runtime token、version、index progress、
  search index 與 task queue 不在契約內。
- `ImportPersistenceState(state)`：只允許在 `Init` 成功且所有 endpoints 尚未啟動時
  呼叫；先嚴格驗證 schema、record identity、payload 與 content digest，再以單一
  SQLite transaction 取代 V1 logical state。缺少管理員、未知 record/setting、digest
  不符或 trailing JSON 均明確失敗。
- `CurrentPersistenceRevision()` 與 `Event.OnPersistenceChanged(revision)`：提供
  process-local invalidation signal；revision 不是衝突判定依據，authoritative identity
  是 export 的 `content_digest`。
- `Init()` 會在讀取 OpenList config 前，重定位因 tvOS data-container UUID
  更換而失效的 sandbox 內部檔案路徑；外部自訂路徑及非路徑設定不會被改寫。

`Init` 每個 process 只能成功一次。上述必要狀態缺失、呼叫順序錯誤或資料庫操作
失敗均回傳 error；wrapper 不會改用其他 listener、token 或 credential 實作。
Framework 不認識 CloudKit，也不決定同步或衝突政策；consumer 只能把每筆 payload
視為 opaque bytes，避免把 OpenList 的 SQLite schema 變成跨版本 public contract。

建置失敗時，先閱讀 `artifacts/build.log`；修正本機前置條件或網路問題後，直接重跑
相同命令。不要手動修改 `.build/`、`.toolchain/` 或 `artifacts/` 內的中間檔案；它們
都會在下一次建置被重新產生。

## tvOS runtime smoke app

[`Samples/OpenListTvOSSmoke`](Samples/OpenListTvOSSmoke) 是獨立的 SwiftUI
tvOS app，直接連結本倉庫的 canonical artifact。它驗證 ObjC module import、
`Init`／callback、HTTP lifecycle、`/api/public/settings`、`admin / admin` 的真實
login 與 shutdown；它不修改或依賴 Syncnext。此帳密僅供隔離測試，詳見 sample 的
README。

## 非目標

- 不遷移 Syncnext UI 至 Flutter，亦不連結或測試 Syncnext。
- 不修改或清理舊 `alist-ios-tvos-shallow-framework`。
- 不以 iOS framework 假冒 tvOS slice。
- 不在依賴或建置失敗時自動改用縮減的替代實作、最低 tag 或 proxy。

## 第一個驗收 gate

1. 固定 Go、Xcode、OpenList、frontend、wrapper 與 gomobile fork inputs。
2. 產生同時含 `tvos/arm64` 與 `tvossimulator/arm64` 的 XCFramework。
3. 驗證每個 slice 的 Apple platform/minimum OS metadata、module map、headers
   與 Objective-C module import。
4. 寫出有輸入、工具版本、命令、slice 結果與 binary SHA-256 的 provenance。

## 授權

本專案以 `AGPL-3.0-or-later` 發佈，以相容其衍生的 OpenList wrapper。完整文本
位於 [LICENSE](LICENSE)，上游歸屬與分發邊界位於 [NOTICE](NOTICE)。
