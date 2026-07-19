# OpenList tvOS Framework

此資料夾承載新版 OpenList tvOS framework 的獨立探索與交付，不再延續
`alist-ios-tvos-shallow-framework` 的歷史或工作樹。

目前是公開 bootstrap；尚未宣告任何可供消費的 XCFramework release。

## 目標

以固定且可驗證的 OpenList release 建置 tvOS XCFramework，並讓 device 與
Apple Silicon simulator slices 可重現。本倉庫目前只驗證 framework 產物；不會
修改、連結或啟動 Syncnext。

wrapper 會明確載入 OpenList 完整 storage-driver registry；tvOS build 以
`mobile,netgo` tags 編譯，不縮減可選 storage 類型，並避開 tvOS 不提供的 cgo
DNS resolver symbols。

## 固定來源契約

- Core：OpenList `v4.2.3` / `a92d59d35c6c24930fba95a24e10d949480efe67`。
- Frontend：OpenList-Frontend `v4.2.3` full asset，並驗證 SHA-256。
- Wrapper：從 OpenList-Mobile `04f7dbbcd03dbf440750c9a7cb83c12b26a338f2`
  衍生的 `Openlistlib` Go package。
- tvOS binder：netbird gomobile fork
  `a56582c0e7c97feda06c4f8a74995129e6b3f89a`。
- Toolchain：Go 1.26.4、最低 tvOS 18.0；slice 只允許 device arm64 與
  simulator arm64。

完整可機器讀取的契約在 [sources.lock.json](sources.lock.json)。

## 本地驗證

在 macOS 並安裝 Xcode 後執行：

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
