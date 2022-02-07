package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Sample struct {
	Speed int
	Time  int
}

func main() {
	var flag, num = 0, 0
	var samples []Sample
	input := bufio.NewScanner(os.Stdin)
	for input.Scan() {
		if flag == 0 {
			num, _ = strconv.Atoi(input.Text())
			if num <= 0 {
				break
			}
			samples = make([]Sample, 0)
			flag = 1
			continue
		}
		// 组合samples
		s := Sample{}
		s.Speed, _ = strconv.Atoi(strings.Split(input.Text(), " ")[0])
		s.Time, _ = strconv.Atoi(strings.Split(input.Text(), " ")[1])
		samples = append(samples, s)
		num--
		// 重置数据，处理 samples
		if num <= 0 {
			flag, num = 0, 0
			process(samples)
		}

	}
}

func process(samples []Sample) {
	var total, pre = 0, 0 // total miles, pre time
	for _, s := range samples {
		total += (s.Time - pre) * s.Speed
		pre = s.Time
	}
	fmt.Printf("%d miles\n", total)
}
