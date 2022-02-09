package main

import "fmt"

func main() {
	nums := []int{0, 1, 2, 2, 3, 0, 4, 2}
	val := 2
	index := removeElement(nums, val)
	fmt.Println(nums[:index])
}

func removeElement(nums []int, val int) int {
	l := len(nums)
	count := 0 // 计数
	for i := 0; i < l; i++ {
		if nums[i] != val {
			nums[count] = nums[i]
			count++
		}
	}
	//tail := count
	//for i := 0; i < l-count; i++ {
	//	if nums[i] == val {
	//		for tail > 0 {
	//			if nums[l-tail] != val {
	//				nums[i] = nums[l-tail]
	//				nums[l-tail] = val
	//				tail--
	//				break
	//			}
	//			tail--
	//		}
	//	}
	//}
	return count
}
