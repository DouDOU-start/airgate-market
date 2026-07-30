# AirGate Market 开发约定

AirGate Market 是独立部署的资源商城，通过 OAuth 与 AirGate Core 共享用户身份，
通过 Core 钱包 API 查询、扣减和退还平台余额。

## 边界

- Market 负责商品、库存、订单、自动发货和商城管理页面。
- Core 负责用户、登录、充值、余额和余额总账。
- Market 禁止直连 Core 数据库，所有集成只经过公开 HTTP API。
- Market 数据库不保存可写余额副本。

## 安全

- 库存交付内容必须使用 AES-256-GCM 加密后落库。
- OAuth access token 必须加密后落库，浏览器只持有随机会话 cookie。
- 密钥、令牌和库存明文禁止写日志。
- 扣款、退款必须携带稳定的外部订单号并支持幂等。

## 技术栈

- 后端：Go 1.25、Gin、PostgreSQL
- 前端：React 19、Vite、TypeScript
- 金额：内部统一使用 `int64`，1 平台余额 = 100,000,000 units

## 提交前

```bash
make ci
```

