# 消息 Key 与顺序

```bash
cd ~/workspace/my-go/mq/kafka/07-message-key
go run .
```

按订单号观察创建、支付、发货的分区和 offset。分区数和哈希算法固定时，同一订单进入同一分区。不同订单也可能落在同一分区。分区间没有全局顺序保证。

[返回目录与环境说明](../README.md)
