package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// 维护变量表
var valueMap = make(map[string]int)

// 维护值表
var reValueMap = make(map[int]string)

func main() {
	var step string
	input := bufio.NewScanner(os.Stdin)
	for input.Scan() {
		step = strings.Split(input.Text(), " ")[0]
		switch step {
		case "def":
			processDef(input.Text())
		case "calc":
			processCalc(input.Text())
		case "clear":
			processClear()
		}
	}
}

// 处理 def foo 3
// arr[1] 是变量名， arr[2] 是变量的值
func processDef(str string) {
	name := strings.Split(str, " ")[1]
	value, _ := strconv.Atoi(strings.Split(str, " ")[2])
	// 如果重复设置值，需要把原来的值移除掉
	if value, ok := valueMap[name]; ok {
		delete(reValueMap, value)
	}
	// 设置新的值
	valueMap[name] = value
	reValueMap[value] = name
}

// 计算并且输出
func processCalc(str string) {
	var total int
	var ope string
	var unknown bool
	calcArr := strings.Split(str, " ")[1:]
	output := strings.Join(calcArr, " ")
	for _, s := range calcArr {
		if isOp(s) { // 如果是操作符
			if s == "=" { // 如果是结尾符，输出结果
				break
			}
			ope = s
		} else { // 如果是变量
			if value, ok := valueMap[s]; ok {
				if ope == "" {
					total += value
				} else {
					total = op(ope, total, value)
				}
			} else {
				unknown = true
			}
		}
	}
	if name, ok := reValueMap[total]; ok && !unknown {
		fmt.Printf("%s %s\n", output, name)
	} else {
		fmt.Printf("%s unknown\n", output)
	}
}

func processClear() {
	valueMap = map[string]int{}
	reValueMap = map[int]string{}
}

func isOp(ope string) bool {
	switch ope {
	case "+":
		return true
	case "-":
		return true
	case "=":
		return true
	default:
		return false
	}
}

func op(ope string, total, value int) int {
	switch ope {
	case "+":
		return total + value
	case "-":
		return total - value
	default:
		return total + value
	}
}
