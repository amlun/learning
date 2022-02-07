package main

import (
	"fmt"
)

func main() {
	var a, b int
	_, err := fmt.Scan(&a, &b)
	if err != nil {
		return
	}
	process(a, b)
}

func process(a, b int) {
	var min, max int
	if a > b {
		min = b + 1
		max = a + 1
	} else {
		min = a + 1
		max = b + 1
	}
	if min == max {
		fmt.Println(min)
	} else {
		for i := min; i <= max; i++ {
			fmt.Println(i)
		}
	}

}
