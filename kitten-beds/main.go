package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

var (
	t  int      // 床总数
	kn int      // 猫总数
	vs [][2]int // 猫访问列表 [[1,2],[3,4],[5,6],[7,8]...]
	bs []int    // 床使用情况，做顺序遍历，排序
)

func main() {
	rb := bufio.NewReaderSize(os.Stdin, 1024*1024)
	fl, _, _ := rb.ReadLine()
	arr := strings.Split(string(fl), " ")
	kn, _ = strconv.Atoi(arr[0])
	t, _ = strconv.Atoi(arr[1])
	vs = make([][2]int, kn)
	for i := 0; i < kn; i++ {
		l, _, _ := rb.ReadLine()
		arr := strings.Split(string(l), " ")
		vs[i][0], _ = strconv.Atoi(arr[0])
		vs[i][1], _ = strconv.Atoi(arr[1])
	}
	sort.Slice(vs, func(i, j int) bool {
		return vs[i][1] < vs[j][1]
	})
	var total int
	var pos int
	for _, v := range vs {
		pos = RightBound(bs, v[0])
		if pos > 0 && pos <= len(bs) {
			bs = append(bs[:pos-1], bs[pos:]...) // TODO 可以优化，要移动pos后的所有元素，复杂度O(n)
		}
		if len(bs) < t {
			bs = append(bs, v[1])
			total++
		}
	}
	// 输出
	fmt.Println(total)
}

// 返回 >= target 的索引
func RightBound(arr []int, target int) int {
	if len(arr) == 0 {
		return -1
	}
	left := 0
	right := len(arr)
	for left < right {
		mid := (left + right) >> 1
		if arr[mid] == target {
			left = mid + 1
		} else if arr[mid] < target {
			left = mid + 1
		} else if arr[mid] > target {
			right = mid
		}
	}
	return left
}
