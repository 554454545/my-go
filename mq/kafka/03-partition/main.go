package main

import (
	"fmt"
	"log"

	"github.com/IBM/sarama"
)

const (
	host  = "127.0.0.1"
	port  = 9092
	topic = "go-03-partition"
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
	// 轮流选择可用分区，观察每个分区独立的 offset。
	config.Producer.Partitioner = sarama.NewRoundRobinPartitioner
	producer, err := sarama.NewSyncProducer(brokers, config)
	if err != nil {
		return err
	}
	defer producer.Close()
	for i := 1; i <= 6; i++ {
		value := fmt.Sprintf("订单-%d", i)
		partition, offset, err := producer.SendMessage(&sarama.ProducerMessage{Topic: topic, Value: sarama.StringEncoder(value)})
		if err != nil {
			return err
		}
		fmt.Printf("partition=%d offset=%d 内容=%s\n", partition, offset, value)
	}
	return nil
}
