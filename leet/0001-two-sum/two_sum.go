package twosum

// Problem: Two Sum
// Link: https://leetcode.com/problems/two-sum/
// Difficulty: Easy
//
// Given an array of integers nums and an integer target, return indices of the two numbers
// such that they add up to target.
//
// You may assume that each input would have exactly one solution, and you may not use the
// same element twice.
//
// You can return the answer in any order.

func TwoSum(nums []int, target int) []int {
	numMap := make(map[int]int)

	for i, num := range nums {
		complement := target - num
		if j, found := numMap[complement]; found {
			return []int{j, i}
		}
		numMap[num] = i
	}

	return []int{}
}
