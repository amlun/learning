package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

var visitings []*Visiting
var beds = new(Beds)
var Debug = false

type Visiting struct {
	Start int `json:"s"`
	End   int `json:"e"`
}

func (v *Visiting) String() string {
	s, _ := json.Marshal(v)
	return string(s)
}

type Beds struct {
	Total     int   `json:"total"`
	InUse     int   `json:"use"`
	UsrArr    []int `json:"usr_arr"` // 被占用的床铺结束时间
	StartTime int   `json:"st"`      // 最晚的开始时间
}

func (b *Beds) String() string {
	b.InUse = len(beds.UsrArr)
	s, _ := json.Marshal(b)
	return string(s)
}

func main() {
	// 猫的数量和床位的数量
	var newReadBuffer = bufio.NewReaderSize(os.Stdin, 1024*1024)
	firstLine, _, _ := newReadBuffer.ReadLine()
	numArr := strings.Split(string(firstLine), " ")
	if len(numArr) < 2 {
		return
	}
	kittenNum, _ := strconv.Atoi(numArr[0])
	beds.Total, _ = strconv.Atoi(numArr[1])
	// 根据猫的数量生成Visiting
	for i := 0; i < kittenNum; i++ {
		l, _, _ := newReadBuffer.ReadLine()
		arr := strings.Split(string(l), " ")
		if len(arr) < 2 {
			break
		}
		start, _ := strconv.Atoi(arr[0])
		end, _ := strconv.Atoi(arr[1])
		visitings = append(visitings, &Visiting{
			Start: start,
			End:   end,
		})
	}
	// 处理
	process()
}

func process() {
	var total int
	// 对visitings进行排序，按照end排序
	sort.SliceStable(visitings, func(i, j int) bool {
		return visitings[i].End < visitings[j].End
	})
	DebugLog("所有的猫 %s\n", visitings)
	// 排序完记录当前ben使用数量
	for _, v := range visitings {
		DebugLog("猫来了，需要住宿的开始时间是 %d，结束时间是 %d\n", v.Start, v.End)
		DebugLog("当前床铺占用情况：beds is %v\n", beds)
		flag := appendVistor(v)
		if flag {
			total++
		}
	}
	fmt.Println(total)
}

func appendVistor(visitor *Visiting) bool {
	DebugLog("准备给 %v 安排床铺\n", visitor)
	var pos int
	for i := len(beds.UsrArr) - 1; i >= 0; i-- {
		// 如果可以，安排在v 后面，并且替换掉v，TODO 优化，可以二分
		if visitor.Start >= beds.UsrArr[i] {
			pos = i + 1
			break
		}
	}
	if pos > 0 {
		// 删除第max个元素
		DebugLog("安排在了第 %d 个猫后面，离开后可以接着住\n", pos)
		beds.UsrArr = append(beds.UsrArr[:pos-1], beds.UsrArr[pos:]...)
	}
	if len(beds.UsrArr) < beds.Total {
		DebugLog("这只猫占用了一个床铺，开始时间是 %d，结束时间是 %d\n", visitor.Start, visitor.End)
		beds.UsrArr = append(beds.UsrArr, visitor.End)
		DebugLog("安排完后床铺占用情况：beds is %v\n", beds)
		return true
	}
	DebugLog("没有可安排的床铺----------------------------------------------\n")
	return false
}

func DebugLog(format string, v ...interface{}) {
	if Debug {
		fmt.Printf(format, v...)
	}
}
