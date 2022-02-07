package main

import (
	"bufio"
	"fmt"
	"math/big"
	"os"
)

func main() {
	input := bufio.NewScanner(os.Stdin)
	for input.Scan() {
		process(input.Text())
	}
}

func process(str string) {
	// 初始化
	var bs = []byte(str)
	var charMap = make(map[byte]int, 0)
	// 原始
	strLen := len(bs)
	original := BigFactorial(int64(strLen))
	for _, b := range bs {
		charMap[b]++
	}
	// 有重复的
	for _, c := range charMap {
		if c > 1 {
			quo := Factorial(int64(c))
			original.Quo(original, big.NewInt(quo))
		}
	}
	fmt.Println(original.String())
}

func Factorial(n int64) (result int64) {
	if n > 0 {
		return n * Factorial(n-1)
	}
	return 1
}

func BigFactorial(n int64) (result *big.Int) {
	result = big.NewInt(1)
	if n > 0 {
		return result.Mul(big.NewInt(n), BigFactorial(n-1))
	}
	return result
}
