# Go Comma-Ok 慣用法教學

## 什麼是 Comma-Ok？

Comma-Ok（逗號-確認）是 Go 語言中一個常見的**慣用法（idiom）**，用於安全地從 map 中讀取值，並同時檢查鍵是否存在。

## 基本語法

```go
value, ok := myMap[key]
```

### 語法解析

- **`value`**：如果鍵存在，這是對應的值；如果不存在，這是值型別的零值
- **`ok`**：布林值
  - `true`：鍵存在於 map 中
  - `false`：鍵不存在於 map 中
- **`myMap[key]`**：從 map 讀取鍵對應的值

## Two Sum 中的實例

讓我們看看 Two Sum 中的使用：

```go
if j, found := numMap[complement]; found {
    return []int{j, i}
}
```

### 詳細拆解

```go
j, found := numMap[complement]
//↑  ↑      ↑      ↑
//│  │      │      └─ 要查找的鍵
//│  │      └─ map 變數
//│  └─ 布林值：鍵是否存在
//└─ 值：如果存在則為實際值，否則為零值

if found {
    // 鍵存在，可以安全使用 j
    return []int{j, i}
}
```

## 為什麼需要 Comma-Ok？

### 問題：直接讀取的風險

```go
numMap := make(map[int]int)
numMap[5] = 10

// 直接讀取
value := numMap[5]   // value = 10 ✓
value2 := numMap[99] // value2 = 0 ？

// 問題：我們無法區分：
// 1. 鍵 99 不存在（回傳零值 0）
// 2. 鍵 99 存在，但值就是 0
```

### 解決方案：使用 Comma-Ok

```go
numMap := make(map[int]int)
numMap[5] = 10
numMap[0] = 0  // 特意將值設為 0

// 使用 Comma-Ok
if value, ok := numMap[99]; ok {
    fmt.Println("鍵 99 存在，值是:", value)
} else {
    fmt.Println("鍵 99 不存在")  // 會執行這個
}

if value, ok := numMap[0]; ok {
    fmt.Println("鍵 0 存在，值是:", value)  // 會執行這個，value = 0
} else {
    fmt.Println("鍵 0 不存在")
}
```

## 完整範例

### 範例 1：檢查並使用值

```go
ages := map[string]int{
    "Alice": 25,
    "Bob":   30,
}

// 安全讀取
if age, exists := ages["Alice"]; exists {
    fmt.Printf("Alice 的年齡是 %d\n", age)
} else {
    fmt.Println("找不到 Alice")
}

// 簡寫：只檢查存在性
if _, exists := ages["Charlie"]; exists {
    fmt.Println("Charlie 存在")
} else {
    fmt.Println("Charlie 不存在")  // 會執行這個
}
```

### 範例 2：Two Sum 完整邏輯

```go
func TwoSum(nums []int, target int) []int {
    numMap := make(map[int]int)

    for i, num := range nums {
        complement := target - num

        // Comma-Ok 檢查
        if j, found := numMap[complement]; found {
            // 找到了！complement 存在於 map 中
            // j 是 complement 的索引
            return []int{j, i}
        }

        // 當前數字尚未找到配對，存入 map
        numMap[num] = i
    }

    return []int{}
}
```

### 範例 3：字元計數

```go
func countChars(s string) map[rune]int {
    counts := make(map[rune]int)

    for _, char := range s {
        // 使用 Comma-Ok 取得當前計數
        if count, exists := counts[char]; exists {
            counts[char] = count + 1
        } else {
            counts[char] = 1
        }
    }

    return counts
}

// 更簡潔的寫法（利用零值特性）
func countCharsSimple(s string) map[rune]int {
    counts := make(map[rune]int)

    for _, char := range s {
        counts[char]++  // 不存在時自動從 0 開始
    }

    return counts
}
```

## Comma-Ok 的變體

### 1. 只檢查存在性（忽略值）

```go
if _, exists := myMap[key]; exists {
    fmt.Println("鍵存在")
}
```

使用 `_`（底線）忽略值，只關心鍵是否存在。

### 2. 不使用 if，單獨賦值

```go
value, ok := myMap[key]

// 稍後再檢查
if ok {
    fmt.Println("值是:", value)
}
```

### 3. 搭配 return

```go
// Two Sum 的做法
if j, found := numMap[complement]; found {
    return []int{j, i}
}
```

## Comma-Ok 在其他場景的應用

### 1. Type Assertion（型別斷言）

```go
var i interface{} = "hello"

// 檢查型別轉換是否成功
if s, ok := i.(string); ok {
    fmt.Println("這是字串:", s)
} else {
    fmt.Println("不是字串")
}
```

### 2. Channel 接收

```go
ch := make(chan int)

// 檢查 channel 是否已關閉
if value, ok := <-ch; ok {
    fmt.Println("收到值:", value)
} else {
    fmt.Println("Channel 已關閉")
}
```

## 常見模式

### 模式 1：查找並返回

```go
// 在 map 中查找，找到就返回
if value, found := myMap[key]; found {
    return value
}
return defaultValue
```

### 模式 2：查找並修改

```go
// 檢查後再決定如何更新
if count, exists := counterMap[key]; exists {
    counterMap[key] = count + 1
} else {
    counterMap[key] = 1
}
```

### 模式 3：存在性檢查

```go
// 只檢查鍵是否存在
if _, exists := myMap[key]; !exists {
    myMap[key] = defaultValue
}
```

## 最佳實踐

### ✅ 推薦做法

```go
// 1. 當需要使用值時，使用 Comma-Ok
if value, ok := myMap[key]; ok {
    // 使用 value
    fmt.Println(value)
}

// 2. 只檢查存在性時，忽略值
if _, exists := myMap[key]; exists {
    fmt.Println("鍵存在")
}

// 3. 變數命名要有意義
if index, found := numMap[complement]; found {
    return index
}
```

### ❌ 不推薦做法

```go
// 1. 直接讀取，無法區分零值和不存在
value := myMap[key]  // 如果不存在會是 0，但值也可能是 0

// 2. 變數名稱不清楚
if j, b := m[k]; b {  // b 代表什麼？
    return j
}
```

## 效能考量

Comma-Ok 不會影響效能，因為：
- Map 查找只執行一次
- `ok` 只是額外的布林值回傳
- 編譯器會優化

```go
// 這兩個效能相同
value := myMap[key]           // 一次查找
value, ok := myMap[key]       // 一次查找 + 布林值
```

## 練習題

試著用 Comma-Ok 解決以下問題：

1. **安全取值**：從 map 中安全地取得值，如果不存在則使用預設值
2. **去重**：使用 map 移除陣列中的重複元素
3. **字母異位詞**：判斷兩個字串是否由相同字母組成
4. **第一個唯一字元**：找出字串中第一個只出現一次的字元

## 總結

Comma-Ok 慣用法的核心優勢：
1. **安全**：能明確區分「值為零值」和「鍵不存在」
2. **簡潔**：一行程式碼完成查找和檢查
3. **慣用**：符合 Go 語言的設計哲學

記住這個模式：
```go
value, ok := myMap[key]
if ok {
    // 使用 value
}
```

這是 Go 開發者必備的技能！
