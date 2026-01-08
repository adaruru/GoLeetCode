package custom_test

import (
	"reflect"
	"testing"

	bubblesort "github.com/adaruru/GoLeetCode/custom/custom_001_bubble_sort"
)

func TestBubbleSort(t *testing.T) {
	tests := []struct {
		name  string
		input []int
		want  []int
	}{
		{
			name:  "一般情況：未排序的陣列",
			input: []int{64, 34, 25, 12, 22, 11, 90},
			want:  []int{11, 12, 22, 25, 34, 64, 90},
		},
		{
			name:  "已經排序好的陣列",
			input: []int{1, 2, 3, 4, 5},
			want:  []int{1, 2, 3, 4, 5},
		},
		{
			name:  "反向排序的陣列",
			input: []int{5, 4, 3, 2, 1},
			want:  []int{1, 2, 3, 4, 5},
		},
		{
			name:  "包含重複元素的陣列",
			input: []int{3, 1, 4, 1, 5, 9, 2, 6, 5, 3},
			want:  []int{1, 1, 2, 3, 3, 4, 5, 5, 6, 9},
		},
		{
			name:  "只有一個元素",
			input: []int{42},
			want:  []int{42},
		},
		{
			name:  "空陣列",
			input: []int{},
			want:  []int{},
		},
		{
			name:  "兩個元素",
			input: []int{2, 1},
			want:  []int{1, 2},
		},
		{
			name:  "包含負數的陣列",
			input: []int{-5, 3, -1, 0, 7, -10},
			want:  []int{-10, -5, -1, 0, 3, 7},
		},
		{
			name:  "所有元素相同",
			input: []int{5, 5, 5, 5, 5},
			want:  []int{5, 5, 5, 5, 5},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 複製輸入陣列以避免修改原始測試資料
			input := make([]int, len(tt.input))
			copy(input, tt.input)

			got := bubblesort.BubbleSort(input)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("BubbleSort() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestBubbleSortDescending(t *testing.T) {
	tests := []struct {
		name  string
		input []int
		want  []int
	}{
		{
			name:  "一般情況：未排序的陣列",
			input: []int{64, 34, 25, 12, 22, 11, 90},
			want:  []int{90, 64, 34, 25, 22, 12, 11},
		},
		{
			name:  "已經降序排序好的陣列",
			input: []int{5, 4, 3, 2, 1},
			want:  []int{5, 4, 3, 2, 1},
		},
		{
			name:  "升序排列的陣列",
			input: []int{1, 2, 3, 4, 5},
			want:  []int{5, 4, 3, 2, 1},
		},
		{
			name:  "包含負數的陣列",
			input: []int{-5, 3, -1, 0, 7, -10},
			want:  []int{7, 3, 0, -1, -5, -10},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 複製輸入陣列以避免修改原始測試資料
			input := make([]int, len(tt.input))
			copy(input, tt.input)

			got := bubblesort.BubbleSortDescending(input)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("BubbleSortDescending() = %v, want %v", got, tt.want)
			}
		})
	}
}

func BenchmarkBubbleSort(b *testing.B) {
	// 小陣列 (10 個元素)
	b.Run("Small-10", func(b *testing.B) {
		nums := []int{64, 34, 25, 12, 22, 11, 90, 88, 45, 50}
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			input := make([]int, len(nums))
			copy(input, nums)
			bubblesort.BubbleSort(input)
		}
	})

	// 中等陣列 (100 個元素)
	b.Run("Medium-100", func(b *testing.B) {
		nums := make([]int, 100)
		for i := 0; i < 100; i++ {
			nums[i] = 100 - i // 反向排序以測試最壞情況
		}
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			input := make([]int, len(nums))
			copy(input, nums)
			bubblesort.BubbleSort(input)
		}
	})

	// 較大陣列 (1000 個元素)
	b.Run("Large-1000", func(b *testing.B) {
		nums := make([]int, 1000)
		for i := 0; i < 1000; i++ {
			nums[i] = 1000 - i
		}
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			input := make([]int, len(nums))
			copy(input, nums)
			bubblesort.BubbleSort(input)
		}
	})

	// 已排序陣列 (最佳情況)
	b.Run("BestCase-Sorted", func(b *testing.B) {
		nums := make([]int, 100)
		for i := 0; i < 100; i++ {
			nums[i] = i
		}
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			input := make([]int, len(nums))
			copy(input, nums)
			bubblesort.BubbleSort(input)
		}
	})
}

func BenchmarkBubbleSortDescending(b *testing.B) {
	nums := []int{64, 34, 25, 12, 22, 11, 90, 88, 45, 50}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		input := make([]int, len(nums))
		copy(input, nums)
		bubblesort.BubbleSortDescending(input)
	}
}
