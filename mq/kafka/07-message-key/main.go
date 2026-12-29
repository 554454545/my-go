package main

import (
	"fmt"
	"log"

	"github.com/IBM/sarama"
)

const (
	host  = "127.0.0.1"
	port  = 9092
	topic = "go-07-key"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
func run() error {
	brokers := []string{fmt.Sprintf("%s:%d", host, port)}
	config := sarama.NewConfig()
	config.Producer.Return.Successes = true
	// 分区数固定时，同一订单号稳定映射到同一个分区。
	config.Producer.Partitioner = sarama.NewHashPartitioner
	producer, err := sarama.NewSyncProducer(brokers, config)
	if err != nil {
		return err
	}
	defer producer.Close()
	for _, status := range []string{"创建", "支付", "发货"} {
		for _, orderID := range []string{"order-101", "order-102", "order-103"} {
			msg := &sarama.ProducerMessage{Topic: topic, Key: sarama.StringEncoder(orderID), Value: sarama.StringEncoder(status)}
			partition, offset, err := producer.SendMessage(msg)
			if err != nil {
				return err
			}
			fmt.Printf("key=%s partition=%d offset=%d 状态=%s\n", orderID, partition, offset, status)
		}
	}
	return nil
}
