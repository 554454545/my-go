// 演示切片的 3 种创建方式, 以及 arr[1:4] 左闭右开切片规则
package main

import "fmt"

func main() {
	// 1. 字面量直接创建
	fruits := []string{"苹果", "香蕉", "橙子"}
	fmt.Println("fruits:", fruits)
	// fruits: [苹果 香蕉 橙子]

	// 2. 使用 make 创建: make([]类型, 初始长度 len, 底层容量 cap)
	numbers := make([]int, 3, 5)
	fmt.Printf("numbers: %v, len=%d, cap=%d\n", numbers, len(numbers), cap(numbers))
	// numbers: [0 0 0], len=3, cap=5

	// 3. 从数组切出切片: 左闭右开 [1, 4), 取下标 1, 2, 3 的元素 -> [2 3 4]
	arr := [5]int{1, 2, 3, 4, 5}
	slice := arr[1:4]
	fmt.Printf("slice: %v, len=%d, cap=%d\n", slice, len(slice), cap(slice))
	// slice: [2 3 4], len=3, cap=4
}
