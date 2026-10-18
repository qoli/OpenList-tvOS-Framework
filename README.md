# OpenList tvOS Framework

從固定上游來源建置 `Openlistlib` static XCFramework，供 tvOS device 與
Apple Silicon Simulator 使用。

| 契約 | 來源 |
| --- | --- |
| 上游 URL、完整 pins、toolchain 與 transformation digests | [sources.lock.json](sources.lock.json) |
| 來源歸屬與衍生邊界 | [UPSTREAMS.md](UPSTREAMS.md)、[NOTICE](NOTICE) |
| 對 App 的公開 wrapper | [wrapper/openlistlib](wrapper/openlistlib/) |
| qualification 與禁止的 installer surface | [AGENTS.md](AGENTS.md)、[scripts](scripts/) |

## Qualification

需要 macOS、含 tvOS SDK 的 Xcode tools、Git、curl、tar、`shasum`、Go 與 `jq`。
精確 Go 版本由 source lock 與腳本驗證；支援 toolchain auto-download 的 Go 可取得
該版本。流程需要連線下載鎖定的 upstream sources 與 dependencies。

```sh
./scripts/run-qualification.sh
```

成功輸出為忽略的本機產物：

```text
artifacts/Openlistlib.xcframework
artifacts/provenance.json
artifacts/build.log
```

qualification 依序 materialize 鎖定來源、重播 transformations、準備私有工具鏈、
執行 Go contract tests、bind device／Simulator arm64、驗證每個 slice，並 link
獨立 tvOS smoke app。provenance 記錄輸入、工具、命令與 artifact identity；digest
按相對路徑排序的檔案 manifest 計算，不受 checkout 位置影響。

frontend installer previews 與 core installation-manifest route 必須在 embed／compile
前移除；兩個實際 binary slices 均須直接通過 prohibited-marker scan。
來源、digest、metadata、toolchain 或 slice 不符時明確失敗；不要手動修補生成目錄
或以其他產物代替。失敗先查看 `artifacts/build.log`。

## Runtime 與消費端

[OpenListTvOSSmoke](Samples/OpenListTvOSSmoke/README.md) 定義 settings、login、
shutdown／restart 的獨立 runtime 驗證。wrapper 的 lifecycle、初始管理員、內部
API token、固定 HTTP listener 與 logical persistence 介面直接查 source 與 Go tests。
Framework 不認識 CloudKit，也不決定 App 的同步或衝突政策。

Syncnext 的準備器驗證自己的 exact consumer pin、provenance 與 artifact bytes；
framework qualification 不會更新或啟動 Syncnext，也不能代替最終 App IPA scan
與產品／發行審查。建置、測試不授權 push、發布或安裝。

授權：[AGPL-3.0-or-later](LICENSE)。來源歸屬與分發邊界保留於 NOTICE。
