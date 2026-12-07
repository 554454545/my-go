# String：用 Go 读写 Redis

本练习参考 Redis 客户端基础课程和 go-redis 官方入门指南。

## 运行

在 CPU 服务器的 basic 目录执行：

```bash
cd ~/workspace/back_learn/redis/basic
go run ./02-string
```

程序读取用户主目录下的 software/redis/conf/credentials.env；配置文件包含密码，不要提交到 Git。

## 本节内容

1. SET：写入 String，并指定 2 分钟有效期。
2. GET：读取刚写入的值。
3. EXPIRE：将已有 key 的过期时间改为 90 秒。
4. TTL：查看剩余有效期。
5. redis.Nil：区分 key 不存在和其他 Redis 错误。

程序每次生成不同的 learn:go-redis:string: 前缀练习 key，并设置过期时间，不覆盖已有 key。查看 RDM 的时候，key 过期后不再显示。

## 参考

- https://redis.io/docs/latest/develop/clients/go/
- https://github.com/LINJIANG12/video2book-courses/tree/main/计算机/数据库/黑马程序员Redis入门到实战