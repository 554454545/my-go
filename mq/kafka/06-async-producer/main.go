package main

import (
	"fmt"
	"log"

	"github.com/IBM/sarama"
)

const (
	host  = "127.0.0.1"
	port  = 9092
	topic = "go-06-async"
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
	config.Producer.Return.Errors = true
	producer, err := sarama.NewAsyncProducer(brokers, config)
	if err != nil {
		return err
	}
	// 放入 Input 只代表排队。另一个协程同时处理成功和失败通知。
	const count = 10
	go func() {
		for i := 1; i <= count; i++ {
			producer.Input() <- &sarama.ProducerMessage{Topic: topic, Value: sarama.StringEncoder(fmt.Sprintf("事件-%d", i))}
		}
		producer.AsyncClose()
	}()
	successes, failures := producer.Successes(), producer.Errors()
	sent := 0
	var firstErr error
	// 通道关闭后设为 nil，继续读另一个通道直到全部结束。
	for successes != nil || failures != nil {
		select {
		case msg, ok := <-successes:
			if !ok {
				successes = nil
				continue
			}
			sent++
			fmt.Printf("已确认 partition=%d offset=%d 内容=%v\n", msg.Partition, msg.Offset, msg.Value)
		case err, ok := <-failures:
			if !ok {
				failures = nil
				continue
			}
			log.Println(err)
			if firstErr == nil {
				firstErr = err
			}
		}
	}
	fmt.Printf("成功=%d 总数=%d\n", sent, count)
	if firstErr != nil {
		return firstErr
	}
	if sent != count {
		return fmt.Errorf("未收到全部确认")
	}
	return nil
}
