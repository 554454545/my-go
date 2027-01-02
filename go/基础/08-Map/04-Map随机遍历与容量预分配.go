// 演示 Map 预分配容量和随机遍历顺序 (并发安全示例待学完并发编程后补充)
package main

import "fmt"

func main() {
	// 预分配容量, 减少后续扩容次数
	userAges := make(map[string]int, 100)
	userAges["Tom"] = 20
	fmt.Println("userAges len:", len(userAges))
	// userAges len: 1

	// 注意: 不能对 map 元素取地址, 因为扩容时元素地址会变 (&m["a"] 编译报错)
	m := map[string]int{
		"a": 1,
		"b": 2,
		"c": 3,
		"d": 4,
	}

	// 连续遍历三次, 每次输出顺序都可能不同
	for i := 0; i < 3; i++ {
		fmt.Printf("第%d次遍历:", i+1)
		for k, v := range m {
			fmt.Printf(" %s=%d", k, v)
		}
		fmt.Println()
	}
	// 第1次遍历: a=1 b=2 c=3 d=4
	// 第2次遍历: a=1 b=2 c=3 d=4
	// 第3次遍历: d=4 a=1 b=2 c=3
}
