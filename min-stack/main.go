package main

import "fmt"

func main() {
	s := Constructor()
	s.Push(3)
	s.Push(2)
	s.Push(5)
	s.Push(4)
	fmt.Println(s)
}

type Node struct {
	Value int
	Min   int
}

type MinStack struct {
	data  []Node
	count int
}

func Constructor() MinStack {
	return MinStack{}
}

func (s *MinStack) Push(val int) {
	node := Node{
		Value: val,
	}
	if s.count == 0 {
		node.Min = val
	} else {
		node.Min = min(val, s.GetMin())
	}
	s.data = append(s.data, node)
	s.count += 1
}

func (s *MinStack) Pop() {
	if s.count == 0 {
		return
	}
	s.count -= 1
	s.data = s.data[:s.count]
}

func (s *MinStack) Top() int {
	if s.count == 0 {
		return -1
	}
	return s.data[s.count-1].Value
}

func (s *MinStack) GetMin() int {
	if s.count == 0 {
		return -1
	}
	return s.data[s.count-1].Min
}

func min(a, b int) int {
	if a > b {
		return b
	}
	return a
}

/**
 * Your MinStack object will be instantiated and called as such:
 * obj := Constructor();
 * obj.Push(val);
 * obj.Pop();
 * param_3 := obj.Top();
 * param_4 := obj.GetMin();
 */
