package main

import "fmt"

func main() {
	digits := []int{9, 9, 9}
	fmt.Println(plusOne(digits))
}

func plusOne(digits []int) []int {
	l := len(digits)
	for i := l - 1; i >= 0; i-- {
		if digits[i] == 9 {
			digits[i] = 0
		} else {
			digits[i] += 1
			return digits
		}
	}
	// 已经遍历完，还需要进位
	digits = make([]int, l+1)
	digits[0] = 1
	return digits
}
