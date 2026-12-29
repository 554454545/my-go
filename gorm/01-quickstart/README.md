# 01-quickstart

对应课程第 4 节（GORM 引入与小试牛刀）：使用 `gorm.io/gorm` + `gorm.io/driver/mysql` 连接 MySQL，并将 `users` 表记录映射到 `User` 结构体切片。

## 运行方式

在 gorm/.env 中设置 GORM_DSN，或直接设置同名环境变量。已有环境变量优先。

```bash
go run .
```
