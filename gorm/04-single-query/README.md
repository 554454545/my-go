# P7 · 单表查询

本目录执行 go run .。打开 main.go 学习Find、Take、First、Last。record not found 是预期的未命中演示。

setup.go 从 ../.env 读取连接，并根据第五节的 user_models 创建临时表，退出后自动释放。

模型定义见 model/user.go，main.go 通过 model.UserModel 使用。
