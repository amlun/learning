package main

import (
	"fmt"
	"strconv"
)

func main() {
	fmt.Println(isPalindrome(1211))
}

func isPalindrome(x int) bool {
	if x < 0 {
		return false
	}
	s := strconv.Itoa(x)
	l := len(s)
	for i := 0; i < l/2+1; i++ {
		if s[i] != s[l-1-i] {
			return false
		}
	}
	return true
}
