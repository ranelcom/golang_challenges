package main

import (
	"fmt"
	//"strings"
)

func isPalindrome(s string) bool {
	// Convert to lowercase and remove non-alphanumeric characters
	/*
	s = strings.ToLower(strings.Join(strings.FieldsFunc(s, func(r rune) bool {
		return !('a' <= r && r <= 'z' || '0' <= r && r <= '9')
	}), ""))
	*/

	// Compare characters from start and end
	for i := 0; i < len(s)/2; i++ {
		if s[i] != s[len(s)-1-i] {
			return false
		}
	}
	return true
}

func main() {
	// Test cases
	testStrings := []string{
		"A man, a plan, a canal: Panama",
		"race a car",
		"Was it a car or a cat I saw?",
		"hello",
		"oso",
	}

	for _, str := range testStrings {
		if isPalindrome(str) {
			fmt.Printf("'%s' is a palindrome\n", str)
		} else {
			fmt.Printf("'%s' is not a palindrome\n", str)
		}
	}
}
