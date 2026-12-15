# 用 Go 发一条 Kafka 消息，再读回来

改编自 IBM Sarama v1.62.0 的 [ExampleSyncProducer](https://github.com/IBM/sarama/blob/v1.62.0/sync_producer_test.go#L583) 和 [ExampleConsumer](https://github.com/IBM/sarama/blob/v1.62.0/consumer_test.go#L2180)。

## 运行

在 CPU 服务器上已创建单分区主题 go-quickstart。进入本目录执行 `go run .`。如果测试服务已停止，可先启动它。

```bash
(cd ~/software/kafka_2.13-4.4.0 && bin/kafka-server-start.sh -daemon config/quickstart.properties)
```

在其他环境中，先准备监听 127.0.0.1:9092 的 Kafka，然后在 Kafka 安装目录创建主题。

```bash
bin/kafka-topics.sh --bootstrap-server 127.0.0.1:9092 --create --if-not-exists --topic go-quickstart --partitions 1 --replication-factor 1
```

## 观察结果

```text
发送成功 topic=go-quickstart partition=0 offset=0
收到消息 partition=0 offset=0 内容=你好，Kafka！
```

再次运行时观察 offset 的变化。它表示消息在分区中的位置。生产者把位置交给消费者，消费者再向 Kafka 读取内容。官方消费者示例从 OffsetNewest 开始等待新消息，这里改为从刚写入的 offset 开始，避免错过已发送的消息。

本例不提交消费组进度。要重读最早保留的消息，可以在 Kafka 安装目录执行以下命令。

```bash
bin/kafka-console-consumer.sh --bootstrap-server 127.0.0.1:9092 --topic go-quickstart --partition 0 --offset earliest --max-messages 1 --formatter-property print.offset=true
```
