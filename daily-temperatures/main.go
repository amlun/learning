package main

import "fmt"

func main() {
	t := []int{73, 74, 75, 71, 69, 72, 76, 73}
	fmt.Println(t)
	n := dailyTemperatures(t)
	fmt.Println(n)
}

func dailyTemperatures(temperatures []int) []int {
	l := len(temperatures)
	var days = make([]int, l)
	for i := 0; i < l; i++ {
		days[i] = 0
		for j := i + 1; j < l; j++ {
			if temperatures[j] > temperatures[i] {
				days[i] = j - i
				break
			}
		}
	}
	return days
}
