package main

import (
	"fmt"
	"strconv"
)

func isPalindrome(num int32) bool {
	if num < 0 {
		return false
	}
	strNum := strconv.Itoa(int(num))
	for i := 0; i < len(strNum)/2; i++ {
		if strNum[i] != strNum[len(strNum)-1-i] {
			return false
		}
	}
	return true
}

func main() {
	// Test cases
	testNumbers := []int32{
		2456,
		1234321,
		123321,
		123456,
	}

	for _, num := range testNumbers {
		if isPalindrome(num) {
			fmt.Printf("'%d' is a palindrome\n", num)
		} else {
			fmt.Printf("'%d' is not a palindrome\n", num)
		}
	}
}