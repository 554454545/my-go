package main

import (
	"context"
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
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("获取用户目录失败: %w", err)
	}

	configPath := filepath.Join(home, "software", "redis", "conf", "credentials.env")
	config, err := godotenv.Read(configPath)
	if err != nil {
		return fmt.Errorf("读取 Redis 配置失败: %w", err)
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

	// Go 程序向 Redis 发请求时，最多等 5 秒
	ctx, cancel := context.WithTimeout(context.Background(), 5 * time.Second)
	defer cancel()

	reply, err := client.Ping(ctx).Result()
	if err != nil {
		return fmt.Errorf("连接 Redis 失败: %w", err)
	}
	fmt.Println("Redis 连接成功:", reply)
	return nil
}
