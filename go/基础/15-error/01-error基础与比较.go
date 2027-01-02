// 演示 error 作为函数返回值, 以及 errors.New() 返回指针导致直接 == 比较为 false
package main

import (
	"errors"
	"fmt"
)

// getPositiveSelfAdd 正数自加: 传入 <= 0 时返回错误, 正常时返回结果和 nil
func getPositiveSelfAdd(num int) (int, error) {
	if num <= 0 {
		return -1, fmt.Errorf("num is not a positive number")
	}
	return num + 1, nil
}

func main() {
	num1, err1 := getPositiveSelfAdd(1)
	fmt.Printf("nums is %d, err is %v\n", num1, err1)
	// nums is 2, err is <nil>

	num2, err2 := getPositiveSelfAdd(-2)
	fmt.Printf("nums is %d, err is %v\n", num2, err2)
	// nums is -1, err is num is not a positive number

	// errors.New 底层每次返回新分配的指针 &errorString{text}, 地址不同, 因此 == 为 false
	err3 := errors.New("hello")
	err4 := errors.New("hello")
	fmt.Println(err3 == err4)
	// false

	// 比较错误文本内容需要调用 Error() 方法取字符串再比较, 结果为 true (原文此处误写为 false)
	fmt.Println(err3.Error() == err4.Error())
	// true
}
