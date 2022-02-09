package main

import "fmt"

type ListNode struct {
	Val  int
	Next *ListNode
}

func NewListNode(ints []int) *ListNode {
	l := &ListNode{Val: ints[0]}
	for i := 1; i < len(ints); i++ {
		l.Next = &ListNode{Val: ints[i]}
		l = l.Next
	}
	return l
}

func main() {
	l1 := NewListNode([]int{2, 4, 3})
	fmt.Println(l1)
	l2 := NewListNode([]int{5, 6, 4})
	fmt.Println(l2)
	l3 := addTwoNumbers(l1, l2)
	fmt.Println(l3)
}

func addTwoNumbers(l1 *ListNode, l2 *ListNode) *ListNode {
	var result *ListNode
	var flag bool
	for l1 != nil || l2 != nil {
		var cur *ListNode
		if flag {
			cur = new(ListNode)
			cur.Val = 1
		}
		if cur == nil {
			cur = new(ListNode)
		}
		if l1 != nil {
			cur.Val += l1.Val
			l1 = l1.Next
		}
		if l2 != nil {
			cur.Val += l2.Val
			l2 = l2.Next
		}
		if cur.Val >= 10 {
			flag = true
			cur.Val -= 10
		} else {
			flag = false
		}
		if result == nil {
			result = cur
		} else {
			result.Next = cur
		}
	}

	if flag {
		result.Next = &ListNode{Val: 1}
	}

	return result
}
