# P6 · 单表插入

本目录执行 go run .。打开 main.go 学习单条与批量 Create、默认值、BeforeCreate。

setup.go 从 ../.env 读取连接，并根据第五节的 user_models 创建临时表，退出后自动释放。

模型和对应的钩子放在 model/user.go，main.go 里通过 model.UserModel 使用。
