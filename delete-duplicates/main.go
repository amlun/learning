package main

import "fmt"

func main() {
	l1 := []int{1, 1, 2}
	fmt.Println(l1)
	l2 := deleteDuplicates(l1)
	fmt.Println(l2)
}

func deleteDuplicates(list []int) []int {
	listResult := make([]int, 1)
	listResult[0] = list[0]
	i, j := 1, 1
	for i = 1; i < len(list); i++ {
		if list[i] != listResult[j-1] {
			listResult = append(listResult, list[i])
			j++
		}
	}
	return listResult
}

//type ListNode struct {
//	Val  int
//	Next *ListNode
//}
//
//func deleteDuplicates(head *ListNode) *ListNode {
//
//}
