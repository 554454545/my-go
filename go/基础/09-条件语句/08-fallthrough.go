package main

import "fmt"

func main() {
	score := 85
	switch {
	case score >= 60:
		fmt.Println("及格")
		fallthrough // 继续执行下一个case，不管下一个case的条件是否满足
	case score >= 0:
		fmt.Println("分数有效")
	}
}
