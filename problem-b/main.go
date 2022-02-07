package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// range 0 – 31
type BitMap []byte

func NewBitMap() BitMap {
	m := make(BitMap, 32)
	for i := 0; i < 32; i++ {
		m[i] = '?'
	}
	return m
}

func main() {
	input := bufio.NewScanner(os.Stdin)
	for input.Scan() {
		num, _ := strconv.Atoi(input.Text())
		if num == 0 {
			break
		}
		m := NewBitMap()
		for k := 0; k < num; k++ {
			input.Scan()
			line := strings.Split(input.Text(), " ")
			op := line[0]
			switch op {
			case "SET":
				i, _ := strconv.Atoi(line[1])
				m[31-i] = '1'
			case "CLEAR":
				i, _ := strconv.Atoi(line[1])
				m[31-i] = '0'
			case "AND": //两个位都为1时，结果才为1
				i, _ := strconv.Atoi(line[1])
				j, _ := strconv.Atoi(line[2])
				if m[31-i] == '0' || m[31-j] == '0' {
					m[31-i] = '0'
				} else if m[31-i] == '1' && m[31-j] == '1' {
					m[31-i] = '1'
				} else {
					m[31-i] = '?'
				}
			case "OR": //两个位都为0时，结果才为0
				i, _ := strconv.Atoi(line[1])
				j, _ := strconv.Atoi(line[2])
				// 0 | 0 = 0, 1 | 1 = 1
				if m[31-i] == '0' && m[31-j] == '0' {
					m[31-i] = '0'
				} else if m[31-i] == '1' || m[31-j] == '1' {
					m[31-i] = '1'
				} else {
					m[31-i] = '?'
				}
			default:
			}
		}
		var bs []byte
		for _, v := range m {
			bs = append(bs, v)
		}
		fmt.Printf("%s\n", bs)
	}
}
