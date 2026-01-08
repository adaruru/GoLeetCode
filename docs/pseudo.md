# 解題思路與虛擬碼

本文件包含專案中所有題目的解題思路、演算法分析和虛擬碼（Pseudo Code）。

## 目錄

- [LeetCode 題目](#leetcode-題目)
  - [0001 - Two Sum](#0001---two-sum)
  - [0002 - Add Two Numbers](#0002---add-two-numbers)
- [Custom 自訂題目](#custom-自訂題目)
  - [001 - Bubble Sort](#001---bubble-sort)

---

## LeetCode 題目

### 0001 - Two Sum

**題目**：給定一個整數陣列 `nums` 和一個目標值 `target`，找出陣列中兩個數字相加等於目標值的索引。

**難度**：Easy

#### 解題思路

##### 方法 1：暴力法（不推薦）

**核心想法**：

- 使用雙層迴圈，嘗試所有可能的數字組合
- 檢查每一對數字的和是否等於目標值

**優點**：

- 實作簡單，容易理解
- 不需要額外空間

**缺點**：

- 時間複雜度高 O(n²)
- 對大型陣列效率很差

**虛擬碼**：

```
function twoSumBrute(nums, target):
    n = length of nums

    for i from 0 to n-2:
        for j from i+1 to n-1:
            if nums[i] + nums[j] == target:
                return [i, j]

    return []  // 找不到
```

**時間複雜度**：O(n²)
**空間複雜度**：O(1)

##### 方法 2：Hash Map（推薦）

**核心想法**：

- 使用 Hash Map 記錄已經看過的數字和它們的索引
- 對於每個數字 `num`，計算 `complement = target - num`
- 檢查 `complement` 是否已經在 Hash Map 中
- 如果在，直接返回兩個索引
- 如果不在，將當前數字和索引存入 Hash Map

**為什麼這樣可行？**

- 如果 `a + b = target`，那麼 `b = target - a`
- 當我們看到 `a` 時，我們找 `b`
- 當我們看到 `b` 時，我們會找到之前記錄的 `a`

**虛擬碼**：

```
function twoSum(nums, target):
    // 建立 Hash Map：數字 -> 索引
    map = empty hash map

    for i from 0 to length of nums - 1:
        num = nums[i]
        complement = target - num

        // 檢查 complement 是否在 map 中
        if complement exists in map:
            j = map[complement]
            return [j, i]

        // 將當前數字和索引存入 map
        map[num] = i

    return []  // 找不到（理論上不會發生）
```

**執行範例**：

```
輸入：nums = [2, 7, 11, 15], target = 9

迴圈 1: i=0, num=2, complement=7
  - map 中沒有 7
  - 存入 map: {2: 0}

迴圈 2: i=1, num=7, complement=2
  - map 中有 2！索引是 0
  - 返回 [0, 1]
```

**時間複雜度**：O(n) - 只需遍歷一次陣列
**空間複雜度**：O(n) - Hash Map 最多存 n 個元素

**優化點**：

- 只需要一次遍歷
- Hash Map 的查找是 O(1)
- 總時間是 O(n)，比暴力法快很多

#### Go 實作重點

```go
func TwoSum(nums []int, target int) []int {
    numMap := make(map[int]int)  // 數字 -> 索引

    for i, num := range nums {
        complement := target - num

        // Comma-Ok 慣用法檢查
        if j, found := numMap[complement]; found {
            return []int{j, i}
        }

        numMap[num] = i
    }

    return []int{}
}
```

---

### 0002 - Add Two Numbers

**題目**：給定兩個非空鏈結串列，代表兩個非負整數。數字以相反順序儲存，每個節點包含一個數字。將兩個數字相加並以鏈結串列形式返回。

**難度**：Medium

#### 解題思路

**核心想法**：

- 模擬手算加法的過程
- 從個位數開始，逐位相加
- 處理進位（carry）
- 建立新的鏈結串列存放結果

**手算加法範例**：

```
    342
  + 465
  -----
    807

步驟：
1. 2 + 5 = 7（個位）
2. 4 + 6 = 10 → 寫 0，進位 1（十位）
3. 3 + 4 + 1(進位) = 8（百位）
```

**鏈結串列表示**：

```
l1: 2 -> 4 -> 3  (代表 342)
l2: 5 -> 6 -> 4  (代表 465)
結果: 7 -> 0 -> 8  (代表 807)
```

**虛擬碼**：

```
function addTwoNumbers(l1, l2):
    // 建立 dummy 節點簡化邏輯
    dummy = new ListNode(0)
    current = dummy
    carry = 0

    // 當還有節點或還有進位時繼續
    while l1 != null OR l2 != null OR carry > 0:
        sum = carry

        // 加上 l1 的值（如果存在）
        if l1 != null:
            sum = sum + l1.val
            l1 = l1.next

        // 加上 l2 的值（如果存在）
        if l2 != null:
            sum = sum + l2.val
            l2 = l2.next

        // 計算進位和當前位數字
        carry = sum / 10
        digit = sum % 10

        // 建立新節點
        current.next = new ListNode(digit)
        current = current.next

    return dummy.next
```

**執行範例**：

```
輸入：l1 = [2,4,3], l2 = [5,6,4]

迴圈 1: l1=2, l2=5, carry=0
  sum = 0 + 2 + 5 = 7
  carry = 7 / 10 = 0
  digit = 7 % 10 = 7
  建立節點: 7

迴圈 2: l1=4, l2=6, carry=0
  sum = 0 + 4 + 6 = 10
  carry = 10 / 10 = 1
  digit = 10 % 10 = 0
  建立節點: 0

迴圈 3: l1=3, l2=4, carry=1
  sum = 1 + 3 + 4 = 8
  carry = 8 / 10 = 0
  digit = 8 % 10 = 8
  建立節點: 8

結果: 7 -> 0 -> 8
```

**邊界情況**：

1. **不同長度**：

   ```
   l1: 9 -> 9
   l2: 1
   結果: 0 -> 0 -> 1
   ```

2. **最後有進位**：

   ```
   l1: 9 -> 9 -> 9
   l2: 1
   結果: 0 -> 0 -> 0 -> 1
   ```

3. **零**：

   ```
   l1: 0
   l2: 0
   結果: 0
   ```

**時間複雜度**：O(max(m, n)) - m 和 n 是兩個鏈結串列的長度
**空間複雜度**：O(max(m, n)) - 結果鏈結串列的長度

#### Go 實作重點

```go
type ListNode struct {
    Val  int
    Next *ListNode
}

func AddTwoNumbers(l1 *ListNode, l2 *ListNode) *ListNode {
    dummy := &ListNode{}
    current := dummy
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
        current.Next = &ListNode{Val: sum % 10}
        current = current.Next
    }

    return dummy.Next
}
```

**技巧**：

- 使用 dummy 節點避免處理空指標
- 用 `carry` 變數追蹤進位
- 用 `/` 和 `%` 運算子處理進位和個位數

---

## Custom 自訂題目

### 001 - Bubble Sort

**題目**：實作泡泡排序演算法，將整數陣列由小到大排序。

**難度**：Easy

#### 解題思路

**核心想法**：

- 重複比較相鄰的元素
- 如果順序錯誤就交換
- 每一輪會把最大的元素「浮」到最後
- 重複這個過程直到整個陣列排序完成

**視覺化過程**：

```
初始: [5, 3, 8, 4, 2]

第1輪（比較並交換）:
[5, 3, 8, 4, 2] → 比較 5 和 3，交換
[3, 5, 8, 4, 2] → 比較 5 和 8，不換
[3, 5, 8, 4, 2] → 比較 8 和 4，交換
[3, 5, 4, 8, 2] → 比較 8 和 2，交換
[3, 5, 4, 2, 8] ← 8 已在正確位置

第2輪:
[3, 5, 4, 2, 8] → 比較 3 和 5，不換
[3, 5, 4, 2, 8] → 比較 5 和 4，交換
[3, 4, 5, 2, 8] → 比較 5 和 2，交換
[3, 4, 2, 5, 8] ← 5 已在正確位置

第3輪:
[3, 4, 2, 5, 8] → 比較 3 和 4，不換
[3, 4, 2, 5, 8] → 比較 4 和 2，交換
[3, 2, 4, 5, 8] ← 4 已在正確位置

第4輪:
[3, 2, 4, 5, 8] → 比較 3 和 2，交換
[2, 3, 4, 5, 8] ← 完成！
```

**基本版本虛擬碼**：

```
function bubbleSort(array):
    n = length of array

    // 外層迴圈：總共需要 n-1 輪
    for i from 0 to n-2:
        // 內層迴圈：比較相鄰元素
        for j from 0 to n-2-i:
            if array[j] > array[j+1]:
                // 交換
                swap(array[j], array[j+1])

    return array
```

**優化版本虛擬碼**（提早結束）：

```
function bubbleSortOptimized(array):
    n = length of array

    for i from 0 to n-2:
        swapped = false  // 標記這輪是否有交換

        for j from 0 to n-2-i:
            if array[j] > array[j+1]:
                swap(array[j], array[j+1])
                swapped = true

        // 如果這輪沒有交換，表示已經排序完成
        if not swapped:
            break

    return array
```

**降序排序虛擬碼**：

```
function bubbleSortDescending(array):
    n = length of array

    for i from 0 to n-2:
        swapped = false

        for j from 0 to n-2-i:
            // 改為 < 比較，實現降序
            if array[j] < array[j+1]:
                swap(array[j], array[j+1])
                swapped = true

        if not swapped:
            break

    return array
```

**演算法分析**：

| 情況       | 時間複雜度 | 說明                                     |
| ---------- | ---------- | ---------------------------------------- |
| 最佳情況   | O(n)       | 陣列已排序，只需一輪，優化版本會提早結束 |
| 平均情況   | O(n²)      | 隨機排列的陣列                           |
| 最壞情況   | O(n²)      | 陣列完全反向排序                         |
| 空間複雜度 | O(1)       | 原地排序，只需常數額外空間               |

**執行次數計算**：

- 外層迴圈：n-1 次
- 內層迴圈：
  - 第1輪：n-1 次
  - 第2輪：n-2 次
  - ...
  - 第n-1輪：1 次
- 總比較次數：(n-1) + (n-2) + ... + 1 = n(n-1)/2 ≈ O(n²)

**為什麼叫「泡泡」排序？**

- 小的元素像氣泡一樣逐漸「浮」到頂部
- 大的元素逐漸「沉」到底部
- 每一輪都會有一個元素到達最終位置

#### Go 實作重點

**升序排序**：

```go
func BubbleSort(nums []int) []int {
    n := len(nums)

    for i := 0; i < n-1; i++ {
        swapped := false

        for j := 0; j < n-1-i; j++ {
            if nums[j] > nums[j+1] {
                nums[j], nums[j+1] = nums[j+1], nums[j]
                swapped = true
            }
        }

        if !swapped {
            break
        }
    }

    return nums
}
```

**降序排序**：

```go
func BubbleSortDescending(nums []int) []int {
    n := len(nums)

    for i := 0; i < n-1; i++ {
        swapped := false

        for j := 0; j < n-1-i; j++ {
            // 只需改這裡的比較方向
            if nums[j] < nums[j+1] {
                nums[j], nums[j+1] = nums[j+1], nums[j]
                swapped = true
            }
        }

        if !swapped {
            break
        }
    }

    return nums
}
```

**優缺點**：

**優點**：

- 實作簡單，容易理解
- 原地排序，不需額外空間
- 穩定排序（相等元素的相對位置不變）
- 可以提早結束（優化版本）

**缺點**：

- 效率低，O(n²) 時間複雜度
- 不適合大型資料集
- 實務上很少使用

**適用場景**：

- 教學用途
- 資料量很小（< 10 個元素）
- 陣列幾乎已排序

**與其他排序的比較**：

| 排序演算法 | 平均時間   | 最壞時間   | 空間     | 穩定性 |
| ---------- | ---------- | ---------- | -------- | ------ |
| 泡泡排序   | O(n²)      | O(n²)      | O(1)     | 穩定   |
| 快速排序   | O(n log n) | O(n²)      | O(log n) | 不穩定 |
| 合併排序   | O(n log n) | O(n log n) | O(n)     | 穩定   |
| 插入排序   | O(n²)      | O(n²)      | O(1)     | 穩定   |

---

## 解題技巧總結

### 1. 理解問題

- 仔細閱讀題目
- 確認輸入和輸出格式
- 列舉邊界情況

### 2. 設計演算法

- 先想暴力解法
- 分析時間和空間複雜度
- 尋找優化機會

### 3. 寫虛擬碼

- 用簡單語言描述演算法
- 不糾結語法細節
- 確保邏輯正確

### 4. 實作

- 將虛擬碼轉換為程式碼
- 處理邊界情況
- 保持程式碼簡潔

### 5. 測試

- 用範例測試
- 測試邊界情況
- 考慮效能

### 6. 優化

- 分析瓶頸
- 使用更好的資料結構
- 減少不必要的操作

## 常用資料結構選擇指南

| 需求          | 推薦資料結構       |
| ------------- | ------------------ |
| 快速查找      | Hash Map           |
| 保持順序      | Array/Slice        |
| 頻繁插入/刪除 | Linked List        |
| 先進先出      | Queue              |
| 後進先出      | Stack              |
| 排序資料      | Binary Search Tree |
| 最值查詢      | Heap               |

## 時間複雜度對照表

| 複雜度     | 說明     | 範例                    |
| ---------- | -------- | ----------------------- |
| O(1)       | 常數時間 | 陣列索引、Hash Map 查找 |
| O(log n)   | 對數時間 | 二分搜尋                |
| O(n)       | 線性時間 | 遍歷陣列                |
| O(n log n) | 線性對數 | 合併排序、快速排序      |
| O(n²)      | 平方時間 | 雙層迴圈、泡泡排序      |
| O(2ⁿ)      | 指數時間 | 遞迴求費波那契數列      |