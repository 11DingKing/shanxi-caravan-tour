# Shanxi Caravan Tour Operations

山西旅游公路房车游运营服务：管理路线、营地、车辆、车队、游客预订、入营核验、支付、审计和后台通知。系统使用 SQLite 关系数据库，所有跨实体写入通过事务完成，worker 负责过期预订和通知重试。

运行：`go run ./cmd/server`，默认监听 `:8080`。健康检查为 `/healthz`，就绪检查为 `/readyz`。数据库迁移在启动时自动执行。
