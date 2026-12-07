# 07 连接池：复用 Redis 连接

连接池由 go-redis 管理，让同一个客户端的多次操作可以复用连接。通常程序启动时创建一个客户端，各请求共用，程序退出时再关闭。

## 参数

下面的值是为了对照视频，**不是生产环境的推荐值**。参数说明以本项目使用的 go-redis v9 为准。

| 参数 | 例子 | 含义 |
| --- | --- | --- |
| `PoolSize` | `8` | 主连接池的基础大小；并非连接总数的上限。 |
| `MaxActiveConns` | `8` | 主连接池最多分配的连接数；`0` 表示不限制。 |
| `MaxIdleConns` | `8` | 最多保留多少个空闲连接；`0` 表示不额外限制。 |
| `MinIdleConns` | `0` | 最少保留多少个空闲连接；`0` 表示不要求预先保留。 |
| `PoolTimeout` | `200*time.Millisecond` | 等待可用连接的最长时间。 |

当连接都在使用、池达到上限时，新的操作会等待；等到超时时间后还拿不到连接，就会返回错误。程序设置的 `context` 期限也可能更早结束操作。

注意：go-redis 新版本还可能为 Pipeline 等操作使用单独的连接池，因此不要把这里的 `MaxActiveConns` 简单理解为整个客户端所有连接的绝对总上限。学习普通命令时，先理解主连接池即可。

## 运行

```bash
cd ~/workspace/back_learn/redis/basic
go run ./07-connection-pool
```

示例只执行三次 `PING`，不创建数据。每次都打印 `PoolStats`：连接总数、空闲连接数和池命中次数。结果会受运行时连接状态影响，不必期待数字完全一致。顺序执行的演示便于观察复用，并不会演示并发下的连接耗尽。

程序读取 `~/software/redis/conf/credentials.env`；其中包含密码，不要提交到 Git。

## 参考

- [go-redis 生产环境：连接池](https://redis.io/docs/latest/develop/clients/go/produsage/)
- [Redis 连接池原理](https://redis.io/docs/latest/develop/clients/pools-and-muxing/)
- [课程资料](https://github.com/LINJIANG12/video2book-courses/tree/main/计算机/数据库/黑马程序员Redis入门到实战)
