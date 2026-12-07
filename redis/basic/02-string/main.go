package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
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
	configPath := filepath.Join(home, "software", "redis", "conf", "credentials.env")
	config, err := godotenv.Read(configPath)
	if err != nil {
		return fmt.Errorf("读取 Redis 配置: %w", err)
	}
	host, port, password := config["REDIS_HOST"], config["REDIS_PORT"], config["REDIS_PASSWORD"]
	if host == "" || port == "" || password == "" {
		return fmt.Errorf("Redis 配置缺少地址、端口或密码")
	}

	client := redis.NewClient(&redis.Options{
		Addr:     net.JoinHostPort(host, port),
		Password: password,
		DB:       0,
	})
	defer client.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 每次生成不同的练习 key，避免覆盖已有数据。
	id := make([]byte, 8)
	if _, err := rand.Read(id); err != nil {
		return fmt.Errorf("生成练习标识: %w", err)
	}
	key := "learn:go-redis:string:" + hex.EncodeToString(id)
	fmt.Println("练习 key:", key)

	// SET key value，设置 2 分钟有效期。
	if err := client.Set(ctx, key, "hello redis", 2 * time.Minute).Err(); err != nil {
		return fmt.Errorf("SET 失败: %w", err)
	}
	fmt.Println("SET：写入成功，初始有效期 2 分钟")

	// GET key，读取 String。
	value, err := client.Get(ctx, key).Result()
	if err != nil {
		return fmt.Errorf("GET 失败: %w", err)
	}
	fmt.Println("GET：", value)

	// EXPIRE key 90，重新设置过期时间。
	changed, err := client.Expire(ctx, key, 90 * time.Second).Result()
	if err != nil {
		return fmt.Errorf("EXPIRE 失败: %w", err)
	}
	fmt.Println("EXPIRE：设置成功 =", changed)

	// TTL key，查看剩余有效期。
	ttl, err := client.TTL(ctx, key).Result()
	if err != nil {
		return fmt.Errorf("TTL 失败: %w", err)
	}
	fmt.Println("TTL：剩余", ttl)

	// 先检查一个不存在的 key，理解 redis.Nil。
	missingKey := key + ":missing"
	count, err := client.Exists(ctx, missingKey).Result()
	if err != nil {
		return fmt.Errorf("EXISTS 失败: %w", err)
	}
	if count != 0 {
		return fmt.Errorf("预期的空 key 已存在，停止演示")
	}
	_, err = client.Get(ctx, missingKey).Result()
	switch {
		case errors.Is(err, redis.Nil):
			fmt.Println("GET 不存在的 key：redis.Nil，表示键不存在")
		case err != nil:
			return fmt.Errorf("读取不存在的 key 时发生其他错误: %w", err)
		default:
			return fmt.Errorf("预期键不存在，但读取到了值")
	}
	fmt.Println("练习结束；该 key 会在过期后自动失效。")
	return nil
}
