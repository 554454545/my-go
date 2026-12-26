package main

import (
	"context"
	"log"
	"net"

	"google.golang.org/grpc"
	"grpc_study/grpc_proto/hello_grpc"
)

// 嵌入生成的默认实现，自己实现课程中的 SayHello 方法。
type HelloServer struct {
	hello_grpc.UnimplementedHelloServiceServer
}

func (HelloServer) SayHello(ctx context.Context, req *hello_grpc.HelloRequest) (*hello_grpc.HelloResponse, error) {
	log.Printf("收到请求：name=%s message=%s", req.Name, req.Message)
	return &hello_grpc.HelloResponse{
		Name:    "你好",
		Message: "ok",
	}, nil
}

func main() {
	// 只接受本机客户端连接。
	listener, err := net.Listen("tcp", "127.0.0.1:8080")
	if err != nil {
		log.Fatal(err)
	}

	// 将 proto 声明的服务与上面的 Go 实现关联起来。
	server := grpc.NewServer()
	hello_grpc.RegisterHelloServiceServer(server, &HelloServer{})

	log.Println("监听地址", listener.Addr())
	if err := server.Serve(listener); err != nil {
		log.Fatal(err)
	}
}
