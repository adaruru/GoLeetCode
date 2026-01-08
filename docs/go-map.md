# Go Map 教學

## 什麼是 Map？

Map 是 Go 語言中的**關聯陣列（Associative Array）**或**字典（Dictionary）**資料結構。它儲存**鍵值對（Key-Value Pairs）**，可以透過鍵快速查找對應的值。

## 基本語法

### 宣告 Map

```go
// 方法 1: 使用 make 函式（最常用）
numMap := make(map[int]int)

// 方法 2: 宣告並初始化
ages := map[string]int{
    "Alice": 25,
    "Bob":   30,
}

// 方法 3: 只宣告（nil map，無法使用）
var m map[string]int  // 不推薦，需要先 make 才能使用
```

### Map 的型別格式

```go
map[KeyType]ValueType
```

- **`map`**：關鍵字
- **`KeyType`**：鍵的型別（必須是可比較的型別）
- **`ValueType`**：值的型別（可以是任何型別）

## 常見的 Map 型別

### 1. `map[int]int` - 整數對整數

```go
// Two Sum 問題中使用
numMap := make(map[int]int)

// 儲存：數字 -> 索引
numMap[2] = 0   // 數字 2 在索引 0
numMap[7] = 1   // 數字 7 在索引 1
numMap[11] = 2  // 數字 11 在索引 2
```

**用途**：
- 記錄數字出現的位置
- 計數器
- 數值映射

### 2. `map[string]int` - 字串對整數

```go
wordCount := make(map[string]int)

// 統計單字出現次數
wordCount["hello"] = 3
wordCount["world"] = 2
```

**用途**：
- 單字計數
- 名稱到數字的映射

### 3. `map[string]string` - 字串對字串

```go
translations := make(map[string]string)

translations["hello"] = "你好"
translations["goodbye"] = "再見"
```

**用途**：
- 翻譯字典
- 設定檔

## Map 的基本操作

### 1. 新增或更新元素

```go
numMap := make(map[int]int)

// 新增
numMap[5] = 10

// 更新（如果鍵已存在）
numMap[5] = 20  // 覆蓋原本的值
```

### 2. 讀取元素

```go
// 直接讀取
value := numMap[5]  // 如果鍵不存在，回傳零值（int 的零值是 0）

// 安全讀取（推薦）
value, exists := numMap[5]
if exists {
    fmt.Println("找到了，值是:", value)
} else {
    fmt.Println("鍵不存在")
}
```

### 3. 刪除元素

```go
delete(numMap, 5)  // 刪除鍵為 5 的元素
```

### 4. 檢查鍵是否存在

```go
_, exists := numMap[5]
if exists {
    fmt.Println("鍵 5 存在")
}
```

### 5. 取得 Map 的長度

```go
length := len(numMap)
fmt.Println("Map 有", length, "個元素")
```

### 6. 遍歷 Map

```go
for key, value := range numMap {
    fmt.Printf("鍵: %d, 值: %d\n", key, value)
}

// 只要鍵
for key := range numMap {
    fmt.Println("鍵:", key)
}

// 只要值
for _, value := range numMap {
    fmt.Println("值:", value)
}
```

## Two Sum 中的 Map 使用範例

讓我們看看 Two Sum 問題如何使用 `map[int]int`：

```go
func TwoSum(nums []int, target int) []int {
    numMap := make(map[int]int)  // 建立 map：數字 -> 索引

    for i, num := range nums {
        complement := target - num

        // 檢查 complement 是否在 map 中
        if j, found := numMap[complement]; found {
            return []int{j, i}
        }

        // 將當前數字和索引存入 map
        numMap[num] = i
    }

    return []int{}
}
```

### 執行過程範例

```go
nums := []int{2, 7, 11, 15}
target := 9
```

| 迴圈 | i | num | complement | numMap 狀態 | 動作 |
|------|---|-----|------------|-------------|------|
| 1 | 0 | 2 | 7 | {} | 7 不在 map 中，存入 {2: 0} |
| 2 | 1 | 7 | 2 | {2: 0} | 2 在 map 中！找到答案 [0, 1] |

## Map 的特性

### 1. 無序性

Map 中的元素**沒有固定順序**，每次遍歷的順序可能不同。

```go
m := map[string]int{"a": 1, "b": 2, "c": 3}

// 每次執行順序可能不同
for k, v := range m {
    fmt.Println(k, v)
}
```

### 2. 鍵的唯一性

Map 中的鍵是唯一的，重複的鍵會覆蓋舊值。

```go
m := make(map[string]int)
m["age"] = 25
m["age"] = 30  // 覆蓋，現在 m["age"] == 30
```

### 3. 零值處理

讀取不存在的鍵，會回傳值型別的零值。

```go
m := make(map[string]int)
value := m["notexist"]  // value == 0（int 的零值）
```

### 4. 參考型別

Map 是參考型別，傳遞給函式時不會複製整個 map。

```go
func modify(m map[string]int) {
    m["key"] = 100  // 會影響原本的 map
}

m := make(map[string]int)
modify(m)
fmt.Println(m["key"])  // 輸出: 100
```

## Map vs Array/Slice

| 特性 | Map | Array/Slice |
|------|-----|-------------|
| 存取方式 | 透過鍵（任意型別） | 透過索引（整數） |
| 順序 | 無序 | 有序 |
| 查找速度 | O(1) 平均 | O(n) 需遍歷 |
| 適用場景 | 快速查找、關聯資料 | 順序資料、索引存取 |

## 常見錯誤

### 1. 使用 nil map

```go
var m map[string]int  // m 是 nil
m["key"] = 1          // 執行時錯誤：panic!

// 正確做法
m = make(map[string]int)
m["key"] = 1  // OK
```

### 2. 並行存取 map

Map 不是執行緒安全的，多個 goroutine 同時讀寫會造成問題。

```go
// 需要使用 sync.Map 或加鎖
import "sync"

var mu sync.Mutex
m := make(map[string]int)

mu.Lock()
m["key"] = 1
mu.Unlock()
```

## 效能考量

### 時間複雜度

- **新增/讀取/刪除**：平均 O(1)
- **最壞情況**：O(n)（極少發生）

### 空間複雜度

- Map 會動態調整大小
- 可以預先分配容量以提升效能：

```go
// 預期會有 1000 個元素
m := make(map[int]int, 1000)
```

## 實戰練習

試著用 map 解決以下問題：

1. **字元計數**：統計字串中每個字元出現的次數
2. **找重複**：找出陣列中第一個重複的元素
3. **兩數之和**：已經學過了！
4. **群組字謎**：將相同字母組成的單字分組

## 延伸閱讀

- [Go 官方文件 - Maps](https://go.dev/blog/maps)
- [Effective Go - Maps](https://go.dev/doc/effective_go#maps)
- [comma-ok 慣用法](go-comma-ok.md)
