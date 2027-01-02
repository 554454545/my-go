// 演示使用 value, ok := m[key] 判断键是否存在 (避免把不存在误判为零值 0)
package main

import "fmt"

func main() {
	userAge := map[string]int{
		"Alice": 25,
		"Bob":   30,
	}

	age, exists := userAge["Tom"]
	if exists {
		fmt.Printf("Tom的年龄是: %d\n", age)
	} else {
		fmt.Println("Tom不在map中")
		// Tom不在map中
	}
}
