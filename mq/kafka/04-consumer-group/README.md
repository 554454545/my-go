# 消费组与重平衡

```bash
cd ~/workspace/my-go/mq/kafka/04-consumer-group
# 终端 A、B 分别执行
go run .
# 终端 C 等 A、B 打印分配结果后执行
go run ./producer
```

三个终端都进入本节目录。观察两个成员分担 3 个分区。按 Ctrl+C 停掉 A，等 B 接管全部分区，再发送 6 条。MarkMessage 标记进度，由 Sarama 定期提交。

[返回目录与环境说明](../README.md)
