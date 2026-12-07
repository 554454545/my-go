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

	// 同一个客户端管理连接池，多个命令可以复用它。
	client := redis.NewClient(&redis.Options{
		Addr:           net.JoinHostPort(host, port),
		Password:       password,
		DB:             0,
		PoolSize:       8,                      // 基础连接池大小，不是连接总数上限
		MaxActiveConns: 8,                      // 主连接池最多分配 8 个连接
		MaxIdleConns:   8,                      // 最多预备保留 8 个空闲连接
		MinIdleConns:   0,                      // 不要求提前保留空闲连接 -- 如果超过一段时间没人连接，空闲连接就会被释放
		PoolTimeout:    200 * time.Millisecond, // 当连接池里暂时没有可用连接时，一次操作愿意等多久
	})
	defer client.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 连续执行 PING，观察同一个客户端的连接池状态。
	for i := 1; i <= 3; i++ {
		reply, err := client.Ping(ctx).Result()
		if err != nil {
			return fmt.Errorf("第 %d 次 PING 失败: %w", i, err)
		}
		stats := client.PoolStats()
		fmt.Printf("第 %d 次 PING: %s；连接总数: %d，空闲连接: %d，池命中: %d\n", i, reply, stats.TotalConns, stats.IdleConns, stats.Hits)
	}
	return nil
}
