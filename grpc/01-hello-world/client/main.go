package main

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"grpc_study/grpc_proto/hello_grpc"
)

func main() {
	addr := "127.0.0.1:8080"

	// 本机练习使用明文连接。
	conn, _ := grpc.NewClient(
		addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	defer conn.Close()

	// 使用生成的客户端，构造 hello.proto 中定义的请求。
	client := hello_grpc.NewHelloServiceClient(conn)
	req := &hello_grpc.HelloRequest{
		Name:    "枫枫",
		Message: "ok",
	}

	// 调用服务端的 SayHello，最多等待 5 秒。
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, _ := client.SayHello(ctx, req)
	fmt.Printf("收到响应：name=%s message=%s\n", resp.GetName(), resp.GetMessage())
}
