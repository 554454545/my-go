# P8 · 单表更新

本目录执行 go run .。打开 main.go 学习Save、Update、UpdateColumn、Updates 和表达式，观察年龄 25 → 0 → 1。

setup.go 从 ../.env 读取连接，并根据第五节的 user_models 创建临时表，退出后自动释放。

模型定义见 model/user.go，main.go 通过 model.UserModel 使用。
