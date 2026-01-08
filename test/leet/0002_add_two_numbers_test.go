package leet_test

import (
	"reflect"
	"testing"

	addtwonumbers "github.com/adaruru/GoLeetCode/leet/0002-add-two-numbers"
)

// Helper function to create linked list from slice
func createList(nums []int) *addtwonumbers.ListNode {
	if len(nums) == 0 {
		return nil
	}

	head := &addtwonumbers.ListNode{Val: nums[0]}
	current := head

	for i := 1; i < len(nums); i++ {
		current.Next = &addtwonumbers.ListNode{Val: nums[i]}
		current = current.Next
	}

	return head
}

// Helper function to convert linked list to slice
func listToSlice(head *addtwonumbers.ListNode) []int {
	result := []int{}
	current := head

	for current != nil {
		result = append(result, current.Val)
		current = current.Next
	}

	return result
}

func TestAddTwoNumbers(t *testing.T) {
	tests := []struct {
		name string
		l1   []int
		l2   []int
		want []int
	}{
		{
			name: "Example 1: 342 + 465 = 807",
			l1:   []int{2, 4, 3},
			l2:   []int{5, 6, 4},
			want: []int{7, 0, 8},
		},
		{
			name: "Example 2: 0 + 0 = 0",
			l1:   []int{0},
			l2:   []int{0},
			want: []int{0},
		},
		{
			name: "Example 3: Different lengths with carry",
			l1:   []int{9, 9, 9, 9, 9, 9, 9},
			l2:   []int{9, 9, 9, 9},
			want: []int{8, 9, 9, 9, 0, 0, 0, 1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l1 := createList(tt.l1)
			l2 := createList(tt.l2)
			got := addtwonumbers.AddTwoNumbers(l1, l2)
			gotSlice := listToSlice(got)

			if !reflect.DeepEqual(gotSlice, tt.want) {
				t.Errorf("AddTwoNumbers() = %v, want %v", gotSlice, tt.want)
			}
		})
	}
}

func BenchmarkAddTwoNumbers(b *testing.B) {
	for i := 0; i < b.N; i++ {
		l1 := createList([]int{2, 4, 3})
		l2 := createList([]int{5, 6, 4})
		addtwonumbers.AddTwoNumbers(l1, l2)
	}
}
