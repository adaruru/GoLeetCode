# Go Benchmark 效能測試教學

## 什麼是 Benchmark？

Benchmark（效能測試）是用來**測量程式碼執行效能**的工具，幫助您了解：
- 函式執行需要多少時間
- 使用了多少記憶體
- 是否有效能瓶頸

## 基本概念

### testing.B 型別

`*testing.B` 是 Go 標準函式庫提供的效能測試型別，類似於單元測試的 `*testing.T`。

```go
func BenchmarkMyFunction(b *testing.B) {
    // b 提供各種效能測試功能
}
```

| 測試類型 | 參數型別 | 函式命名 | 用途 |
|---------|---------|---------|------|
| 單元測試 | `*testing.T` | `Test...` | 驗證正確性 |
| 效能測試 | `*testing.B` | `Benchmark...` | 測量效能 |

## 第一個 Benchmark

### 基本範例

```go
func BenchmarkTwoSum(b *testing.B) {
    nums := []int{2, 7, 11, 15}
    target := 9

    for i := 0; i < b.N; i++ {
        TwoSum(nums, target)
    }
}
```

### 執行 Benchmark

```bash
# 執行所有 benchmark
go test -bench=.

# 執行特定 benchmark
go test -bench=BenchmarkTwoSum

# 包含記憶體統計
go test -bench=. -benchmem
```

### 輸出解析

```
BenchmarkTwoSum-12    45217324    26.43 ns/op    16 B/op    1 allocs/op
```

| 欄位 | 意義 |
|------|------|
| `BenchmarkTwoSum-12` | 測試名稱-CPU核心數 |
| `45217324` | 執行次數（b.N） |
| `26.43 ns/op` | 平均每次執行時間 |
| `16 B/op` | 平均每次分配的記憶體 |
| `1 allocs/op` | 平均每次記憶體分配次數 |

## b.N 的運作原理

### 什麼是 b.N？

`b.N` 是 Go **自動調整的執行次數**，確保測試執行足夠長的時間以獲得穩定的結果。

```go
for i := 0; i < b.N; i++ {
    // 這個迴圈會執行 b.N 次
    TwoSum(nums, target)
}
```

### Go 如何決定 b.N？

```
1. 初始：b.N = 1，執行測試
   ↓
2. 評估：執行時間夠嗎？
   ↓
3a. 太快 → 增加 b.N（例如：1 → 100 → 10000）
3b. 夠久 → 完成測試
   ↓
4. 重複步驟 2-3，直到執行至少 1 秒
   ↓
5. 回報結果
```

### 範例：不同速度的函式

```go
// 快速函式：需要執行數百萬次
func BenchmarkFastFunction(b *testing.B) {
    for i := 0; i < b.N; i++ {
        _ = 1 + 1  // b.N 可能是 1000000000
    }
}

// 慢速函式：只需執行數百次
func BenchmarkSlowFunction(b *testing.B) {
    for i := 0; i < b.N; i++ {
        time.Sleep(10 * time.Millisecond)  // b.N 可能是 100
    }
}
```

## testing.B 提供的功能

### 1. 計時控制

```go
func BenchmarkWithSetup(b *testing.B) {
    // 準備階段（不計時）
    data := generateLargeData()

    // 重置計時器，排除準備工作
    b.ResetTimer()

    // 這裡開始計時
    for i := 0; i < b.N; i++ {
        processData(data)
    }
}
```

### 2. 暫停/繼續計時

```go
func BenchmarkWithPause(b *testing.B) {
    for i := 0; i < b.N; i++ {
        b.StopTimer()
        // 不計時的準備工作
        data := prepareData()
        b.StartTimer()

        // 計時的實際測試
        processData(data)
    }
}
```

### 3. 記憶體統計

```go
func BenchmarkMemory(b *testing.B) {
    // 啟用記憶體統計報告
    b.ReportAllocs()

    for i := 0; i < b.N; i++ {
        // 會報告記憶體分配情況
        _ = make([]int, 1000)
    }
}
```

### 4. 平行測試

```go
func BenchmarkParallel(b *testing.B) {
    b.RunParallel(func(pb *testing.PB) {
        for pb.Next() {
            // 在多個 goroutine 中平行執行
            TwoSum([]int{2, 7, 11, 15}, 9)
        }
    })
}
```

### 5. 設定執行次數

```go
func BenchmarkSetN(b *testing.B) {
    // 通常不需要手動設定
    b.N = 1000  // 強制執行 1000 次
}
```

## 完整 Benchmark 範例

### Two Sum Benchmark

```go
func BenchmarkTwoSum(b *testing.B) {
    nums := []int{2, 7, 11, 15}
    target := 9

    for i := 0; i < b.N; i++ {
        twosum.TwoSum(nums, target)
    }
}
```

### Bubble Sort Benchmark（多種情境）

```go
func BenchmarkBubbleSort(b *testing.B) {
    // 小陣列
    b.Run("Small-10", func(b *testing.B) {
        nums := []int{64, 34, 25, 12, 22, 11, 90, 88, 45, 50}
        b.ResetTimer()
        for i := 0; i < b.N; i++ {
            input := make([]int, len(nums))
            copy(input, nums)
            BubbleSort(input)
        }
    })

    // 中等陣列
    b.Run("Medium-100", func(b *testing.B) {
        nums := make([]int, 100)
        for i := 0; i < 100; i++ {
            nums[i] = 100 - i
        }
        b.ResetTimer()
        for i := 0; i < b.N; i++ {
            input := make([]int, len(nums))
            copy(input, nums)
            BubbleSort(input)
        }
    })

    // 已排序（最佳情況）
    b.Run("BestCase-Sorted", func(b *testing.B) {
        nums := make([]int, 100)
        for i := 0; i < 100; i++ {
            nums[i] = i
        }
        b.ResetTimer()
        for i := 0; i < b.N; i++ {
            input := make([]int, len(nums))
            copy(input, nums)
            BubbleSort(input)
        }
    })
}
```

