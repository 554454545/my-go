# 01-quickstart

对应课程第 4 节（GORM 引入与小试牛刀）：使用 `gorm.io/gorm` + `gorm.io/driver/mysql` 连接 MySQL，并将 `users` 表记录映射到 `User` 结构体切片。

## 运行方式

```bash
export GORM_DSN="****:****@tcp(127.0.0.1:3306)/****?charset=utf8mb4&parseTime=True&loc=Local"
go run .
```
