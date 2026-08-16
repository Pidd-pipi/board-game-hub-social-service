# BoardGame Hub 桌游吧社交平台后端

桌游吧门店运营平台的后端 API，提供桌游主数据、包间预约、会员余额与积分、约局组队、战绩排行与活动等能力。

## 技术栈
- Go 1.22
- Gin + MongoDB
- JWT + RBAC

## 标准命令
```bash
go build ./...        # 编译
go test ./...         # 运行测试
go run ./cmd/server   # 启动 HTTP 服务
```

## 环境变量
| 变量 | 说明 | 默认值 |
| --- | --- | --- |
| MONGODB_URI | MongoDB 连接串 | mongodb://localhost:27017 |
| DB_NAME | 数据库名 | boardgame_hub |
| JWT_SECRET | JWT 签名密钥 | change_me_to_a_long_random_string |
| APP_CORS_ORIGINS | 允许跨域来源 | http://localhost:28504 |