## 執行 Benchmark 的進階選項

### 基本執行

```bash
# 執行所有 benchmark
go test -bench=.

# 執行特定 benchmark
go test -bench=BenchmarkTwoSum

# 使用正則表達式
go test -bench='Bubble.*'
```

### 記憶體統計

```bash
# 顯示記憶體分配資訊
go test -bench=. -benchmem

# 輸出範例：
# BenchmarkTwoSum-12    45217324    26.43 ns/op    16 B/op    1 allocs/op
#                                                     ↑          ↑
#                                               每次分配   分配次數
```

### 控制執行時間

```bash
# 執行至少 5 秒
go test -bench=. -benchtime=5s

# 強制執行固定次數
go test -bench=. -benchtime=1000000x

# 執行 3 輪（提高準確性）
go test -bench=. -count=3
```

### CPU 設定

```bash
# 使用特定數量的 CPU
go test -bench=. -cpu=1,2,4

# 輸出範例：
# BenchmarkTwoSum      45217324    26.43 ns/op
# BenchmarkTwoSum-2    46891023    25.12 ns/op
# BenchmarkTwoSum-4    47234189    24.98 ns/op
```

### 儲存結果

```bash
# 儲存到檔案
go test -bench=. -benchmem > benchmark.txt

# 比較兩次結果（需要 benchstat 工具）
go test -bench=. > old.txt
# 修改程式碼後
go test -bench=. > new.txt
benchstat old.txt new.txt
```

## 效能優化流程

### 1. 建立基準測試

```go
func BenchmarkOriginal(b *testing.B) {
    for i := 0; i < b.N; i++ {
        originalFunction()
    }
}
```

### 2. 執行並記錄結果

```bash
go test -bench=. -benchmem > before.txt
```

### 3. 優化程式碼

```go
func optimizedFunction() {
    // 改進的實作
}
```

### 4. 比較結果

```bash
go test -bench=. -benchmem > after.txt
benchstat before.txt after.txt
```

## 常見陷阱

### 1. 編譯器優化

```go
// ❌ 錯誤：結果可能被優化掉
func BenchmarkBad(b *testing.B) {
    for i := 0; i < b.N; i++ {
        TwoSum([]int{2, 7}, 9)  // 結果未使用，可能被優化
    }
}

// ✅ 正確：儲存結果防止優化
var result []int

func BenchmarkGood(b *testing.B) {
    var r []int
    for i := 0; i < b.N; i++ {
        r = TwoSum([]int{2, 7}, 9)
    }
    result = r  // 防止編譯器優化
}
```

### 2. 在迴圈內準備資料

```go
// ❌ 錯誤：資料準備也被計時
func BenchmarkBad(b *testing.B) {
    for i := 0; i < b.N; i++ {
        nums := []int{2, 7, 11, 15}  // 每次都建立
        TwoSum(nums, 9)
    }
}

// ✅ 正確：在迴圈外準備
func BenchmarkGood(b *testing.B) {
    nums := []int{2, 7, 11, 15}  // 只建立一次
    for i := 0; i < b.N; i++ {
        TwoSum(nums, 9)
    }
}
```

### 3. 忘記重置計時器

```go
// ❌ 錯誤：準備工作被計時
func BenchmarkBad(b *testing.B) {
    data := expensiveSetup()  // 這會被計時！
    for i := 0; i < b.N; i++ {
        process(data)
    }
}

// ✅ 正確：重置計時器
func BenchmarkGood(b *testing.B) {
    data := expensiveSetup()
    b.ResetTimer()  // 排除準備時間
    for i := 0; i < b.N; i++ {
        process(data)
    }
}
```

## 實戰範例

### 比較不同演算法

```go
// 方法 1：使用 map
func BenchmarkTwoSumMap(b *testing.B) {
    nums := []int{2, 7, 11, 15}
    target := 9
    for i := 0; i < b.N; i++ {
        TwoSumMap(nums, target)
    }
}

// 方法 2：暴力法
func BenchmarkTwoSumBrute(b *testing.B) {
    nums := []int{2, 7, 11, 15}
    target := 9
    for i := 0; i < b.N; i++ {
        TwoSumBrute(nums, target)
    }
}
```

執行結果可能顯示：
```
BenchmarkTwoSumMap-12      45217324    26.43 ns/op
BenchmarkTwoSumBrute-12    30145821    39.82 ns/op
```
→ Map 方法快約 50%！

## 最佳實踐

### ✅ 推薦做法

1. **命名清楚**：`BenchmarkFunctionName`
2. **準備工作放外面**：不要在迴圈內建立測試資料
3. **使用 b.ResetTimer()**：排除準備時間
4. **測試多種情境**：使用 `b.Run()` 建立子測試
5. **儲存結果**：防止編譯器優化

### ❌ 避免做法

1. 在迴圈內準備資料
2. 忘記重置計時器
3. 測試資料太小或不真實
4. 忽略記憶體分配

## 總結

Benchmark 的核心要點：
- **`b.N`**：Go 自動調整的執行次數
- **`*testing.B`**：提供計時、記憶體統計等功能
- **命名規則**：`Benchmark` 開頭
- **執行命令**：`go test -bench=.`

記住這個模式：
```go
func BenchmarkMyFunction(b *testing.B) {
    // 準備資料
    data := setupData()
    b.ResetTimer()

    for i := 0; i < b.N; i++ {
        myFunction(data)
    }
}
```

現在您可以開始測量和優化您的 Go 程式碼了！
