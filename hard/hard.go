package hard

import "strings"

// ValidNumber LT65 Valid Number
// TIme complexity O(n)
// Space complexity O(1)

// ValidNumber TODO
func ValidNumber(s string) bool {
	if len(s) == 0 {
		return false
	}

	// Remove leading and trailing whitespaces
	s = strings.TrimSpace(s)

	// Remove optional sign
	if len(s) > 0 && (s[0] == '+' || s[0] == '-') {
		s = s[1:]
	}

	// Flags to track the presence of decimal point and exponent
	hasDecimalPoint := false
	hasExponent := false

	for i := 0; i < len(s); i++ {
		if s[i] >= '0' && s[i] <= '9' {
			// Digit, continue validation
			continue
		} else if s[i] == '.' {
			// Check for valid decimal point
			if hasDecimalPoint || hasExponent {
				return false // Multiple decimal points or after exponent
			}
			hasDecimalPoint = true
		} else if s[i] == 'e' || s[i] == 'E' {
			// Check for valid exponent
			if hasExponent || i == 0 || i == len(s)-1 {
				return false // Multiple exponents or at the beginning/end
			}
			hasExponent = true

			// Handle optional sign after 'e' or 'E'
			if i+1 < len(s) && (s[i+1] == '+' || s[i+1] == '-') {
				i++
			}
		} else {
			// Invalid character
			return false
		}
	}

	// Check if the string ends with a digit (excluding optional sign)
	return len(s) > 0 && s[len(s)-1] >= '0' && s[len(s)-1] <= '9'
}

// RegExpMatch LT109 Regular Expression Matching
// TIme complexity O(n)
// Space complexity O(1)
func RegExpMatch(s string, p string) bool {

	return true
}

// FindMedianSortedArrays LT4 Median of Two Sorted Arrays
// TIme complexity O(n)
// Space complexity O(1)
func findMedianSortedArrays(nums1 []int, nums2 []int) float64 {
	merged := make([]int, 0, len(nums1)+len(nums2))
	i, j := 0, 0
	for i < len(nums1) && j < len(nums2) {
		if nums1[i] < nums2[j] {
			merged = append(merged, nums1[i])
			i++
		} else {
			merged = append(merged, nums2[j])
			j++
		}
	}
	merged = append(merged, nums1[i:]...)
	merged = append(merged, nums2[j:]...)

	totalLength := len(merged)
	mid := totalLength / 2
	if totalLength%2 == 0 {
		return float64(merged[mid-1]+merged[mid]) / 2.0
	}
	return float64(merged[mid])
}
