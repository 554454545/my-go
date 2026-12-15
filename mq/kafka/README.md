# Kafka

Kafka learning code.

## Go 客户端选型

本目录的 Kafka 练习统一使用 [IBM Sarama](https://github.com/IBM/sarama)（`github.com/IBM/sarama`）。生产者用它发送消息，消费者用它读取消息，消费组也通过它管理消费进度。

Sarama 是纯 Go 库，随业务程序一起编译，无需单独部署。Kafka 服务端需要独立运行。

在对应 Go 模块的 `go.mod` 所在目录执行以下命令引入依赖。

```bash
go get github.com/IBM/sarama
```
