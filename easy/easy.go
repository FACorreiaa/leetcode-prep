package easy

import (
	"strconv"
	"strings"
)

// leetcode 101 symmetric tree

// Time complexity O(n) traverse entire once
// Space complexity O(n) recursive stack

type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

func IsSymmetric(root *TreeNode) bool {
	var helper func(*TreeNode, *TreeNode) bool
	helper = func(left, right *TreeNode) bool {
		if left == nil && right == nil {
			return true
		}
		if left == nil || right == nil || left.Val != right.Val {
			return false
		}
		return left.Val == right.Val && helper(left.Left, right.Right) && helper(left.Right, right.Left)
	}
	return helper(root, root)
}

// Time complexity O(n) n is the number of elements in the slice
// Space Complexity O(1) amount of memory used is constant

// SingleNumber leetcode 136 symmetric tree
func SingleNumber(nums []int) int {
	var result int
	for _, num := range nums {
		result ^= num
	}
	return result
}

//func singleNumberHashmap(nums []int) int {
//	m := make(map[int]int)
//	for _, num := range nums {
//		m[num]++
//	}
//	for k, v := range m {
//		if v == 1 {
//			return k
//		}
//	}
//	return 0
//}

// LT 169 Majority Element
// Time complexity O(n) n is the number of elements in the slice
// Space Complexity O(1) amount of memory used is constant

func MajorityElement(nums []int) int {
	var result int
	var count int
	for _, num := range nums {
		if count == 0 {
			result = num
		}
		if num == result {
			count++
		} else {
			count--
		}
	}
	return result
}

// RangeSumBST LT 938 Range sum BST
// Time complexity O(n) n is the number of elements in the slice
// Space Complexity O(h) height of the tree
func RangeSumBST(root *TreeNode, low int, high int) int {
	if root == nil {
		return 0
	}
	if root.Val < low {
		return RangeSumBST(root.Right, low, high)
	}
	if root.Val > high {
		return RangeSumBST(root.Left, low, high)
	}
	return root.Val + RangeSumBST(root.Left, low, high) + RangeSumBST(root.Right, low, high)
}

// NewJewelsInStones LT 771 Jewels and Stones
// Time complexity O(m+n) m length of jewels and n length of stones
// Space Complexity O(m) unique characters in jewels
func NewJewelsInStones(jewels string, stones string) int {
	m := make(map[byte]int)
	for i := 0; i < len(jewels); i++ {
		m[jewels[i]]++
	}
	var count int
	for i := 0; i < len(stones); i++ {
		if _, ok := m[stones[i]]; ok {
			count++
		}
	}
	return count
}

// ReverseVowels LT345 Reverse Vowels of a String
// Time complexity O(n) n is the length of s
// Space complexity O(n) array created
func ReverseVowels(s string) string {
	vowels := map[byte]bool{'a': true, 'e': true, 'i': true, 'o': true, 'u': true,
		'A': true, 'E': true, 'I': true, 'O': true, 'U': true}
	b := []byte(s)
	for i, j := 0, len(s)-1; i < j; {
		if _, ok1 := vowels[b[i]]; !ok1 {
			i++
			continue
		}
		if _, ok2 := vowels[b[j]]; !ok2 {
			j--
			continue
		}
		b[i], b[j] = b[j], b[i]
		i++
		j--
	}
	return string(b)
}

// DetectCapital LT 520 Detect Capital
// Time complexity O(n) we go over every character of the word
// Space complexity O(1) constant

func DetectCapital(word string) bool {
	return word == strings.ToUpper(word) ||
		word == strings.ToLower(word) || (len(word) > 1 &&
		strings.ToUpper(word[:1]) == word[:1] &&
		strings.ToLower(word[1:]) == word[1:])
}

// PathSum LT112
// Time Complexity O(n) we traverse every node
// Space Complexity O(1)
func PathSum(root *TreeNode, targetSum int) bool {
	if root == nil {
		return false
	}
	if root.Left == nil && root.Right == nil && root.Val == targetSum {
		return true
	}
	return PathSum(root.Left, targetSum-root.Val) || PathSum(root.Right, targetSum-root.Val)
}

// FirstUniqueCharacter LT 387
// Time Complexity O(n) we go over every character
// Space Complexity O(1) constant
func FirstUniqueCharacter(s string) int {
	m := make(map[rune]int)
	for _, r := range s {
		m[r]++
	}
	for i, r := range s {
		if m[r] == 1 {
			return i
		}
	}
	return -1
}

// MoveZeroes LT283
// Time Complexity O(n) we go over every element
// Space Complexity O(1) constant
func MoveZeroes(nums []int) []int {
	var j int
	for i := 0; i < len(nums); i++ {
		if nums[i] != 0 {
			nums[i], nums[j] = nums[j], nums[i]
			j++
		}
	}
	return nums
}

