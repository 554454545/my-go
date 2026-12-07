# 连接 Redis

使用 go-redis 连接 Redis 并通过 PING 验证连接。

在 basic 目录运行：go run ./01-connect

示例从当前用户主目录下的 software/redis/conf/credentials.env 读取 REDIS_HOST、REDIS_PORT、REDIS_PASSWORD；该文件不提交到仓库。
