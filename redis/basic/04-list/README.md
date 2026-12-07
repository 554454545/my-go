# list：用 Go 操作 Redis

List 保留元素顺序：RPUSH 从右侧添加，LRANGE 查看范围，LPOP 从左侧取出并删除元素。这里用订单名称演示队列顺序，不是完整的可靠消息队列。

## 运行

在 CPU 服务器执行：

```bash
cd ~/workspace/back_learn/redis/basic
go run ./04-list
```

程序读取用户主目录下的 `software/redis/conf/credentials.env`。配置包含密码，请勿提交。每次运行生成随机练习 key，首次写入后设置 10 分钟有效期，可在 Redis Commander 中查看。若首次写入成功但设置过期时间失败，该 key 可能需要手动删除。

## 参考

- [go-redis 官方入门](https://redis.io/docs/latest/develop/clients/go/)
- [Redis 数据类型](https://redis.io/docs/latest/develop/data-types/)
- [课程资料](https://github.com/LINJIANG12/video2book-courses/tree/main/计算机/数据库/黑马程序员Redis入门到实战)
