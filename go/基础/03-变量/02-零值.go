package main

import "fmt"

func main() {
	// 零值和格式化输出
	var localStr string
	var localInt int
	var ok bool
	var p *int
	var err error
	fmt.Printf("默认 [%v]，带引号 [%q]\n", localStr, localStr)
	fmt.Println(localInt, ok, p == nil, err == nil)
}
