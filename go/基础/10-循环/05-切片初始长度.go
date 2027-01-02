package main

import "fmt"

func main() {
	// 第二个参数决定初始长度，第三个参数指定容量。
	empty := make([]string, 0)
	reserved := make([]string, 0, 5)
	filled := make([]string, 3)
	fmt.Println(len(empty), cap(empty))
	fmt.Println(len(reserved), cap(reserved))
	fmt.Printf("%q\n", filled)
}
