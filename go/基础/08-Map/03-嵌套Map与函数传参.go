// 演示嵌套 Map 以及 Map 作为函数参数 (引用类型, 函数内修改直接影响原 Map)
package main

import "fmt"

func updatePrice(prices map[string]float64, fruit string, price float64) {
	prices[fruit] = price
}

func main() {
	// 1. 嵌套 Map
	studentScores := map[string]map[string]int{
		"张三": {
			"数学": 95,
			"英语": 88,
			"语文": 92,
		},
		"李四": {
			"数学": 90,
			"英语": 85,
			"语文": 88,
		},
	}
	englishScore := studentScores["张三"]["英语"]
	fmt.Printf("张三的英语成绩是: %d\n", englishScore)
	// 张三的英语成绩是: 88

	// 2. Map 作为函数参数
	fruitPrices := map[string]float64{
		"苹果": 5.5,
		"香蕉": 3.8,
	}
	updatePrice(fruitPrices, "苹果", 6.0)
	fmt.Printf("更新后苹果的价格: %.2f\n", fruitPrices["苹果"])
	// 更新后苹果的价格: 6.00
}
