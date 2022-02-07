package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

const (
	earthDay = 365 // 地球绕日周期
	marsDay  = 687 // 火星绕日周期
)

func main() {
	input := bufio.NewScanner(os.Stdin)
	var i int
	for input.Scan() {
		i++
		numArr := strings.Split(string(input.Text()), " ")
		earthDay, _ := strconv.Atoi(numArr[0])
		marsDay, _ := strconv.Atoi(numArr[1])
		sum := process(earthDay, marsDay)
		fmt.Printf("Case %d: %d\n", i, sum)
	}
}

// 365 * m = 687 * n - m + e
func process(e, m int) int {
	if e == 0 && m == 0 {
		return 0
	}
	if (earthDay - e) == (marsDay - m) {
		return earthDay - e
	}
	var j int
	for i := 1; i <= math.MaxInt64; i++ {
		j = earthDay*i + m - e
		if j%marsDay == 0 {
			return j - m
		}
	}
	return 0
}
