package main

import "fmt"

func main() {
	s := "   fly me   to   the moon  "
	l := lengthOfLastWord(s)
	fmt.Println(l)
}

func lengthOfLastWord(s string) int {
	l := len(s)
	var start, end int
	for i := l - 1; i >= 0; i-- {
		if end == 0 { // 初始化 start, end
			if s[i] != ' ' {
				start, end = i, i
			}
		} else {
			if s[i] != ' ' {
				start = i
			} else {
				break
			}
		}
	}
	return end - start + 1
}
