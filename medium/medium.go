package medium

import "github.com/FACorreiaa/leetcode-prep/easy"

// MaxProductSubarray LT 152 Maximum Product Subarray
// Time Complexity O(n) one for loop
// Space Complexity (1) constant array length
func MaxProductSubarray(nums []int) int {
	maxProd := nums[0]
	minProd := nums[0]
	result := nums[0]
	
	for i := 1; i < len(nums); i++ {
		if nums[i] < 0 {
			maxProd, minProd = minProd, maxProd
		}
		maxProd = max(nums[i], maxProd*nums[i])
		minProd = min(nums[i], minProd*nums[i])
		result = max(result, maxProd)
	}
	
	return result
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// MinRotatedSortArray LT 153 Find Minimum in Rotated Sorted Array
// Time complexity O(logn) we perform binary search
// Space complexity O(1)
func MinRotatedSortArray(nums []int) int {
	left, right := 0, len(nums)-1
	for left < right {
		mid := left + (right-left)/2
		if nums[mid] < nums[right] {
			right = mid
		} else {
			left = mid + 1
		}
	}
	return nums[left]
}

// RepeatedDNASequences LT 187 Repeated DNA Sequences
// TIme complexity O(n) number of characters of string
// Space complexity O(n)
func RepeatedDNASequences(s string) []string {
	if len(s) < 10 {
		return []string{}
	}
	
	seen := make(map[string]bool)
	repeated := make(map[string]bool)
	var result []string
	
	for i := 0; i <= len(s)-10; i++ {
		sub := s[i : i+10]
		if seen[sub] {
			repeated[sub] = true
		}
		seen[sub] = true
	}
	
	for k := range repeated {
		result = append(result, k)
	}
	
	return result
}

// BTRightSideView LT199
// Time complexity O(n) we traverse every node
// Space complexity O(n) we store every node in the queue
func BTRightSideView(root *easy.TreeNode) []int {
	if root == nil {
		return []int{}
	}
	queue := []*easy.TreeNode{root}
	var result []int
	for len(queue) > 0 {
		result = append(result, queue[len(queue)-1].Val)
		newQueue := []*easy.TreeNode{}
		for _, node := range queue {
			if node.Left != nil {
				newQueue = append(newQueue, node.Left)
			}
			if node.Right != nil {
				newQueue = append(newQueue, node.Right)
			}
		}
		queue = newQueue
	}
	return result
}

// PathSumII LC113
// Time complexity O(n) we traverse every node in the tree
// Space complexity O(n) recursive stack
func PathSumII(root *easy.TreeNode, targetSum int) [][]int {
	
	if root == nil {
		return [][]int{}
	}
	
	var result [][]int
	var path []int
	helperBTRightSideView(root, targetSum, path, &result)
	return result
}

func helperBTRightSideView(root *easy.TreeNode, targetSum int, path []int, result *[][]int) {
	if root == nil {
		return
	}
	path = append(path, root.Val)
	if root.Left == nil && root.Right == nil && root.Val == targetSum {
		*result = append(*result, append([]int{}, path...))
	}
	helperBTRightSideView(root.Left, targetSum-root.Val, path, result)
	helperBTRightSideView(root.Right, targetSum-root.Val, path, result)
	path = path[:len(path)-1]
}
