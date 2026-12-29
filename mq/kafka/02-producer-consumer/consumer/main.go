package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"

	"github.com/IBM/sarama"
)

const (
	host  = "127.0.0.1"
	port  = 9092
	topic = "go-02-events"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
func run() error {
	brokers := []string{fmt.Sprintf("%s:%d", host, port)}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	config := sarama.NewConfig()
	config.Consumer.Return.Errors = true
	consumer, err := sarama.NewConsumer(brokers, config)
	if err != nil {
		return err
	}
	defer consumer.Close()
	// 从最早保留的消息开始，每次重启都会重读历史。
	partitionConsumer, err := consumer.ConsumePartition(topic, 0, sarama.OffsetOldest)
	if err != nil {
		return err
	}
	defer partitionConsumer.Close()
	fmt.Println("等待消息，按 Ctrl+C 退出")
	for {
		select {
		case <-ctx.Done():
			return nil
		case msg, ok := <-partitionConsumer.Messages():
			if !ok {
				return nil
			}
			fmt.Printf("收到消息 offset=%d 内容=%s\n", msg.Offset, msg.Value)
		case err, ok := <-partitionConsumer.Errors():
			if !ok {
				return nil
			}
			return err
		}
	}
}
