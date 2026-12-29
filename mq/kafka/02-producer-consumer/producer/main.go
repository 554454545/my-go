package main

import (
	"flag"
	"fmt"
	"log"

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
	message := flag.String("message", "你好，Kafka！", "要发送的内容")
	flag.Parse()
	producer, err := sarama.NewSyncProducer(brokers, nil)
	if err != nil {
		return err
	}
	defer producer.Close()
	msg := &sarama.ProducerMessage{Topic: topic, Value: sarama.StringEncoder(*message)}
	partition, offset, err := producer.SendMessage(msg)
	if err != nil {
		return err
	}
	fmt.Printf("发送成功 partition=%d offset=%d 内容=%s\n", partition, offset, *message)
	return nil
}
