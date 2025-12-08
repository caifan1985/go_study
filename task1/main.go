package main

import (
	"fmt"
)

func main() {

	// Test singleNumber function
	nums := []int{4, 1, 2, 1, 2}
	fmt.Printf("The single number in %v is: %d\n", nums, singleNumber(nums))
	fmt.Printf("The single number in %v is: %d\n", nums, singleNumber1(nums))

	// Test isPalindromicNum function
	num := 121
	fmt.Printf("Is %d a palindromic number? %v\n", num, isPalindromicNum(num))
	fmt.Printf("Is %d a palindromic number? %v\n", num, isPalindromicNum1(num))

}
