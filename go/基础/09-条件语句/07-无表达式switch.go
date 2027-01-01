package main

import "fmt"

func main() {
	score := 85
	switch { // 省略条件表达式，默认为true
	case score >= 90:
		fmt.Println("优秀")
	case score >= 80:
		fmt.Println("良好")
	case score >= 60:
		fmt.Println("及格")
	default:
		fmt.Println("不及格")
	}
}
