package utils

import "testing"

func TestRightBound(t *testing.T) {
	arr := []int{1, 3, 4, 5, 7, 9, 11, 11, 15, 16, 18, 20}
	p := RightBound(arr, 21)
	t.Log(p)
}
