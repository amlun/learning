package main

import "fmt"

func main() {
	nums1 := []int{1, 2, 3, 0, 0, 0}
	nums2 := []int{2, 5, 6}
	fmt.Println(nums1, nums2)

	merge(nums1, 3, nums2, 3)

	fmt.Println("result:")
	fmt.Println(nums1, nums2)
}

func merge(nums1 []int, m int, nums2 []int, n int) {
	l := m + n
	i, j, l := m-1, n-1, m+n-1
	for i >= 0 && j >= 0 {
		if nums1[i] <= nums2[j] {
			nums1[l] = nums2[j]
			j--
		} else {
			nums1[l] = nums1[i]
			i--
		}
		l--
	}
	// 剩余部分
	copy(nums1[0:j+1], nums2[0:j+1])

}
