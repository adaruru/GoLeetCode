# Go 指標與結構體教學

本文件深入說明 Go 語言中的指標（Pointer）和結構體（Struct），重點解析專案中常見的 `&ListNode{}` 語法。

## 結構體基礎

### Struct?

結構體（Struct）是 Go 中用來組合多個欄位的複合型別，類似其他語言的 class 或 object。

### 定義結構體

```go
// 定義鏈結串列節點
type ListNode struct {
    Val  int        // 節點的值
    Next *ListNode  // 指向下一個節點的指標
}
```

### 結構體的欄位

| 欄位 | 型別 | 說明 |
|------|------|------|
| `Val` | `int` | 儲存節點的整數值 |
| `Next` | `*ListNode` | 指向下一個 ListNode 的指標（可以是 nil） |

### 建立結構體實例

```go
// 方法 1：宣告並初始化所有欄位
node1 := ListNode{Val: 5, Next: nil}

// 方法 2：只初始化部分欄位（其他為零值）
node2 := ListNode{Val: 10}  // Next 自動為 nil

// 方法 3：按順序初始化（不推薦）
node3 := ListNode{5, nil}

// 方法 4：先宣告，後賦值
var node4 ListNode
node4.Val = 15
node4.Next = nil
```

## 指標基礎

### Pointer?

指標（Pointer）是一個變數，儲存另一個變數的**記憶體位址**。

### 為什麼需要指標？

1. **修改原始資料**：函式可以直接修改傳入的資料
2. **節省記憶體**：傳遞大型結構體時，指標只佔 8 bytes（64位元系統）
3. **建立複雜資料結構**：鏈結串列、樹等需要節點互相引用

### 指標符號

| 符號 | 名稱 | 用途 | 範例 |
|------|------|------|------|
| `*` | 星號 | 1. 宣告指標型別<br>2. 取值（dereference） | `*int`<br>`*ptr` |
| `&` | 取址符號 | 取得變數的記憶體位址 | `&variable` |

### 指標基本操作

```go
// 宣告普通變數
x := 42

// 取得 x 的位址（使用 &）
ptr := &x  // ptr 是指向 int 的指標，型別是 *int

// 透過指標取值（使用 *）
value := *ptr  // value = 42

// 透過指標修改原始值
*ptr = 100  // x 現在是 100
```

### 視覺化說明

```
記憶體配置：
┌─────────────┬──────────┐
│  變數名稱   │   位址   │   值
├─────────────┼──────────┤
│  x          │ 0x1000   │   42
│  ptr        │ 0x2000   │   0x1000  (指向 x 的位址)
└─────────────┴──────────┘

&x   → 取得 x 的位址 → 0x1000
*ptr → 透過 ptr 取得它指向的值 → 42
```

---

## &ListNode{} 完整解析

### 語法拆解

```go
&ListNode{}
│    │    │
│    │    └─ 空的初始化（使用零值）
│    └─ 結構體型別名稱
└─ 取址符號（建立指標）
```

### 等價寫法

```go
// 寫法 1：&ListNode{}（最簡潔）
dummy := &ListNode{}

// 寫法 2：分兩步
node := ListNode{}   // 建立結構體
dummy := &node       // 取得指標

// 寫法 3：使用 new（較少用）
dummy := new(ListNode)
```

### 這三種寫法的差異

| 寫法 | 型別 | 初始值 | 記憶體位置 |
|------|------|--------|-----------|
| `ListNode{}` | `ListNode` | Val=0, Next=nil | 堆疊 stack 或堆積 heap |
| `&ListNode{}` | `*ListNode` | Val=0, Next=nil | 堆積 heap |
| `new(ListNode)` | `*ListNode` | Val=0, Next=nil | 堆積 heap |

### 為什麼使用 &ListNode{}？

#### 原因 1：需要回傳指標

