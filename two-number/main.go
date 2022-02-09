package main

import "fmt"

func main() {
	fmt.Println(twoSum([]int{-3, 4, 3, 90}, 0))
}

func twoSum(nums []int, target int) []int {
	var exceptMap = make(map[int]int, target)
	for i, v := range nums {
		// 当前元素的期望元素 -> 当前元素的位置
		exceptMap[target-v] = i
	}
	for j, v := range nums {
		if i, ok := exceptMap[v]; ok {
			if i != j {
				return []int{j, i}
			}
		}
	}
	return []int{}
}
