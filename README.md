# AI Gateway Hub — Backend

企业级 AI 模型网关管理平台后端服务，提供统一的 AI 模型代理、认证授权、成本统计、实时监控等能力。

## 技术栈

| 类别 | 技术 |
|------|------|
| 语言 | Go 1.26 |
| Web 框架 | Gin |
| 数据库 | SQLite（可通过配置扩展为 PostgreSQL/MySQL） |
| ORM | sqlx |
| 鉴权 | JWT + API Key 双重认证 |
| 实时推送 | WebSocket（Gorilla WebSocket） |
| 配置 | Viper（YAML） |
| 密码加密 | bcrypt |

## 功能模块

| 模块 | 说明 |
|------|------|
| 认证授权 | 注册/登录、JWT Token、RBAC 角色（admin/manager/developer/viewer） |
| AI 模型代理 | 统一代理 `/v1/*` 请求到后端 AI 提供商，支持 API Key 认证 |
| Dashboard | 网关概览：QPS、延迟 P99、Token 消耗、错误率、提供商健康 |
| 提供商管理 | 多提供商配置，在线状态切换 |
| 模型管理 | 模型定义管理，支持列表筛选与详情查询 |
| 成本中心 | Token 消耗统计，按模型/部门维度分摊成本 |
| 预算管理 | 部门级预算设置与使用率告警 |
| API Key | 创建/轮换/吊销，支持前缀匹配 `sk-agh` |
| 路由策略 | 模型路由规则 CRUD，支持权重轮询与故障转移 |
| 审计日志 | 操作记录与 CSV 导出 |
| 组织管理 | 成员邀请、角色变更、状态管理 |
| 实时指标 | WebSocket 推送实时 QPS/延迟/错误率 |
| 系统设置 | 平台配置管理 |

## 项目结构

```
ai-gateway-hub-backend/
├── cmd/server/           # 应用入口
├── configs/              # YAML 配置文件
├── internal/
│   ├── config/           # 配置加载（Viper）
│   ├── database/         # 数据库连接、迁移、种子数据
│   ├── handler/          # HTTP 处理器（14 个）
│   ├── middleware/       # 中间件：JWT、CORS、RBAC、RateLimit
│   ├── model/            # 数据模型
│   ├── pkg/              # 工具包：加密、错误、日志、响应、分词
│   ├── repository/       # 数据访问层
│   ├── router/           # 路由注册
│   └── service/          # 业务逻辑层
├── migrations/           # 数据库迁移脚本
├── seed/                 # 种子数据
├── test/                 # 测试固件与集成测试
├── Makefile
└── go.mod
```

## 快速开始

```bash
# 下载依赖
go mod tidy

# 开发模式启动（默认 http://localhost:8080）
make dev

# 编译
make build

# 编译并运行
make run

# 运行测试
make test

# 代码检查
make lint

# 清理构建产物和数据
make clean
```

## 配置

编辑 `configs/config.yaml`：

```yaml
server:
  port: 8080              # 服务端口
  corsAllowOrigin: "*"

database:
  driver: sqlite          # 数据库驱动
  dsn: ./data/gateway.db  # 数据源

auth:
  jwtSecret: "your-secret-change-in-production"
  jwtExpiration: 24h
  apiKeyPrefix: "sk-agh"

proxy:
  defaultTimeout: 120s
  maxRetries: 2
  maxBodySize: 10485760   # 10MB
```

## API 路由总览

| 路径 | 方法 | 认证 | 说明 |
|------|------|------|------|
| `/health` | GET | - | 健康检查 |
| `/api/auth/register` | POST | - | 注册 |
| `/api/auth/login` | POST | - | 登录 |
| `/api/auth/me` | GET | JWT | 当前用户 |
| `/api/dashboard/*` | GET | JWT | 仪表盘数据 |
| `/api/providers/*` | CRUD | JWT+RBAC | 提供商管理 |
| `/api/models/*` | GET | JWT | 模型管理 |
| `/api/cost/*` | GET | JWT | 成本分析 |
| `/api/api-keys/*` | CRUD | JWT+RBAC | API Key 管理 |
| `/api/org/*` | CRUD | JWT+RBAC | 组织管理 |
| `/api/audit/*` | GET | JWT | 审计日志 |
| `/api/routing/*` | CRUD | JWT+RBAC | 路由策略 |
| `/api/settings` | GET/PUT | JWT+RBAC | 系统设置 |
| `/v1/*` | ANY | API Key | AI 模型代理 |
| `/ws/metrics` | WS | Token | 实时指标推送 |

## 环境要求

- Go >= 1.26
- SQLite 3