```go
// ✅ 正確：回傳指標
func AddTwoNumbers(l1 *ListNode, l2 *ListNode) *ListNode {
    dummy := &ListNode{}  // 建立指標
    return dummy.Next     // 可以回傳指標
}

// ❌ 錯誤：無法回傳指標
func AddTwoNumbers(l1 *ListNode, l2 *ListNode) *ListNode {
    dummy := ListNode{}   // 建立一般結構體
    return &dummy.Next    // 編譯錯誤！
}
```

#### 原因 2：避免複製

```go
// 使用指標：只傳遞 8 bytes 的位址
func process(node *ListNode) {
    // 直接修改原始節點
    node.Val = 100
}

// 不使用指標：複製整個結構體
func process(node ListNode) {
    // 修改的是副本，不影響原始節點
    node.Val = 100
}
```

#### 原因 3：建立鏈結串列

```go
// 鏈結串列需要節點互相引用
node1 := &ListNode{Val: 1}
node2 := &ListNode{Val: 2}
node1.Next = node2  // node1 指向 node2
```

### 實際使用範例

#### Add Two Numbers 中的應用

```go
func AddTwoNumbers(l1 *ListNode, l2 *ListNode) *ListNode {
    // 建立 dummy 節點
    dummy := &ListNode{}  // 型別：*ListNode
    //       │└────────┘
    //       │    └─ 建立結構體，Val=0, Next=nil
    //       └─ 取得指標

    current := dummy  // current 也是 *ListNode
    carry := 0

    for l1 != nil || l2 != nil || carry > 0 {
        sum := carry

        if l1 != nil {
            sum += l1.Val
            l1 = l1.Next
        }

        if l2 != nil {
            sum += l2.Val
            l2 = l2.Next
        }

        carry = sum / 10

        // 建立新節點（也是指標）
        current.Next = &ListNode{Val: sum % 10}
        //             │└──────────────────────┘
        //             │         └─ Val 設為 sum % 10，Next 為 nil
        //             └─ 建立指標

        current = current.Next
    }

    return dummy.Next  // 回傳第一個真實節點
}
```

#### 為什麼需要 dummy 節點？

```go
// ❌ 不使用 dummy：複雜且容易出錯
func AddTwoNumbers(l1 *ListNode, l2 *ListNode) *ListNode {
    var head *ListNode    // 儲存頭節點
    var current *ListNode // 當前節點

    // 第一次需要特殊處理
    if /* 條件 */ {
        head = &ListNode{Val: /* ... */}
        current = head
    }

    // 後續節點處理
    // ...

    return head
}

// ✅ 使用 dummy：簡潔且一致
func AddTwoNumbers(l1 *ListNode, l2 *ListNode) *ListNode {
    dummy := &ListNode{}  // dummy 節點
    current := dummy

    // 所有節點都用相同方式處理
    current.Next = &ListNode{Val: /* ... */}
    current = current.Next

    return dummy.Next  // 略過 dummy，回傳第一個真實節點
}
```

---

## 實際應用範例

### 範例 1：建立鏈結串列

```go
// 建立 1 -> 2 -> 3
func createList() *ListNode {
    // 方法 1：逐個建立
    node3 := &ListNode{Val: 3, Next: nil}
    node2 := &ListNode{Val: 2, Next: node3}
    node1 := &ListNode{Val: 1, Next: node2}
    return node1

    // 方法 2：一次建立（嵌套寫法）
    return &ListNode{
        Val: 1,
        Next: &ListNode{
            Val: 2,
            Next: &ListNode{
                Val: 3,
                Next: nil,
            },
        },
    }
}
```

### 範例 2：遍歷鏈結串列

```go
func printList(head *ListNode) {
    current := head

    for current != nil {
        fmt.Print(current.Val, " ")
        current = current.Next
    }
    fmt.Println()
}

// 使用
head := &ListNode{Val: 1, Next: &ListNode{Val: 2}}
printList(head)  // 輸出：1 2
```

### 範例 3：修改鏈結串列

