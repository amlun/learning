package main

import "fmt"

func main() {
	fmt.Println(longestCommonPrefix([]string{"abc", "a"}))

}

func longestCommonPrefix(strs []string) string {
	var chars = strs[0]
	var index = 0
	var flag bool
	// 确定前缀字符串
	for i := 1; i <= len(chars); i++ {
		// 分别和字符串比较
		for j := 1; j < len(strs); j++ {
			if len(strs[j]) < i {
				flag = true
				break
			}
			if chars[:i] != strs[j][:i] {
				flag = true
				break
			}
		}
		if flag {
			break
		}
		index = i
		flag = false
	}
	if index <= 0 {
		return ""
	}
	return chars[:index]
}
