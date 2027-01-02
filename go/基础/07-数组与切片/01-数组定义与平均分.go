// 演示数组的 4 种定义方式、长度是类型的一部分, 以及数组求平均分示例
package main

import "fmt"

func main() {
	// 1. 基础定义 (默认取零值)
	var emptyScores [3]int
	// 2. 定义时直接赋值
	var prices = [3]float64{10.99, 20.99, 30.99}
	// 3. 编译器自动推导长度
	names := [...]string{"张三", "李四", "王五"}
	// 4. 指定索引位置赋值 (未指定的位置取零值 "")
	colors := [5]string{0: "红", 2: "蓝", 4: "绿"}

	fmt.Println("emptyScores:", emptyScores)
	// emptyScores: [0 0 0]
	fmt.Println("prices:", prices)
	// prices: [10.99 20.99 30.99]
	fmt.Println("names:", names)
	// names: [张三 李四 王五]
	fmt.Printf("colors: %q\n", colors)
	// colors: ["红" "" "蓝" "" "绿"]

	// 实战: 成绩求平均分 (注意: [5]int 和 [3]int 是不同类型, 长度是类型的一部分)
	var scores [5]int = [5]int{95, 89, 92, 88, 96}
	sum := 0
	for _, score := range scores {
		sum += score
	}
	average := float64(sum) / float64(len(scores))
	fmt.Printf("平均分: %.2f\n", average)
	// 平均分: 92.00
}
