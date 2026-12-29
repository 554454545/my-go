package main

import (
	"flag"
	"fmt"
	"log"
	"time"

	"github.com/IBM/sarama"
)

const (
	host  = "127.0.0.1"
	port  = 9092
	topic = "go-08-retry"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
func run() error {
	brokers := []string{fmt.Sprintf("%s:%d", host, port)}
	failures := flag.Int("failures", 2, "模拟前几次业务处理失败")
	flag.Parse()
	if *failures < 0 {
		return fmt.Errorf("失败次数不能为负数")
	}
	producer, err := sarama.NewSyncProducer(brokers, nil)
	if err != nil {
		return err
	}
	defer producer.Close()
	partition, offset, err := producer.SendMessage(&sarama.ProducerMessage{Topic: topic, Value: sarama.StringEncoder("发放订单积分")})
	if err != nil {
		return err
	}
	consumer, err := sarama.NewConsumer(brokers, nil)
	if err != nil {
		return err
	}
	defer consumer.Close()
	partitionConsumer, err := consumer.ConsumePartition(topic, partition, offset)
	if err != nil {
		return err
	}
	defer partitionConsumer.Close()
	select {
	case msg, ok := <-partitionConsumer.Messages():
		if !ok {
			return fmt.Errorf("消息通道关闭")
		}
		return processWithRetry(producer, msg, *failures)
	case <-time.After(10 * time.Second):
		return fmt.Errorf("等待消息超时")
	}
}

func processWithRetry(producer sarama.SyncProducer, msg *sarama.ConsumerMessage, failures int) error {
	const maxAttempts = 3
	var err error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		err = processMessage(msg, attempt, failures)
		if err == nil {
			fmt.Printf("第 %d 次处理成功\n", attempt)
			return nil
		}
		fmt.Printf("第 %d 次失败：%v\n", attempt, err)
		if attempt < maxAttempts {
			time.Sleep(200 * time.Millisecond << (attempt - 1))
		}
	}
	// 用原始位置标识失败消息，保留原文和失败原因，方便后续排查。
	const deadLetterTopic = "go-08-dlq"
	source := fmt.Sprintf("%s/%d/%d", msg.Topic, msg.Partition, msg.Offset)
	_, offset, sendErr := producer.SendMessage(&sarama.ProducerMessage{
		Topic: deadLetterTopic, Key: sarama.StringEncoder(source), Value: sarama.ByteEncoder(msg.Value),
		Headers: []sarama.RecordHeader{{Key: []byte("error"), Value: []byte(err.Error())}},
	})
	if sendErr != nil {
		return fmt.Errorf("写入死信主题: %w", sendErr)
	}
	fmt.Printf("已转入死信主题 %s offset=%d 来源=%s\n", deadLetterTopic, offset, source)
	return nil
}

func processMessage(msg *sarama.ConsumerMessage, attempt, failures int) error {
	if attempt <= failures {
		return fmt.Errorf("模拟服务暂时不可用")
	}
	fmt.Printf("执行任务：%s\n", msg.Value)
	return nil
}
