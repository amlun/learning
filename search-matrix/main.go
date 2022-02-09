package main

import "fmt"

func main() {
	matrix := [][]int{
		{1, 1},
		//{2, 5, 8, 12, 19},
		//{3, 6, 9, 16, 22},
		//{10, 13, 14, 17, 24},
		//{18, 21, 23, 26, 30},
	}
	fmt.Println(searchMatrix(matrix, 0))
}

func searchMatrix(matrix [][]int, target int) bool {
	return bfs(matrix, target, len(matrix)-1, 0)
}

// i往上找,i--，j往右找,j++
func bfs(matrix [][]int, target, i, j int) bool {
	if i < 0 || j >= len(matrix[0]) {
		return false
	}
	if matrix[i][j] == target {
		return true
	}
	if target > matrix[i][j] {
		return bfs(matrix, target, i, j+1)
	}
	if target < matrix[i][j] {
		return bfs(matrix, target, i-1, j)
	}
	return false
}
