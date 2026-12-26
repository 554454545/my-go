# HelloService · 一次 gRPC 调用

在同一台机器上打开两个终端，都进入本目录（cpu 上为 ~/workspace/grpc_study）。已提交生成的 Go 文件，直接使用 Go 1.27.4 运行即可。

1. 在第一个终端运行 `go run ./server`，等它显示监听地址 127.0.0.1:8080。
2. 在第二个终端运行 `go run ./client`，客户端发送一次请求，打印响应后退出。
3. 回到第一个终端按 Ctrl+C 停止服务。

| 观察位置 | 预期输出（省略时间） |
| --- | --- |
| 服务端 | 收到请求：name=枫枫 message=ok |
| 客户端 | 收到响应：name=你好 message=ok |

从 [客户端](client/main.go) 的 client.SayHello(ctx, req) 开始读，再到 [服务端](server/main.go) 看 SayHello 如何构造响应。当前回复固定为“你好”和“ok”。试着修改请求里的名字，观察两个终端各有什么变化。

[hello.proto](grpc_proto/hello.proto) 定义方法和消息。修改协议后，在本目录用已安装的 protoc 和两个 Go 插件重新生成代码。

```bash
protoc --go_out=. --go_opt=module=grpc_study --go-grpc_out=. --go-grpc_opt=module=grpc_study grpc_proto/hello.proto
```