```go
// 將所有節點的值加倍
func doubleValues(head *ListNode) {
    current := head

    for current != nil {
        current.Val *= 2  // 直接修改原始節點
        current = current.Next
    }
}

// 使用
head := &ListNode{Val: 1, Next: &ListNode{Val: 2}}
doubleValues(head)
// 現在 head 是 2 -> 4
```

### 範例 4：插入節點

```go
// 在指定節點後插入新節點
func insertAfter(node *ListNode, val int) {
    if node == nil {
        return
    }

    newNode := &ListNode{
        Val:  val,
        Next: node.Next,  // 新節點指向原本的下一個節點
    }
    node.Next = newNode  // 當前節點指向新節點
}

// 使用
head := &ListNode{Val: 1, Next: &ListNode{Val: 3}}
insertAfter(head, 2)
// 現在是 1 -> 2 -> 3
```

---

## 常見模式

### 模式 1：Dummy Node 模式

```go
// 用於簡化鏈結串列操作
func process(head *ListNode) *ListNode {
    dummy := &ListNode{Next: head}  // dummy 指向原始頭節點
    current := dummy

    // 處理邏輯
    for current.Next != nil {
        // ... 操作 current.Next
        current = current.Next
    }

    return dummy.Next  // 回傳結果（可能是修改過的 head）
}
```

### 模式 2：雙指標模式

```go
// 快慢指標找中點
func findMiddle(head *ListNode) *ListNode {
    slow := head
    fast := head

    for fast != nil && fast.Next != nil {
        slow = slow.Next      // 慢指標走一步
        fast = fast.Next.Next // 快指標走兩步
    }

    return slow  // 回傳中點
}
```

### 模式 3：前驅節點模式

```go
// 刪除特定值的節點
func deleteValue(head *ListNode, val int) *ListNode {
    dummy := &ListNode{Next: head}
    prev := dummy

    for prev.Next != nil {
        if prev.Next.Val == val {
            prev.Next = prev.Next.Next  // 跳過要刪除的節點
        } else {
            prev = prev.Next
        }
    }

    return dummy.Next
}
```

---

## 零值初始化

### 結構體的零值

```go
type ListNode struct {
    Val  int        // 零值：0
    Next *ListNode  // 零值：nil
}

// 建立節點時不指定值
node := &ListNode{}
// 等同於
node := &ListNode{Val: 0, Next: nil}
```

### 不同型別的零值

| 型別 | 零值 |
|------|------|
| `int` | `0` |
| `string` | `""` |
| `bool` | `false` |
| `*T` (指標) | `nil` |
| `[]T` (slice) | `nil` |
| `map[K]V` | `nil` |

### 零值的好處

```go
// 不需要檢查 Next 是否初始化
node := &ListNode{}
if node.Next == nil {  // 永遠是 true，因為零值是 nil
    fmt.Println("沒有下一個節點")
}
```

---

## nil 指標處理

### nil 的含義

`nil` 表示指標不指向任何記憶體位址。

```go
var node *ListNode  // node 是 nil
if node == nil {
    fmt.Println("node 是 nil")
}
```

### nil 檢查的重要性

```go
// ❌ 危險：沒有檢查 nil
func getValue(node *ListNode) int {
    return node.Val  // 如果 node 是 nil，會 panic!
}

// ✅ 安全：檢查 nil
func getValue(node *ListNode) int {
    if node == nil {
        return 0  // 預設值
    }
    return node.Val
}
```

### 常見的 nil 檢查模式

```go
// 遍歷鏈結串列
func traverse(head *ListNode) {
    current := head

    for current != nil {  // 檢查 nil
        fmt.Println(current.Val)
        current = current.Next
    }
}

// 安全地存取 Next
func hasNext(node *ListNode) bool {
    return node != nil && node.Next != nil
}
```

---

## 指標 vs 值的選擇

### 何時使用指標？

✅ **使用指標**：
- 需要修改原始資料
- 結構體很大（避免複製）
- 建立資料結構（鏈結串列、樹）
- 需要表示「可能不存在」（nil）

### 何時使用值？

