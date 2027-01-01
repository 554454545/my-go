package main

import "fmt"

func main() {
	day := 3
	switch day {
	case 1:
		fmt.Println("星期一")
	case 2:
		fmt.Println("星期二")
	case 3:
		fmt.Println("星期三")
	case 4:
		fmt.Println("星期四")
	case 5:
		fmt.Println("星期五")
	default: // 可选的默认分支，当所有case都不匹配时执行
		fmt.Println("周末")
	}
}
