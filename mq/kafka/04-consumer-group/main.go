package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"

	"github.com/IBM/sarama"
)

const (
	host  = "127.0.0.1"
	port  = 9092
	topic = "go-04-group"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
func run() error {
	brokers := []string{fmt.Sprintf("%s:%d", host, port)}
	groupID := flag.String("group", "go-04-workers", "消费组名称")
	flag.Parse()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	config := sarama.NewConfig()
	config.Consumer.Offsets.Initial = sarama.OffsetOldest
	group, err := sarama.NewConsumerGroup(brokers, *groupID, config)
	if err != nil {
		return err
	}
	defer group.Close()
	// 成员加入或退出会触发重平衡，需要重新进入 Consume。
	for ctx.Err() == nil {
		if err := group.Consume(ctx, []string{topic}, consumerGroupHandler{}); err != nil && ctx.Err() == nil {
			return err
		}
	}
	return nil
}

type consumerGroupHandler struct{}

func (consumerGroupHandler) Setup(session sarama.ConsumerGroupSession) error {
	fmt.Printf("成员=%s 分配=%v\n", session.MemberID(), session.Claims()[topic])
	return nil
}
func (consumerGroupHandler) Cleanup(sarama.ConsumerGroupSession) error { return nil }
func (consumerGroupHandler) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	// Sarama 为分区并发调用 ConsumeClaim。处理完成后标记进度。
	for msg := range claim.Messages() {
		fmt.Printf("partition=%d offset=%d 内容=%s\n", msg.Partition, msg.Offset, msg.Value)
		session.MarkMessage(msg, "")
	}
	return nil
}
