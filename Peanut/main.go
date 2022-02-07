package main

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

func main() {
	var flag, boxFlag, peanutFlag bool
	var box, peanut = 0, 0 // 计数
	input := bufio.NewScanner(os.Stdin)
	for input.Scan() {
		if !flag {
			box, _ = strconv.Atoi(input.Text())
			flag = true
			continue
		}
		line := strings.Split(input.Text(), " ")

	}
}

func process() {

}
