package main

import "fmt"

func main() {
	grid := [][]byte{
		{'1', '1', '1', '1', '0'},
		{'1', '1', '0', '1', '0'},
		{'1', '1', '0', '0', '0'},
		{'0', '0', '0', '0', '0'},
	}
	c := numIslands(grid)
	fmt.Println(c)
}

func numIslands(grid [][]byte) int {
	if len(grid) == 0 {
		return 0
	}
	var count int
	for i := 0; i < len(grid); i++ {
		for j := 0; j < len(grid[0]); j++ {
			if grid[i][j] == '1' {
				count += 1
				dfs(grid, i, j)
			}
		}
	}
	return count
}

func dfs(grid [][]byte, i, j int) {
	// 处理边界
	if i < 0 || j < 0 || i >= len(grid) || j >= len(grid[0]) || grid[i][j] == '0' {
		return
	}
	grid[i][j] = '0' // 设置为0
	// 处理上下左右
	dfs(grid, i, j-1)
	dfs(grid, i, j+1)
	dfs(grid, i-1, j)
	dfs(grid, i+1, j)
}
