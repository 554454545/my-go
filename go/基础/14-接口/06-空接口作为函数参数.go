// 演示空接口 interface{} 作为函数参数, 可以接收任意类型的值
package main

import "fmt"

func DoJob(value interface{}) {
	fmt.Printf("value is %v\n", value)
}

func main() {
	val := 10
	DoJob(val)
	// value is 10

	DoJob("golang")
	// value is golang
}
