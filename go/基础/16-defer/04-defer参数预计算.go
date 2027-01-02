// 演示铁律 1: defer 出现时参数就立刻求值锁死 (传值锁死副本, 传指针锁死地址)
package main

import "fmt"

// 例子 1: 传值, defer 出现时 num=1 已锁死, 后面 num=2 不影响输出
func deferExample1() {
	var num = 1
	defer fmt.Printf("num is %d\n", num)

	num = 2
	return
}

func printArr(arr *[4]int) {
	for i := range arr {
		fmt.Println(arr[i])
	}
}

// 例子 2: 传指针, defer 出现时锁死的是地址 &arr, 后面修改地址里的内容会生效
func deferExample2() {
	var arr = [4]int{1, 2, 3, 4}
	defer printArr(&arr)

	arr[0] = 100
	return
}

func main() {
	deferExample1()
	// num is 1
	deferExample2()
	// 100
	// 2
	// 3
	// 4
}
