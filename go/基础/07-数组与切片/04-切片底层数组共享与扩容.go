// 演示切片三大注意事项: 共享底层数组、append 扩容分家、make 预分配容量减少重新分配
package main

import "fmt"

func main() {
	// 1. 多个切片共享同一底层数组: 改 s1 会影响 s2 和原数组 arr
	arr := [5]int{10, 20, 30, 40, 50}
	s1 := arr[1:3]
	s2 := arr[2:4]
	s1[1] = 999
	fmt.Println("修改 s1[1] 后的 s2:", s2)
	// 修改 s1[1] 后的 s2: [999 40]
	fmt.Println("修改 s1[1] 后的 arr:", arr)
	// 修改 s1[1] 后的 arr: [10 20 999 40 50]

	// 2. append 超过容量 cap 时会分配新的底层数组 (扩容分家), 之后修改不再影响原切片
	base := make([]int, 2, 2)
	base[0], base[1] = 1, 2
	grown := append(base, 3)
	grown[0] = 888
	fmt.Printf("扩容后 base: %v (len=%d, cap=%d)\n", base, len(base), cap(base))
	// 扩容后 base: [1 2] (len=2, cap=2)
	fmt.Printf("扩容后 grown: %v (len=%d, cap=%d)\n", grown, len(grown), cap(grown))
	// 扩容后 grown: [888 2 3] (len=3, cap=4)

	// 3. make 提前指定容量 (类似 C++ vector.reserve), 减少循环 append 时的扩容搬家次数
	prealloc := make([]int, 0, 100)
	for i := 0; i < 5; i++ {
		prealloc = append(prealloc, i)
	}
	fmt.Printf("预分配切片: %v (len=%d, cap=%d)\n", prealloc, len(prealloc), cap(prealloc))
	// 预分配切片: [0 1 2 3 4] (len=5, cap=100)
}
