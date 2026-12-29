# Kafka

Kafka learning code.

## Go 客户端选型

本目录的 Kafka 练习统一使用 [IBM Sarama](https://github.com/IBM/sarama)（`github.com/IBM/sarama`）。生产者用它发送消息，消费者用它读取消息，消费组也通过它管理消费进度。

Sarama 是纯 Go 库，随业务程序一起编译，无需单独部署。Kafka 服务端需要独立运行。

在对应 Go 模块的 `go.mod` 所在目录执行以下命令引入依赖。

```bash
go get github.com/IBM/sarama
```

## 八节 Go 练习

每节使用独立的 go.mod 和主题。先进入对应目录再运行。参考 [IBM Sarama 示例](https://pkg.go.dev/github.com/IBM/sarama@v1.62.0#pkg-examples)。

服务器已准备好主题。Kafka 停止时按第一节说明启动。需要补建主题时在本目录执行 bash setup.sh，脚本连接本机 9092，使用单副本，跳过已有主题。

1. [基础收发](01-quickstart/README.md)
2. [独立收发](02-producer-consumer/README.md)
3. [多分区](03-partition/README.md)
4. [消费组与重平衡](04-consumer-group/README.md)
5. [消费进度与回放](05-offset/README.md)
6. [异步生产者](06-async-producer/README.md)
7. [消息 Key 与顺序](07-message-key/README.md)
8. [业务重试与死信](08-retry/README.md)
