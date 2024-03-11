package medium

import (
	"sort"

	"github.com/FACorreiaa/leetcode-prep/easy"
)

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

// LongestPalindromicSubstring LC5
// Time complexity O(n^2) we traverse every node
// Space complexity O(n) we store every node in the queue
func LongestPalindromicSubstring(s string) string {
	//If the length of the input string s is less than 2, it means the string itself is a palindrome
	//(a single character is considered a palindrome), so the function returns the input string.

	if len(s) < 2 {
		return s
	}
	//The function initializes a 2D boolean array dp where dp[i][j] will be true
	//if the substring from index i to j in the input string is a palindrome, and false otherwise.

	dp := make([][]bool, len(s))
	for i := 0; i < len(s); i++ {
		dp[i] = make([]bool, len(s))
	}
	var result string
	//The function uses a bottom-up approach to fill the dp matrix. It starts by iterating over the input string from the end (i from len(s)-1 to 0) and then,
	//for each i, iterates from i to the end of the string (j from i to len(s)).
	//
	//The condition (s[i] == s[j]) && ((j-i < 3) || dp[i+1][j-1]) checks if the characters at positions i and j are equal,
	//and if the substring between i and j is a palindrome. The (j-i < 3) part handles substrings of length 1 or 2, as they are always palindromes.
	//The dp[i+1][j-1] part checks the palindrome condition for the rest of the substring.
	//
	//If the current substring is a palindrome, it updates the result variable if the length of the current palindrome substring is longer than the previously stored result.
	for i := len(s) - 1; i >= 0; i-- {
		for j := i; j < len(s); j++ {
			dp[i][j] = (s[i] == s[j]) && ((j-i < 3) || dp[i+1][j-1])
			if dp[i][j] && (j-i+1 > len(result)) {
				result = s[i : j+1]
			}
		}
	}
	return result
}

// ValidSudoku LT36 Valid Sudoku
// Time complexity O(n^2) we traverse every node
// Space complexity O(n) we store every node in the queue
func ValidSudoku(board [][]byte) bool {
	if len(board) != 9 || len(board[0]) != 9 {
		return false
	}
	for i := 0; i < 9; i++ {
		var row, col, box [9]bool
		for j := 0; j < 9; j++ {
			if board[i][j] == '.' {
				continue
			}
			if row[board[i][j]-'1'] || col[board[j][i]-'1'] || box[(i/3)*3+j/3] {
				return false
			}
			row[board[i][j]-'1'] = true
			col[board[j][i]-'1'] = true
			box[(i/3)*3+j/3] = true
		}
	}
	return true
}

// LongestSubstringWithoutRepeatingCharacters LT3 Longest Substring without Repeating Characters
// Time complexity O(n) we go over every character
// Space complexity O(1) constant
func LongestSubstringWithoutRepeatingCharacters(s string) int {
	if len(s) == 0 {
		return 0
	}
	var lastOccurred = make(map[byte]int)
	start := 0
	maxLength := 0
	for i, v := range []byte(s) {
		if lastI, ok := lastOccurred[v]; ok && lastI >= start {
			start = lastI + 1
		}
		if i-start+1 > maxLength {
			maxLength = i - start + 1
		}
		lastOccurred[v] = i
	}
	return maxLength
}

// LongestRepeatingCharacterReplacement LT424 Longest Repeating Character Replacement
// Time complexity O(n) we go over every character
// Space complexity O(1) constant
func LongestRepeatingCharacterReplacement(s string, k int) int {
	if len(s) == 0 {
		return 0
	}
	var maxFrequency, start int
	var freq [26]int
	for end, v := range []byte(s) {
		freq[v-'A']++
		maxFrequency = max(maxFrequency, freq[v-'A'])
		if end-start+1-maxFrequency > k {
			freq[s[start]-'A']--
			start++
		}
	}
	return len(s) - start
}

// BagOfTokens LT948 Bag of Tokens
// Time complexity O(n log n) sort
// Space complexity O(1) constant
func BagOfTokens(tokens []int, power int) int {
	sort.Ints(tokens)
	res, score := 0, 0
	left, right := 0, len(tokens)-1
	for left <= right {
		if power >= tokens[left] {
			power -= tokens[left]
			left++
			score++
			res = max(res, score)
		} else if score > 0 {
			power -= tokens[right]
			right--
			score--
		} else {
			break
		}
	}
	return res
}

// MinimumLengthOfString LT1750 Minimum Length of String After Deleting Similar
// Time complexity O(n) we go over every character
// Space complexity O(1) constant
func MinimumLengthOfString(s string) int {
	left, right := 0, len(s)-1
	for left < right && s[left] == s[right] {
		tmp := s[left]
		for left <= right && s[left] == tmp {
			left += 1
		}
		for left <= right && s[right] == tmp {
			right -= 1
		}

	}
	return right - left + 1
}

// EvenOddTree LT1609 Even odd tree
// Time complexity O(n) we go over every node
// Space complexity O(1) constant
func EvenOddTree(root *easy.TreeNode) bool {
	if root == nil {
		return true
	}
	queue := []*easy.TreeNode{root}
	for i := 0; i < len(queue); i++ {
		node := queue[i]
		if node.Left != nil {
			if node.Left.Val%2 == 0 {
				return false
			}
			queue = append(queue, node.Left)
		}
		if node.Right != nil {
			if node.Right.Val%2 == 0 {
				return false
			}
			queue = append(queue, node.Right)
		}
	}
	for i := 1; i < len(queue); i += 2 {
		node := queue[i]
		if node.Left != nil {
			if node.Left.Val%2 == 1 {
				return false
			}
			queue = append(queue, node.Left)
		}
		if node.Right != nil {
			if node.Right.Val%2 == 1 {
				return false
			}
			queue = append(queue, node.Right)
		}
	}
	return true
}
