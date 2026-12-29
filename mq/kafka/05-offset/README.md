# 消费进度与回放

```bash
cd ~/workspace/my-go/mq/kafka/05-offset
go run . -seed
go run .
go run . -replay
go run .
go run .
go run .
```

首次练习依次看到创建、全量回放、支付、发货、没有新消息。普通模式读一条并提交下一条的位置。回放不修改进度。这里手动管理单分区进度，同一组只运行一个程序。

[返回目录与环境说明](../README.md)
