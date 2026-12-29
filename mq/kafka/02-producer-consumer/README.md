# 独立收发

```bash
cd ~/workspace/my-go/mq/kafka/02-producer-consumer
go run ./consumer
# 终端 B 进入相同目录后执行
go run ./producer -message 订单已支付
```

消费者从最早保留的消息读起。按 Ctrl+C 停止它，再发一条消息。重启消费者，观察历史消息和停机期间写入的消息。

[返回目录与环境说明](../README.md)