// IsPowerOfTwo LT231
// Time Complexity O(log n) if input doubles, our while loop runs one more time
// Space Complexity O(1)
func IsPowerOfTwo(n int) bool {
	return n > 0 && (n&(n-1)) == 0
}

// PlusOne LT66
// Time Complexity O(log n) if input doubles, our while loop runs one more time
// Space Complexity O(1)
func PlusOne(digits []int) []int {
	for i := len(digits) - 1; i >= 0; i-- {
		if digits[i] < 9 {
			digits[i]++
			return digits
		}
		digits[i] = 0
	}
	digits = append([]int{1}, digits...)
	return digits
}

// Fib LT509 Fibonacci number
// Time Complexity O(n)
// Space Complexity O(n)
func Fib(n int) int {
	if n < 2 {
		return n
	}
	a, b := 0, 1
	for i := 2; i <= n; i++ {
		a, b = b, a+b
	}
	return b
}

// BinaryTreePaths LT257 Binary Tree Paths
// Time Complexity O(n) we go over every node
// Space Complexity O(n) we go over every node
func BinaryTreePaths(root *TreeNode) []string {
	if root == nil {
		return []string{}
	}
	if root.Left == nil && root.Right == nil {
		return []string{strconv.Itoa(root.Val)}
	}
	left := BinaryTreePaths(root.Left)
	right := BinaryTreePaths(root.Right)
	var res []string
	for _, l := range left {
		res = append(res, strconv.Itoa(root.Val)+"->"+l)
	}
	for _, r := range right {
		res = append(res, strconv.Itoa(root.Val)+"->"+r)
	}
	return res
}

// TwoSum LT01 Two Sum
// Time Complexity O(n)
// Space Complexity O(n)
func TwoSum(nums []int, target int) []int {
	m := make(map[int]int)
	for i, v := range nums {
		if j, ok := m[target-v]; ok {
			return []int{j, i}
		}
		m[v] = i
	}
	return nil
}

// ValidParentheses Lt20 Valid Parentheses
// Time Complexity O(n)
// Space Complexity O(n)
func ValidParentheses(s string) bool {
	var stack []rune
	m := map[rune]rune{
		')': '(',
		'}': '{',
		']': '[',
	}
	for _, v := range s {
		if _, ok := m[v]; !ok {
			stack = append(stack, v)
		} else if len(stack) == 0 || m[v] != stack[len(stack)-1] {
			return false
		} else {
			stack = stack[:len(stack)-1]
		}
	}
	return len(stack) == 0
}

// IntersectTwoArrays LT349 Intersection of two arrays
// Time Complexity O(n)
// Space Complexity O(n)
func IntersectTwoArrays(nums1 []int, nums2 []int) []int {
	m := make(map[int]int)
	for _, v := range nums1 {
		m[v]++
	}
	var res []int
	for _, v := range nums2 {
		if m[v] > 0 {
			res = append(res, v)
			m[v]--
		}
	}
	return res
}

// LongestCommonPrefix LT14 Longest Common Prefix
// Time Complexity O(n)
// Space Complexity O(n)
func LongestCommonPrefix(strs []string) string {
	if len(strs) == 0 {
		return ""
	}
	for i := 0; i < len(strs[0]); i++ {
		for j := 1; j < len(strs); j++ {
			if i == len(strs[j]) || strs[0][i] != strs[j][i] {
				return strs[0][:i]
			}
		}
	}
	return strs[0]
}

// ReverseString LT344 Reverse String
// Time Complexity O(n)
// Space Complexity O(1)
func ReverseString(s []byte) {
	for i, j := 0, len(s)-1; i < j; i, j = i+1, j-1 {
		s[i], s[j] = s[j], s[i]
	}
}

// MaxOddBinaryNumber LT1734 Max Odd Number in a String
// Time complexity O(n) we go over every character
// Space complexity O(1) constant
func MaxOddBinaryNumber(s string) string {
	if len(s)%2 == 0 {
		return ""
	}
	var res string
	for i := 0; i < len(s); i += 2 {
		if i == len(s)-1 {
			res += string(s[i])
			break
		}
		if s[i] < s[i+1] {
			res += string(s[i+1])
		} else {
			res += string(s[i])
		}
	}
	return res
}

// FindPivotInteger LT2385 Find Pivot Integer
// Time complexity O(n) we go over every character
// Space complexity O(1) constant
func FindPivotInteger(n int) int {
	if n == 1 {
		return n
	}
	leftVal := 1
	rightVal := n
	sumLeft := leftVal
	sumRight := rightVal
	for leftVal < rightVal {
		if sumLeft < rightVal {
			leftVal++
			sumLeft += leftVal
		} else {
			rightVal--
			sumRight += rightVal
		}
		if sumLeft == sumRight && leftVal+1 == rightVal-1 {
			return leftVal + 1
		}
	}
	return -1
}
