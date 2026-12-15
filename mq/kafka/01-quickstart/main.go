package main

import (
	"fmt"
	"log"
	"time"

	"github.com/IBM/sarama"
)

func main() {
	if err := demo(); err != nil {
		log.Fatal(err)
	}
}

func demo() error {
	const host = "127.0.0.1"
	const port = 9092
	// 服务节点
	brokers := []string{fmt.Sprintf("%s:%d", host, port)}

	// 消息类型
	const topic = "go-quickstart"
	const message = "你好，Kafka！"

	// 1. 同步发送，等待 Kafka 告诉我们消息写到了哪里。
	producer, err := sarama.NewSyncProducer(brokers, nil)
	if err != nil {
		return fmt.Errorf("创建生产者: %w", err)
	}
	defer producer.Close()

	partition, offset, err := producer.SendMessage(&sarama.ProducerMessage{
		Topic: topic,
		Value: sarama.StringEncoder(message),
	})
	if err != nil {
		return fmt.Errorf("发送消息: %w", err)
	}
	fmt.Printf("发送成功 topic=%s partition=%d offset=%d\n", topic, partition, offset)

	// 2. 从刚才写入的位置开始读。这里直接指定分区，不使用消费组。
	config := sarama.NewConfig()
	// 开启消费者错误返回
	config.Consumer.Return.Errors = true
	consumer, err := sarama.NewConsumer(brokers, config)
	if err != nil {
		return fmt.Errorf("创建消费者: %w", err)
	}
	defer consumer.Close()

	partitionConsumer, err := consumer.ConsumePartition(topic, partition, offset)
	if err != nil {
		return fmt.Errorf("订阅分区: %w", err)
	}
	defer partitionConsumer.Close()

	// 3. 只读取一条消息，检查位置和内容。
	select {
		// <-：从 Channel 接收数据
		case msg, ok := <-partitionConsumer.Messages():
			if !ok {
				return fmt.Errorf("消息通道已关闭")
			}
			if msg.Offset != offset || string(msg.Value) != message {
				return fmt.Errorf("收到的消息与发送的消息不符")
			}
			fmt.Printf("收到消息 partition=%d offset=%d 内容=%s\n", msg.Partition, msg.Offset, msg.Value)
			return nil
		case err, ok := <-partitionConsumer.Errors():
			if !ok {
				return fmt.Errorf("错误通道已关闭")
			}
			return err
		case <-time.After(10 * time.Second):
			return fmt.Errorf("等待消息超时")
	}
}
