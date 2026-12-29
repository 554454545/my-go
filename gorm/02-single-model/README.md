# P5 · 单表模型与表结构迁移

在本目录执行 go run .，沿用 ../.env 中的 GORM_DSN。环境变量优先，连接串只保存在本地。

先看 main.go 的 UserModel 和 AutoMigrate，再看 global/db.go 的连接代码。
运行后刷新 gorm_learning 的表列表，执行 SHOW CREATE TABLE user_models; 检查主键、姓名唯一约束和年龄默认值。这里只迁移结构，不插入数据。
