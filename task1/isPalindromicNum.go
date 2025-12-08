package main

import "strconv"

func isPalindromicNum(x int) bool {
	if x < 0 {
		return false
	}
	reversed := 0
	original := x
	for x != 0 {
		digit := x % 10
		reversed = reversed*10 + digit
		x /= 10
	}
	return original == reversed
}

func isPalindromicNum1(x int) bool {
	if x < 0 {
		return false
	}
	strNum := strconv.Itoa(x)
	n := len(strNum)
	// for i := 0; i < n/2; i++ {
	// 	if strNum[i] != strNum[n-1-i] {
	// 		return false
	// 	}
	// }

	for i := 0; i < n; {
		if strNum[i] != strNum[n-1] {
			return false
		}
		i++
		n--
	}

	return true
}
