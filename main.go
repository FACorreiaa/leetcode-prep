package main

import (
	"fmt"

	"github.com/FACorreiaa/leetcode-prep/easy"
	"github.com/FACorreiaa/leetcode-prep/hard"
	"github.com/FACorreiaa/leetcode-prep/medium"
)

func main() {
	println("LEETCODE TRAINNING PREP")
	// Check Symmetric Tree
	// [1,2,2,3,4,4,3]
	fmt.Printf("LT101 Is Symmetric Tree:  %v\n", easy.IsSymmetric(&easy.TreeNode{1, &easy.TreeNode{2, &easy.TreeNode{3, nil, nil}, &easy.TreeNode{4, nil, nil}}, &easy.TreeNode{2, &easy.TreeNode{4, nil, nil}, &easy.TreeNode{3, nil, nil}}}))
	// [1,2,2,null,3,null,3]
	fmt.Printf("LT101 Is Symmetric Tree: %v\n", easy.IsSymmetric(&easy.TreeNode{1, &easy.TreeNode{2, &easy.TreeNode{3, nil, nil}, nil}, &easy.TreeNode{2, nil, &easy.TreeNode{3, nil, nil}}}))
	// [1, 2, 2, 4, 4]
	fmt.Printf("LT136 Single Number: %v\n", easy.SingleNumber([]int{1, 2, 2, 4, 4}))
	// [1, 2, 2, 1]
	fmt.Printf("LT136 Single Number: %v\n", easy.SingleNumber([]int{1, 2, 2, 1}))
	// [4,4,5,22,22]
	fmt.Printf("LT136 Single Number: %v\n", easy.SingleNumber([]int{4, 4, 5, 22, 22}))
	// [4,4,5,5,22,22]
	fmt.Printf("LT169 Majority Element: %v\n", easy.MajorityElement([]int{4, 4, 5, 5, 22, 22}))
	// [1,2,2,3,4,4,3]
	fmt.Printf("LT169 Majority Element: %v\n", easy.MajorityElement([]int{1, 2, 2, 3, 4, 4, 3}))
	// [2,3,-2,4]
	fmt.Printf("LT152 Maximum Product Subarray: %v\n", medium.MaxProductSubarray([]int{2, 3, -2, 4}))
	// [1,3,4,5,6]
	fmt.Printf("LT153 Min rotated sorted Subarray: %v\n", medium.MinRotatedSortArray([]int{1, 3, 4, 5, 6}))
	// [1,2,2,3,4,4,3]
	fmt.Printf("LT938 RangeSumBST: %v\n", easy.RangeSumBST(&easy.TreeNode{1, &easy.TreeNode{2, &easy.TreeNode{3, nil, nil}, &easy.TreeNode{4, nil, nil}}, &easy.TreeNode{2, &easy.TreeNode{4, nil, nil}, &easy.TreeNode{3, nil, nil}}}, 1, 3))
	// "aA" "aAAbbbbb"
	fmt.Printf("LT771 Jewels and Stones: %v\n", easy.NewJewelsInStones("aA", "aAAbbbbb"))
	// "hello"
	fmt.Printf("LT356 Reverse Vowels: %v\n", easy.ReverseVowels("hello"))
	//"AAAAAaaaaAAAAAAaaaaAAAAaaaCCCCCCccccccccCCCcd"
	fmt.Printf("LT 187 RepeatedDNASequences: %v\n", medium.RepeatedDNASequences("AAAAAaaaaAAAAAAaaaaAAAAaaaCCCCCCccccccccCCCcd"))
	// "USA"
	fmt.Printf("LT 520 Detect Capital: %v\n", easy.DetectCapital("USA"))
	// [1,2,3,null,5,null,4]
	fmt.Printf("LT 199 Binary Tree Right Side View: %v\n", medium.BTRightSideView(&easy.TreeNode{1, &easy.TreeNode{2, &easy.TreeNode{3, nil, nil}, nil}, &easy.TreeNode{5, nil, &easy.TreeNode{4, nil, nil}}}))
	// [5,4,8,11,null,13,4,7,2,null,null,5,1], target sum 22
	fmt.Printf("LT 113 Path Sum II: %v\n", medium.PathSumII(&easy.TreeNode{
		Val: 5,
		Left: &easy.TreeNode{
			Val: 4,
			Left: &easy.TreeNode{
				Val:   11,
				Left:  &easy.TreeNode{Val: 7},
				Right: &easy.TreeNode{Val: 2},
			},
			Right: &easy.TreeNode{Val: 13},
		},
		Right: &easy.TreeNode{
			Val: 1,
		},
	}, 22))
	// [5,4,8,11,null,13,4,7,2,null,null,5,1], target sum 22
	fmt.Printf("LT 112 Path Sum I: %v\n", easy.PathSum(&easy.TreeNode{
		Val: 5,
		Left: &easy.TreeNode{
			Val: 4,
			Left: &easy.TreeNode{
				Val:   11,
				Left:  &easy.TreeNode{Val: 7},
				Right: &easy.TreeNode{Val: 2},
			},
			Right: &easy.TreeNode{Val: 13},
		},
		Right: &easy.TreeNode{
			Val: 1,
		},
	}, 22))
	// "leetcode"
	fmt.Printf("LT 387 First unique character: %v\n", easy.FirstUniqueCharacter("leetcode"))
	// "loveleetcode"
	fmt.Printf("LT 387 First unique character: %v\n", easy.FirstUniqueCharacter("loveleetcode"))
	// 16
	fmt.Printf("LT 283 Move Zeroes: %v\n", easy.MoveZeroes([]int{0, 1, 0, 3, 12}))
	// 1
	fmt.Printf("LT 231: %v\n", easy.IsPowerOfTwo(1))
	// 16
	fmt.Printf("LT 231: %v\n", easy.IsPowerOfTwo(16))
	// [1,2,3]
	fmt.Printf("LT66 Plus One: %v\n", easy.PlusOne([]int{1, 2, 3}))
	// "babad"
	fmt.Printf("LT5 Longest Palindromic Substring: %v\n", medium.LongestPalindromicSubstring("babad"))
	// "bb"
	fmt.Printf("LT5 Longest Palindromic Substring: %v\n", medium.LongestPalindromicSubstring("cbbd"))
	// LT65 Valid number
	// NOT FINISHED
	fmt.Printf("LT65 Valid number: %v\n", hard.ValidNumber(" 0.1"))
	// 100
	fmt.Printf("LT509 Fibonacci number: %v\n", easy.Fib(100))
	// [1,2,3,nil,5]
	fmt.Printf("LT 257 Binary Tree Paths: %v\n", easy.BinaryTreePaths(&easy.TreeNode{1, &easy.TreeNode{2, &easy.TreeNode{3, nil, nil}, nil}, &easy.TreeNode{5, nil, nil}}))

}
