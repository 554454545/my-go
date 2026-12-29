# 业务重试与死信

```bash
cd ~/workspace/my-go/mq/kafka/08-retry
go run . -failures 0
go run . -failures 2
go run . -failures 3
```

依次模拟直接成功、重试两次成功、三次失败转入 go-08-dlq。两次等待分别为 200 和 400 毫秒。死信保留原文，用来源主题、分区和 offset 作为 Key。仅演示进程内重试，未实现重启续试和业务去重。

[返回目录与环境说明](../README.md)
