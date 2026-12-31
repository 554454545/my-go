package main

import "fmt"

func getUser() (string, int) {
	return "张三", 18
}

func main() {
	// 只保留需要的返回值
	name, _ := getUser()
	_, age := getUser()
	fmt.Println(name)
	fmt.Println(age)
}
