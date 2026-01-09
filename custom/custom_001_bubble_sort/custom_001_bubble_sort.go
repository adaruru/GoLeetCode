package custom_001_bubble_sort

// Problem: Bubble Sort (泡泡排序)
// Category: Custom
// Difficulty: Easy
//
// 實作泡泡排序演算法，將整數陣列由小到大排序。
//
// 泡泡排序原理：
// 1. 比較相鄰的元素，如果前一個比後一個大，就交換它們兩個
// 2. 對每一對相鄰元素做同樣的工作，從開始第一對到結尾的最後一對
// 3. 這步做完後，最後的元素會是最大的數
// 4. 針對所有的元素重複以上的步驟，除了最後一個
// 5. 持續每次對越來越少的元素重複上面的步驟，直到沒有任何一對數字需要比較
//
// 時間複雜度：
// - 最佳情況：O(n) - 當陣列已經排序好
// - 平均情況：O(n²)
// - 最壞情況：O(n²)
//
// 空間複雜度：O(1)

// BubbleSort 使用泡泡排序演算法對整數切片進行升序排序
// 參數：
//
//	nums - 待排序的整數切片
//
// 回傳：
//
//	排序後的整數切片
func BubbleSort(nums []int) []int {
	n := len(nums)

	// 外層迴圈控制總共要跑幾輪
	for i := 0; i < n-1; i++ {
		// 設定旗標，用於優化：如果某一輪沒有發生交換，表示已排序完成
		swapped := false

		// 內層迴圈進行相鄰元素的比較與交換
		// 每一輪結束後，最大的元素會被放到正確位置，所以範圍可以縮小
		for j := 0; j < n-1-i; j++ {
			if nums[j] > nums[j+1] {
				// 交換相鄰元素
				nums[j], nums[j+1] = nums[j+1], nums[j]
				swapped = true
			}
		}

		// 如果這一輪沒有發生任何交換，表示陣列已經排序完成
		if !swapped {
			break
		}
	}

	return nums
}

// BubbleSortDescending 使用泡泡排序演算法對整數切片進行降序排序
// 參數：
//
//	nums - 待排序的整數切片
//
// 回傳：
//
//	排序後的整數切片（降序）
func BubbleSortDescending(nums []int) []int {
	n := len(nums)

	for i := 0; i < n-1; i++ {
		swapped := false

		for j := 0; j < n-1-i; j++ {
			// 改為 < 比較，實現降序排序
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
