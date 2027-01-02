// 演示 Map 的 3 种定义方式 (make / 字面量 / var+make) 以及增删改查和遍历
package main

import "fmt"

func main() {
	// 1. 使用 make 创建 (分配底层哈希表内存, 初始化为可用状态)
	fruitPrices := make(map[string]float64)
	fruitPrices["苹果"] = 5.5
	fruitPrices["香蕉"] = 3.8
	fruitPrices["橙子"] = 4.2

	// 2. 创建时直接初始化
	studentScores := map[string]int{
		"张三": 95,
		"李四": 88,
		"王五": 92,
	}
	fmt.Println("studentScores:", studentScores)
	// studentScores: map[张三:95 李四:88 王五:92]

	// 3. 只声明时零值是 nil, 必须先 make 初始化才能写入, 否则 panic
	var prices map[string]float64
	prices = make(map[string]float64)
	prices["梨"] = 4.0
	fmt.Println("prices:", prices)
	// prices: map[梨:4]

	// 获取、修改、删除
	applePrice := fruitPrices["苹果"]
	fmt.Printf("苹果的价格是: %.2f元\n", applePrice)
	// 苹果的价格是: 5.50元

	fruitPrices["苹果"] = 5.8
	delete(fruitPrices, "香蕉")

	for fruit, price := range fruitPrices {
		fmt.Printf("%s的价格是: %.2f元\n", fruit, price)
	}
	// 苹果的价格是: 5.80元
	// 橙子的价格是: 4.20元
}
