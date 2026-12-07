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
	key := "learn:go-redis:sorted-set:" + hex.EncodeToString(id)
	fmt.Println("练习 key:", key)
	// ZADD：成员各有分数，模拟积分榜。
	if err := client.ZAdd(ctx, key, redis.Z{Score: 80, Member: "xiaoming"}, redis.Z{Score: 95, Member: "xiaohong"}, redis.Z{Score: 90, Member: "xiaoli"}).Err(); err != nil {
		return fmt.Errorf("ZADD 失败: %w", err)
	}
	if err := client.Expire(ctx, key, 10*time.Minute).Err(); err != nil {
		return fmt.Errorf("设置过期时间失败: %w", err)
	}
	ranking, err := client.ZRevRangeWithScores(ctx, key, 0, -1).Result()
	if err != nil {
		return fmt.Errorf("读取排行榜失败: %w", err)
	}
	fmt.Println("排行榜（分数从高到低）:")
	for i, member := range ranking {
		fmt.Printf("第 %d 名: %v，分数 %.0f\n", i+1, member.Member, member.Score)
	}
	rank, err := client.ZRevRank(ctx, key, "xiaoming").Result()
	if err != nil {
		return fmt.Errorf("查询排名失败: %w", err)
	}
	fmt.Println("xiaoming 的排名（从 0 开始）:", rank)
	score, err := client.ZIncrBy(ctx, key, 15, "xiaoming").Result()
	if err != nil {
		return fmt.Errorf("增加分数失败: %w", err)
	}
	fmt.Println("xiaoming 增加后的分数:", score)

	fmt.Println("练习结束；key 会在 10 分钟后过期。")
	return nil
}
