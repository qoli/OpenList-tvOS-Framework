# OpenList tvOS Framework

此資料夾承載新版 OpenList tvOS framework 的獨立探索與交付，不再延續
`alist-ios-tvos-shallow-framework` 的歷史或工作樹。

目前是公開 bootstrap；尚未宣告任何可供消費的 XCFramework release。

## 目標

從可驗證的 OpenList release 建置供 Syncnext 使用的 tvOS XCFramework，並讓
device 與 simulator slices 可重現。

## 固定來源契約

- Core：`OpenListTeam/OpenList` 的明確 release tag；第一個候選為 `v4.2.3`。
- Wrapper 參考：`OpenListTeam/OpenList-Mobile/openlist-lib`。
- tvOS binder：`netbirdio/gomobile-tvos-fork`，必須以完整 commit SHA 釘選；
  初始評估版本為 `a56582c0e7c97feda06c4f8a74995129e6b3f89a`。
- Consumer：現有 Syncnext tvOS App，透過薄 Swift adapter 接入。

## 非目標

- 不遷移 Syncnext UI 至 Flutter。
- 不修改或清理舊 `alist-ios-tvos-shallow-framework`。
- 不以 iOS framework 假冒 tvOS slice。
- 不在依賴或建置失敗時自動改用縮減的替代實作。

## 第一個驗收 gate

1. 固定 Go、Xcode、OpenList tag 與 gomobile fork commit。
2. 產生同時含 `tvos` device 與 `tvossimulator` 的 XCFramework。
3. 驗證每個 slice 的 Apple platform metadata 為 tvOS。
4. 由 Syncnext link、啟動本地 OpenList，並驗證 loopback HTTP API。

## 授權

本專案預定以 `AGPL-3.0-or-later` 發佈，以相容其預計整合的 OpenList
來源。首次包含可交付 core 原始碼或二進位產物前，必須加入完整授權文本與
對應來源快照。
