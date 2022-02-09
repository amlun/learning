package main

import "fmt"

func main() {
	fmt.Println(removeDuplicates([]int{1, 1, 2, 3, 4}))
}

func removeDuplicates(nums []int) int {
	l := len(nums)
	if l <= 0 {
		return l
	}
	p := 1
	for i := 1; i < l; i++ {
		if nums[i] != nums[i-1] { // 交换后前移
			p++
			nums[p] = nums[i]
		}
	}
	return p
}
