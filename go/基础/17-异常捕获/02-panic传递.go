// 演示 panic 沿调用链向外冒泡传递, 以及在最近一层 recover 接住后的恢复位置
package main

import "fmt"

func testPanic1() {
	fmt.Println("testPanic1上半部分")
	testPanic2()
	// testPanic2 内部已经 recover 化解了 panic, 因此这里照常继续执行
	fmt.Println("testPanic1下半部分")
}

func testPanic2() {
	defer func() {
		recover()
	}()
	fmt.Println("testPanic2上半部分")
	testPanic3()
	// 不会执行: panic 冒泡到 testPanic2 后直接退出并触发 defer recover
	fmt.Println("testPanic2下半部分")
}

func testPanic3() {
	fmt.Println("testPanic3上半部分")
	shouldPanic := true
	if shouldPanic {
		panic("在testPanic3出现了panic")
	}
	// 不会执行
	fmt.Println("testPanic3下半部分")
}

func main() {
	fmt.Println("程序开始")
	testPanic1()
	fmt.Println("程序结束")
	// 实际运行输出:
	// 程序开始
	// testPanic1上半部分
	// testPanic2上半部分
	// testPanic3上半部分
	// testPanic1下半部分
	// 程序结束
}
