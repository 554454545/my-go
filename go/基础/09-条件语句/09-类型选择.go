package main

import "fmt"

func main() {
	var x interface{} = 25.0
	switch v := x.(type) {
	case int:
		fmt.Printf("x是整数，值为%d\n", v)
	case float64:
		fmt.Printf("x是浮点数，值为%.2f\n", v)
	case string:
		fmt.Printf("x是字符串，值为%s\n", v)
	default:
		fmt.Printf("x的类型未知\n")
	}
}
