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
	key := "learn:go-redis:set:" + hex.EncodeToString(id)
	fmt.Println("练习 key:", key)
	// SADD：集合元素不重复。
	if err := client.SAdd(ctx, key, "user:1", "user:2", "user:1").Err(); err != nil {
		return fmt.Errorf("SADD 失败: %w", err)
	}
	if err := client.Expire(ctx, key, 10*time.Minute).Err(); err != nil {
		return fmt.Errorf("设置过期时间失败: %w", err)
	}
	members, err := client.SMembers(ctx, key).Result()
	if err != nil {
		return fmt.Errorf("SMEMBERS 失败: %w", err)
	}
	fmt.Println("SMEMBERS:", members)
	exists, err := client.SIsMember(ctx, key, "user:1").Result()
	if err != nil {
		return fmt.Errorf("SISMEMBER 失败: %w", err)
	}
	fmt.Println("user:1 是否存在:", exists)
	count, err := client.SCard(ctx, key).Result()
	if err != nil {
		return fmt.Errorf("SCARD 失败: %w", err)
	}
	fmt.Println("成员数量:", count)

	fmt.Println("练习结束；key 会在 10 分钟后过期。")
	return nil
}
