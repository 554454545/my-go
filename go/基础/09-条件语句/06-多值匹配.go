package main

import "fmt"

func main() {
	day := 6
	switch day {
	case 1, 2, 3, 4, 5: // 可以匹配多个值，只需要满足其中一个即可
		fmt.Println("工作日")
	case 6, 7:
		fmt.Println("周末")
	}
}
