# AirGate Market

AirGate Market 是 AirGate 的独立资源商城，用于销售账号、卡密、兑换码等可自动交付的数字库存。

- 用户身份通过 AirGate Core OAuth 统一登录
- 平台余额由 Core 统一查询、扣款和退款
- 商品、库存、订单及交付由 Market 独立管理
- 库存内容和 Core access token 使用 AES-256-GCM 加密落库
- 下单采用「预占库存 → Core 幂等扣款 → 自动交付 → 失败补偿退款」流程

## 架构边界

```text
浏览器 ── OAuth ──▶ AirGate Core（身份、充值、余额总账）
  │                         ▲
  └────▶ AirGate Market ────┘
          商品 / 库存 / 订单    /oauth/wallet/*
```

Market 不直连 Core 数据库，也不保存可写余额副本。

## 本地启动

### 1. 在 Core 注册 OAuth 应用

进入 Core 管理后台的“应用接入”，创建应用：

| 字段 | 本地示例 |
|---|---|
| 名称 | `资源商城` |
| Redirect URI | `http://localhost:9520/api/v1/auth/callback` |
| 第一方应用 | 开启 |
| 导航展示 | 开启 |
| Launch URL | `http://localhost:9520` |

保存创建时返回的 `client_id` 和只展示一次的 `client_secret`。

### 2. 配置并启动

```bash
cp deploy/.env.example deploy/.env
# 编辑 deploy/.env，填写 OAuth 凭证并生成 ENCRYPTION_KEY
cd deploy
docker compose --env-file .env up -d --build
```

访问 `http://localhost:9520`。

### 3. 源码开发

需要 PostgreSQL 17 和正在运行的 AirGate Core：

```bash
cp backend/config.yaml.example backend/config.yaml
# 编辑 backend/config.yaml，填写数据库、OAuth 凭证和 encryption_key。
# 源码开发的 OAuth 回调地址使用 http://localhost:5174/api/v1/auth/callback。
# core.url 填 Core API（默认 9517），core.authorize_url 填 Core 网页（默认 3000）。

make install
make dev
```

前端开发地址为 `http://localhost:5174`，后端为 `http://localhost:9520`。

## 功能

### 用户端

- Core OAuth 单点登录
- 平台余额展示
- 从余额区域跳转到 AirGate Core 充值页面
- 商品和实时库存浏览
- 平台余额购买
- 自动发货
- 历史订单和交付内容查看、复制

### 管理端

- 商品创建、编辑、封面图片上传和上下架
- 管理员查看、筛选、复制和维护加密库存明细，可删除可售库存或手工标记出货
- 按行批量导入库存
- 库存实时统计
- 最近订单查询

Market 管理员身份直接继承 Core 用户的 `admin` 角色。

## 配置

配置优先级为：环境变量 > `backend/config.yaml` > 默认值。源码开发默认读取
`backend/config.yaml`；该文件已被 Git 忽略，不得提交真实密钥。Docker Compose
继续使用环境变量，无需挂载 YAML。

可通过 `CONFIG_PATH` 指定其他配置文件路径。对应环境变量如下：

| 变量 | 说明 |
|---|---|
| `DATABASE_URL` | Market 独立 PostgreSQL 连接串 |
| `CORE_URL` | AirGate Core 服务端地址 |
| `CORE_AUTHORIZE_URL` | 浏览器打开的 Core OAuth 页面地址，必须与用户登录 Core 网页的 Origin 一致；省略时使用 `CORE_URL` |
| `OAUTH_CLIENT_ID` | Core 创建的 OAuth client_id |
| `OAUTH_CLIENT_SECRET` | Core 创建的 OAuth client_secret |
| `OAUTH_REDIRECT_URL` | 必须与 Core 白名单精确一致 |
| `ENCRYPTION_KEY` | 64 位 hex，对应 32 字节 AES 密钥 |
| `SESSION_COOKIE_SECURE` | HTTPS 生产环境设为 `true` |
| `ALLOWED_ORIGIN` | 浏览器允许的商城来源地址 |
| `PRODUCT_IMAGE_DIR` | 商品封面图片持久化目录，默认 `data/product-images` |

## 自检

```bash
make ci
make docker-build
```
