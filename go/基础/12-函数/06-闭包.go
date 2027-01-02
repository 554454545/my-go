package main

import "fmt"

func getNumber() func() int {
	i := 0 // 每次调用 getNumber 都会创建新的 i
	return func() int {
		i++ // 同一个闭包会继续使用同一个 i
		return i
	}
}

func main() {
	// 创建计数器, 此时还没有执行 i++。
	nextNumber := getNumber()

	fmt.Println(nextNumber())
	// 1
	fmt.Println(nextNumber())
	// 2
	fmt.Println(nextNumber())
	// 3

	// 再调用一次 getNumber, 创建独立的计数器。
	nextNumber1 := getNumber()
	fmt.Println(nextNumber1())
	// 1
	fmt.Println(nextNumber1())
	// 2
}
