// 演示切片常用操作: append 追加元素、len/cap 查看长度容量、copy 复制独立备份
package main

import "fmt"

func main() {
	shoppingList := []string{"牛奶"}

	shoppingList = append(shoppingList, "面包")
	shoppingList = append(shoppingList, "水果", "蔬菜")

	fmt.Printf("购物清单: %v\n", shoppingList)
	// 购物清单: [牛奶 面包 水果 蔬菜]
	fmt.Printf("清单长度: %d\n", len(shoppingList))
	// 清单长度: 4
	fmt.Printf("清单容量: %d\n", cap(shoppingList))
	// 清单容量: 4

	// 使用 copy 创建独立备份 (目标切片需先 make 好长度)
	backup := make([]string, len(shoppingList))
	copy(backup, shoppingList)
	fmt.Printf("备份清单: %v\n", backup)
	// 备份清单: [牛奶 面包 水果 蔬菜]
}