✅ **使用值**：
- 小型結構體（2-3 個欄位）
- 不需修改
- 想要獨立副本

### 比較範例

```go
type Point struct {
    X, Y int
}

// 使用值（推薦給小型結構體）
func movePoint(p Point, dx, dy int) Point {
    return Point{X: p.X + dx, Y: p.Y + dy}
}

// 使用指標（推薦給大型結構體或需要修改）
func movePointInPlace(p *Point, dx, dy int) {
    p.X += dx
    p.Y += dy
}
```

---

## 記憶體管理

### 堆積 vs 堆疊

```go
// 堆疊分配（函式結束後回收）
func createOnStack() ListNode {
    return ListNode{Val: 1}  // 在堆疊上
}

// 堆積分配（由 GC 管理）
func createOnHeap() *ListNode {
    return &ListNode{Val: 1}  // 在堆積上
}
```

### Go 的記憶體管理特性

1. **自動垃圾回收**：不需要手動釋放記憶體
2. **逃逸分析**：編譯器自動決定分配位置
3. **安全性**：不會有懸垂指標（dangling pointer）

```go
// 安全：Go 會自動處理
func create() *ListNode {
    node := &ListNode{Val: 1}
    return node  // 即使函式結束，node 仍然有效
}
```

---

## 最佳實踐

### ✅ 推薦做法

1. **使用 &ListNode{} 建立鏈結串列節點**
   ```go
   node := &ListNode{Val: 1, Next: nil}
   ```

2. **使用 dummy 節點簡化邏輯**
   ```go
   dummy := &ListNode{}
   current := dummy
   ```

3. **總是檢查 nil**
   ```go
   if node != nil {
       // 安全操作
   }
   ```

4. **欄位名稱明確初始化**
   ```go
   node := &ListNode{Val: 1, Next: nil}  // 清楚
   ```

### ❌ 避免做法

1. **不檢查 nil 就存取**
   ```go
   value := node.Val  // 危險！
   ```

2. **混淆指標和值**
   ```go
   var node ListNode   // 值
   var ptr *ListNode   // 指標
   // 不要混用
   ```

3. **不必要的複雜寫法**
   ```go
   node := new(ListNode)  // 使用 &ListNode{} 更清楚
   ```

---

## 實戰練習

### 練習 1：反轉鏈結串列

```go
// 將 1 -> 2 -> 3 反轉成 3 -> 2 -> 1
func reverseList(head *ListNode) *ListNode {
    var prev *ListNode
    current := head

    for current != nil {
        next := current.Next  // 儲存下一個節點
        current.Next = prev   // 反轉指標
        prev = current        // 前進
        current = next
    }

    return prev
}
```

### 練習 2：合併兩個排序鏈結串列

```go
func mergeTwoLists(l1 *ListNode, l2 *ListNode) *ListNode {
    dummy := &ListNode{}
    current := dummy

    for l1 != nil && l2 != nil {
        if l1.Val < l2.Val {
            current.Next = l1
            l1 = l1.Next
        } else {
            current.Next = l2
            l2 = l2.Next
        }
        current = current.Next
    }

    // 連接剩餘節點
    if l1 != nil {
        current.Next = l1
    } else {
        current.Next = l2
    }

    return dummy.Next
}
```

## 總結

### 關鍵要點

1. **`&ListNode{}`** = 建立 ListNode 並取得指標
2. **指標**讓我們能修改原始資料並建立複雜資料結構
3. **Dummy 節點**是處理鏈結串列的常見技巧
4. **總是檢查 nil** 避免 panic
5. **Go 會自動管理記憶體**，不需要擔心釋放

### 記住這個模式

```go
// 標準的鏈結串列處理模式
func processLinkedList(head *ListNode) *ListNode {
    dummy := &ListNode{}  // 建立 dummy
    current := dummy      // 當前指標

    // 處理邏輯
    for /* 條件 */ {
        current.Next = &ListNode{Val: /* ... */}
        current = current.Next
    }

    return dummy.Next  // 回傳結果
}
```
