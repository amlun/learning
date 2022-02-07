package main

import (
	"fmt"
)

func main() {
	//var l, a, b, t, r, n int
	//var ns []int
	//var index int
	//fmt.Scan(&l, &a, &b, &t, &r)
	//fmt.Scan(&n)
	process()
}

// a*t + b*r 拿到咖啡后可以走的距离
// 路过咖啡车是否要丢掉换新的：
// 距离下一个咖啡车的距离 ns[i+1] - ns[i]
// 距离上次拿咖啡的咖啡车距离 n[i]-ns[index]
// 手里拿的咖啡还能走多远 a*t + b*r - (ns[i]-ns[index])
// 如果
func process() {
	l := 100000                                   // 总距离
	a := 100                                      // 不喝咖啡走路速度
	b := 138                                      // 喝咖啡走路速度
	t := 60                                       // 等待咖啡冷却的时间
	r := 300                                      // 喝完咖啡需要的时间
	n := 5                                        // 咖啡车的数量
	ns := []int{5000, 20000, 50000, 55000, 75000} // 咖啡车所在的地点
	var res []int
	var index = 0
	for i := 0; i < n; i++ {
		fmt.Printf("来到第 %d 个咖啡车，已经走了 %d\n", i, ns[i])
		if i == 0 {
			res = append(res, i)
			fmt.Println("拿了咖啡")
		} else {
			ro := a*t + b*r - (ns[i] - ns[index]) // TODO
			fmt.Printf("拿着咖啡已经走了 %d\n", ns[i]-ns[index])
			fmt.Printf("手里拿的咖啡还能走 %d\n", ro)
			if ro < 0 {
				index = i
				res = append(res, i)
				fmt.Println("拿了咖啡")
			} else {
				if i+1 < n { // 非最后一个和最后一个
					if ro < (ns[i+1] - ns[i]) {
						index = i
						res = append(res, i)
						fmt.Println("拿了咖啡")
					}
				} else { // 最后一个
					if ro < (l - ns[i]) {
						index = i
						res = append(res, i)
						fmt.Println("拿了咖啡")
					}
				}
			}
		}
	}
	fmt.Println(res)
}
