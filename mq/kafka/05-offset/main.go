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
	topic = "go-05-offset"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
func run() error {
	brokers := []string{fmt.Sprintf("%s:%d", host, port)}
	seed := flag.Bool("seed", false, "写入三条练习消息")
	replay := flag.Bool("replay", false, "从头重读，不改变消费组进度")
	groupID := flag.String("group", "go-05-reader", "消费组名称")
	flag.Parse()
	if *seed {
		return sendMessages(brokers)
	}
	client, err := sarama.NewClient(brokers, nil)
	if err != nil {
		return err
	}
	defer client.Close()
	const partition = 0
	manager, err := sarama.NewOffsetManagerFromClient(*groupID, client)
	if err != nil {
		return err
	}
	defer manager.Close()
	partitionManager, err := manager.ManagePartition(topic, partition)
	if err != nil {
		return err
	}
	defer partitionManager.Close()
	// 新组没有已提交位置，从当前最早保留的记录开始。
	offset, _ := partitionManager.NextOffset()
	oldest, err := client.GetOffset(topic, partition, sarama.OffsetOldest)
	if err != nil {
		return err
	}
	if *replay || offset < oldest {
		offset = oldest
	}
	end, err := client.GetOffset(topic, partition, sarama.OffsetNewest)
	if err != nil {
		return err
	}
	if offset >= end {
		fmt.Println("没有新消息")
		return nil
	}
	consumer, err := sarama.NewConsumerFromClient(client)
	if err != nil {
		return err
	}
	defer consumer.Close()
	partitionConsumer, err := consumer.ConsumePartition(topic, partition, offset)
	if err != nil {
		return err
	}
	defer partitionConsumer.Close()
	for {
		select {
		case msg, ok := <-partitionConsumer.Messages():
			if !ok {
				return fmt.Errorf("消息通道关闭")
			}
			fmt.Printf("读取 offset=%d 内容=%s\n", msg.Offset, msg.Value)
			if !*replay {
				// 提交下一次要读的位置。普通模式每次只读一条。
				partitionManager.MarkOffset(msg.Offset+1, "")
				manager.Commit()
				return nil
			}
			if msg.Offset+1 >= end {
				return nil
			}
		case <-time.After(10 * time.Second):
			return fmt.Errorf("等待消息超时")
		}
	}
}

func sendMessages(brokers []string) error {
	producer, err := sarama.NewSyncProducer(brokers, nil)
	if err != nil {
		return err
	}
	defer producer.Close()
	for _, value := range []string{"创建", "支付", "发货"} {
		_, offset, err := producer.SendMessage(&sarama.ProducerMessage{Topic: topic, Value: sarama.StringEncoder(value)})
		if err != nil {
			return err
		}
		fmt.Printf("写入 offset=%d 内容=%s\n", offset, value)
	}
	return nil
}
