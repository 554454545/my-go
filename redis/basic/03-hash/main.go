package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"time"

	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "练习失败:", err)
		os.Exit(1)
	}
}

func run() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("获取用户目录: %w", err)
	}
	config, err := godotenv.Read(filepath.Join(home, "software", "redis", "conf", "credentials.env"))
	if err != nil {
		return fmt.Errorf("读取 Redis 配置: %w", err)
	}
	host, port, password := config["REDIS_HOST"], config["REDIS_PORT"], config["REDIS_PASSWORD"]
	if host == "" || port == "" || password == "" {
		return fmt.Errorf("Redis 配置缺少地址、端口或密码")
	}
	client := redis.NewClient(&redis.Options{Addr: net.JoinHostPort(host, port), Password: password, DB: 0})
	defer client.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	// 使用随机后缀，避免覆盖已有数据。
	id := make([]byte, 8)
	if _, err := rand.Read(id); err != nil {
		return fmt.Errorf("生成练习标识: %w", err)
	}
	key := "learn:go-redis:hash:" + hex.EncodeToString(id)
	fmt.Println("练习 key:", key)
	// HSET：一个 key 存储多个字段，模拟用户信息。
	if err := client.HSet(ctx, key, "name", "xiaoming", "age", 20, "city", "beijing").Err(); err != nil {
		return fmt.Errorf("HSET 失败: %w", err)
	}
	if err := client.Expire(ctx, key, 10*time.Minute).Err(); err != nil {
		return fmt.Errorf("设置过期时间失败: %w", err)
	}
	name, err := client.HGet(ctx, key, "name").Result()
	if err != nil {
		return fmt.Errorf("HGET 失败: %w", err)
	}
	fmt.Println("HGET name:", name)
	fields, err := client.HGetAll(ctx, key).Result()
	if err != nil {
		return fmt.Errorf("HGETALL 失败: %w", err)
	}
	fmt.Println("HGETALL:", fields)
	// Scan 根据 redis 标签把 Hash 字段填入 Go 结构体。
	var user struct {
		Name string `redis:"name"`
		Age  int    `redis:"age"`
		City string `redis:"city"`
	}
	if err := client.HGetAll(ctx, key).Scan(&user); err != nil {
		return fmt.Errorf("转换用户信息失败: %w", err)
	}
	fmt.Printf("结构体: %+v\n", user)

	fmt.Println("练习结束；key 会在 10 分钟后过期。")
	return nil
}
