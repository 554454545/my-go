# 异步生产者

```bash
cd ~/workspace/my-go/mq/kafka/06-async-producer
go run .
```

Input 接收 10 条待发消息。观察 Successes 和 Errors 如何返回结果。调用 AsyncClose 后仍要等通道排空。

[返回目录与环境说明](../README.md)
