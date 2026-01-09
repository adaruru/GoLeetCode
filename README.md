# GoLeetCode

一個基於 Go 的程式練習專案，支援單元測試與除錯功能。

## 專案結構

```
GoLeetCode/
├── leet/                    # LeetCode 題目實作
│   ├── 0001-two-sum/
│   │   └── two_sum.go
│   ├── 0002-add-two-numbers/
│   │   └── add_two_numbers.go
│   └── ...
├── its/                     # ITS 題目實作
│   └── ...
├── custom/                  # 自訂題目組實作
│   └── ...
├── test/                    # 所有單元測試
│   ├── leet/               # LeetCode 題目測試
│   │   ├── 0001_two_sum_test.go
│   │   ├── 0002_add_two_numbers_test.go
│   │   └── ...
│   ├── its/                # ITS 題目測試
│   │   └── ...
│   └── custom/             # 自訂題目測試
│       └── ...
├── .vscode/
│   ├── launch.json         # 除錯設定
│   └── settings.json       # VS Code 設定
├── go.mod
└── README.md
```

## 環境需求

- Go 1.24.3 或更新版本
- VS Code + Go 擴充套件（建議用於除錯）

## 開始使用

### 1. 初始化專案

專案已使用 Go modules 初始化。如需更新相依套件：

```bash
go mod tidy
```

### 2. 執行測試

#### 執行所有測試

```bash
go test ./test/... -v
```

#### 執行特定分類的測試

```bash
# LeetCode 題目測試
go test ./test/leet -v

# ITS 題目測試
go test ./test/its -v

# 自訂題目測試
go test ./test/custom -v
```

#### 執行特定測試函式

```bash
# 執行特定測試函式
go test ./test/custom -v -run TestBubbleSortDescending

# 或在測試目錄中執行
cd test/custom
go test -v -run TestBubbleSortDescending
```

#### 執行特定測試案例（子測試）

```bash
cd test/leet
go test -v -run TestTwoSum/Example_1
```

#### 執行測試並查看覆蓋率

```bash
go test ./test/... -cover
go test ./test/leet -coverprofile=coverage.out
go tool cover -html=coverage.out
```

### 3. 執行效能測試

```bash
cd test/leet
go test -bench=. -benchmem
```

### 4. VS Code 除錯

專案已設定好 VS Code 除錯配置於 [.vscode/launch.json](.vscode/launch.json)：

#### 方法 1：除錯當前測試

1. 開啟測試檔案（例如 `0001_two_sum_test.go`）
2. 選取測試函式名稱（例如 `TestTwoSum`）
3. 按 `F5` 或選擇「執行 > 開始偵錯」
4. 選擇「Debug Current Test」

#### 方法 2：除錯目前套件的所有測試

1. 開啟任何測試檔案
2. 按 `F5`
3. 選擇「Debug All Tests in Current Package」

#### 方法 3：除錯特定分類

1. 按 `F5`
2. 選擇以下其中一個選項：
   - **Debug LeetCode Tests** - 除錯所有 LeetCode 題目
   - **Debug ITS Tests** - 除錯所有 ITS 題目
   - **Debug Custom Tests** - 除錯所有自訂題目
   - **Debug All Tests** - 除錯所有測試

#### 設定中斷點

- 在行號左側點擊設定中斷點
- 右鍵點擊中斷點可設定條件中斷

## 常用指令

| 指令 | 說明 |
| ------ | ------ |
| `go test ./test/...` | 執行所有測試 |
| `go test ./test/... -v` | 執行所有測試（詳細輸出） |
| `go test ./test/leet -v` | 執行 LeetCode 測試 |
| `go test ./test/its -v` | 執行 ITS 測試 |
| `go test ./test/custom -v` | 執行自訂題目測試 |
| `go test -cover ./test/...` | 執行測試並顯示覆蓋率 |
| `go test -bench=.` | 執行效能測試 |
| `go fmt ./...` | 格式化所有程式碼 |
| `go vet ./...` | 執行靜態分析 |
| `go mod tidy` | 整理相依套件 |

## 設計原則

### 實作與測試分離？

1. **清晰的關注點分離**：實作專注於演算法邏輯，測試專注於驗證
2. **更好的組織結構**：所有測試集中在 `test/` 目錄，易於管理
4. **便於除錯**：可以針對特定分類（leet/its/custom）執行或除錯

### 目錄命名規則

- **leet/**：LeetCode 題目，使用官方編號命名（如 `0001-two-sum`）
- **its/**：ITS 題目
- **custom/**：自訂題目組
- **test/**：所有測試，依分類建立子目錄

## 技巧與建議

1. **使用表格驅動測試**：將多個測試案例放在 slice 中，結構清晰
2. **加入效能測試**：使用 Benchmark 函式測量執行效能
3. **撰寫輔助函式**：在測試檔案中建立輔助函式處理常見操作（如建立鏈結串列）
4. **使用描述性的測試名稱**：清楚命名測試案例，便於理解測試內容
5. **善用除錯功能**：使用 VS Code 的除錯功能逐步執行程式碼
6. **函式名稱使用大寫**：Go 的匯出規則要求公開函式必須大寫開頭

## Go 語言教學文件

- **[Go Map 教學](docs/go-map.md)**
  - Map 的基本概念與語法
  - `map[int]int` 型別詳解
  - Map 的各種操作（新增、讀取、刪除、遍歷）
  - Two Sum 中的 Map 使用實例
  - 常見錯誤與最佳實踐

- **[Comma-Ok 慣用法](docs/go-comma-ok.md)**
  - `j, found := numMap[complement]` 語法解析
  - 為什麼需要 Comma-Ok？
  - 完整範例與應用場景
  - 與其他語言特性的比較

- **[Benchmark 效能測試](docs/go-benchmark.md)**
  - `*testing.B` 型別完整說明
  - `b.N` 的運作原理
  - 如何撰寫 Benchmark
  - 效能測試最佳實踐
  - 常見陷阱與避免方法

- **[指標與結構體](docs/go-pointers-structs.md)**
  - `&ListNode{}` 完整解析
  - 指標基礎：`*` 和 `&` 符號
  - 結構體的定義與使用
  - Dummy Node 模式
  - nil 指標處理
  - 記憶體管理基礎

- **[解題思路與虛擬碼](docs/pseudo.md)**
  - 所有題目的詳細解題思路
  - 演算法分析與時間/空間複雜度
  - 虛擬碼（Pseudo Code）
  - 執行範例與視覺化過程
  - Go 實作重點說明
  - 解題技巧總結
