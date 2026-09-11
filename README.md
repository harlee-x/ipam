# IPAM - IP 地址管理系统

基于 Go + [Gin](https://github.com/gin-gonic/gin) 框架构建的轻量级 IP 地址管理系统，支持子网管理、IP 分配审批、存活扫描、RBAC 权限控制、API 密钥对接以及操作审计。

## 目录

- [功能特性](#功能特性)
- [系统要求](#系统要求)
- [快速开始](#快速开始)
- [构建与部署](#构建与部署)
- [配置说明](#配置说明)
- [API 接口](#api-接口)
- [数据库结构](#数据库结构)
- [状态与角色说明](#状态与角色说明)
- [API 密钥使用](#api-密钥使用)
- [项目结构](#项目结构)
- [许可证](#许可证)

## 功能特性

1. **子网管理**
   - 使用 CIDR 表示法添加子网
   - 子网可启用/禁用（默认禁用）
   - 创建子网时自动生成全部可用 IP 地址

2. **IP 分配**
   - 用户申请 IP 并说明用途，管理员审批
   - 已批准的 IP 不可重复分配

3. **IP 扫描**
   - 扫描子网探测被占用 IP 并标记，需人工干预
   - 支持 IP 手动锁定/解锁

4. **用户与角色管理**
   - 用户创建、删除与角色分配
   - 基于 RBAC 的权限控制（`role_admin` / `role_management` / `role_user`）
   - 自定义角色，系统角色受保护不可删除
   - 可选对接 Keycloak 统一身份认证

5. **API 密钥管理**
   - 为外部系统提供 AK/SK 认证
   - 可设置有效期，支持状态管理与删除

6. **审计日志**
   - 记录系统关键操作，支持按用户查询

## 系统要求

- Go 1.25 或更高版本
- PostgreSQL 12 或更高版本

## 快速开始

```bash
# 1. 克隆仓库
git clone <repository-url>
cd ipam

# 2. 安装依赖
go mod download

# 3. 配置数据库与服务器（编辑 config.yaml）

# 4. 创建数据库
psql -c "CREATE DATABASE ipam;"

# 5. 启动服务
go run .
```

服务默认监听 **8089** 端口。

## 构建与部署

项目提供了 `Makefile`，支持多平台交叉编译与容器镜像构建。

### 常用命令

| 命令 | 说明 |
|------|------|
| `make help` | 查看所有可用目标 |
| `make deps` | 下载并整理依赖 |
| `make build` | 编译当前平台 |
| `make build-linux` / `build-linux-arm64` | 编译 Linux amd64 / arm64 |
| `make build-darwin` / `build-darwin-arm64` | 编译 macOS amd64 / arm64 |
| `make build-windows` | 编译 Windows amd64 |
| `make build-all` | 编译全部支持平台 |
| `make test` | 运行测试 |
| `make test-coverage` | 生成测试覆盖率报告 |
| `make clean` | 清理构建产物 |
| `make fmt` | 格式化代码 |
| `make vet` | 运行 `go vet` |
| `make lint` | 运行 `golangci-lint` |

### Docker

```bash
# 构建镜像
make docker-build            # 或 docker build -t ipam:latest .

# 构建多平台镜像
make docker-build-multi      # 或 docker buildx build --platform linux/amd64,linux/arm64 -t ipam:latest .

# 推送镜像到仓库
make docker-push

# 运行容器（使用 config.env 提供环境变量，见下方配置说明）
make docker-run
```

手动运行容器示例：

```bash
docker run -p 8089:8089 \
  --env-file config.env \
  ipam:latest
```

### Docker Compose

创建 `docker-compose.yml`：

```yaml
version: '3.8'

services:
  ipam:
    build: .
    ports:
      - "8089:8089"
    environment:
      - DB_HOST=postgres
      - DB_PORT=5432
      - DB_USER=ipam
      - DB_PASSWORD=ipam_password
      - DB_NAME=ipam
    depends_on:
      - postgres

  postgres:
    image: postgres:15-alpine
    environment:
      - POSTGRES_DB=ipam
      - POSTGRES_USER=ipam
      - POSTGRES_PASSWORD=ipam_password
    volumes:
      - postgres_data:/var/lib/postgresql/data
    ports:
      - "5432:5432"

volumes:
  postgres_data:
```

启动：`docker-compose up -d`

## 配置说明

系统支持 `config.yaml` 或环境变量配置，**环境变量优先级最高**。

### 配置文件

```yaml
database:
  host: localhost
  port: 5432
  user: postgres
  password: your_password
  name: ipam

server:
  port: 8089
  debug: true
  concurrency: 20        # IP 扫描并发数
  token_expire: 1440     # Token 过期时间（分钟）
  jwt_secret: your-secret-key

keycloak:
  enabled: false
  base_url: https://sso.example.com/
  realm: your-realm
  client_id: your-client-id
  client_secret: your-client-secret
  redirect_uri: http://localhost:8089/callback
```

> 注意：`config.yaml` 可能含敏感信息（数据库密码、Keycloak 密钥等），请勿提交到仓库。Docker 部署建议使用 `.env` 文件配合 `--env-file` 注入配置。

### 环境变量

#### 数据库

| 环境变量 | 说明 | 默认值 |
|----------|------|--------|
| `IPAM_DB_HOST` | 数据库主机 | localhost |
| `IPAM_DB_PORT` | 数据库端口 | 5432 |
| `IPAM_DB_USER` | 数据库用户名 | postgres |
| `IPAM_DB_PASSWORD` | 数据库密码 | - |
| `IPAM_DB_NAME` | 数据库名称 | ipam |

#### 服务器

| 环境变量 | 说明 | 默认值 |
|----------|------|--------|
| `IPAM_SERVER_PORT` | 服务监听端口 | 8089 |
| `IPAM_SERVER_DEBUG` | 调试模式（true/false/1/0/yes/on） | false |
| `IPAM_SERVER_CONCURRENCY` | IP 扫描并发数 | 20 |
| `IPAM_SERVER_TOKEN_EXPIRE` | Token 过期时间（分钟） | 1440 |
| `IPAM_JWT_SECRET` | JWT 签名密钥 | - |

#### Keycloak

| 环境变量 | 说明 | 默认值 |
|----------|------|--------|
| `IPAM_KEYCLOAK_ENABLED` | 启用 Keycloak 认证（true/false/1/0） | false |
| `IPAM_KEYCLOAK_BASE_URL` | Keycloak 服务器地址 | - |
| `IPAM_KEYCLOAK_REALM` | Realm 名称 | - |
| `IPAM_KEYCLOAK_CLIENT_ID` | 客户端 ID | - |
| `IPAM_KEYCLOAK_CLIENT_SECRET` | 客户端密钥 | - |
| `IPAM_KEYCLOAK_REDIRECT_URI` | 回调地址 | - |

### 使用示例

```bash
export IPAM_DB_HOST=192.168.1.100
export IPAM_DB_PORT=5432
export IPAM_DB_PASSWORD=secret123
export IPAM_SERVER_PORT=8089
export IPAM_SERVER_DEBUG=true

./ipam
```

## API 接口

### 认证方式

**1. JWT Token**：登录后获取，请求头携带 `Authorization: Bearer <token>`

**2. API 密钥（AK/SK）**：适用于外部系统对接，请求头携带
```
X-Access-Key: ak_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
X-Secret-Key: sk_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
```

### 子网管理

- `POST /api/subnets` - 创建子网
  ```json
  { "cidr": "192.168.1.0/24", "name": "办公网络", "description": "主办公网络", "enabled": false }
  ```
- `GET /api/subnets` - 获取所有子网
- `GET /api/subnets/:id` - 获取子网详情
- `PUT /api/subnets/:id/enabled` - 启用/禁用
  ```json
  { "enabled": true }
  ```
- `DELETE /api/subnets/:id` - 删除子网

### IP 地址管理

- `GET /api/subnets/:subnet_id/ips/available` - 可用 IP 列表
- `GET /api/subnets/:subnet_id/ips` - 子网全部 IP
- `POST /api/subnets/:subnet_id/ips/scan` - 扫描占用 IP
- `PUT /api/ips/:ip_id/lock` - 锁定 IP
- `PUT /api/ips/:ip_id/unlock` - 解锁 IP

### IP 申请管理

- `POST /api/requests` - 创建申请
  ```json
  { "username": "zhangsan", "ip_address": "192.168.1.10", "description": "项目 X 的 Web 服务器" }
  ```
- `GET /api/requests/pending` - 待审批申请
- `GET /api/requests` - 全部申请
- `PUT /api/requests/:id/approve` - 批准
  ```json
  { "reviewer": "admin", "comment": "已批准用于 Web 服务器" }
  ```
- `PUT /api/requests/:id/reject` - 拒绝
  ```json
  { "reviewer": "admin", "comment": "理由不充分" }
  ```

### 用户管理

- `POST /api/users` - 创建用户
  ```json
  { "username": "zhangsan", "email": "zhangsan@example.com", "preferred_name": "张三", "password": "password123", "roles": ["role_user"] }
  ```
- `GET /api/users` / `GET /api/users/:id`
- `PUT /api/users/:id/role` - 更新角色
  ```json
  { "roles": ["role_management"] }
  ```
- `DELETE /api/users/:id`

### 角色管理

- `GET /api/roles` / `GET /api/roles/:id`
- `POST /api/roles` - 创建角色
  ```json
  { "name": "custom_role", "description": "自定义角色" }
  ```
- `PUT /api/roles/:id` - 更新角色
  ```json
  { "name": "custom_role", "description": "更新后的描述" }
  ```
- `DELETE /api/roles/:id` - 删除（系统角色不可删）

### API 密钥管理

- `GET /api/api-keys` / `GET /api/api-keys/:id`
- `POST /api/api-keys` - 创建密钥
  ```json
  { "name": "外部系统集成", "expires_in_days": 365 }
  ```
  `expires_in_days` 留空表示永久有效。Secret Key 仅显示一次，请妥善保存。
- `DELETE /api/api-keys/:id`

### 审计日志

- `GET /api/audit`

## 数据库结构

### subnets
`id`、`cidr`（唯一）、`name`、`description`、`enabled`（默认 false）、`created_at`、`updated_at`

### ip_addresses
`id`、`subnet_id`、`ip`、`status`（available/used/allocated/occupied/manual_locked）、`request_id`、`last_scanned_at`、`created_at`、`updated_at`

### ip_requests
`id`、`username`、`ip_address`、`description`、`status`（pending/approved/rejected）、`reviewed_by`、`reviewed_at`、`review_comment`、`created_at`、`updated_at`

### users
`id`、`username`（唯一）、`email`、`preferred_name`、`password_hash`、`is_active`、`keycloak_id`、`created_at`、`updated_at`

### roles
`id`、`name`（唯一）、`description`、`type`（system/custom）、`created_at`、`updated_at`

### user_roles
`user_id`、`role_id`

### api_keys
`id`、`user_id`、`access_key`（唯一）、`secret_key`、`name`、`is_active`、`expires_at`、`created_at`、`updated_at`

### audit_logs
`id`、`user_id`、`action`、`resource`、`resource_id`、`ip_address`、`details`、`created_at`

## 状态与角色说明

### IP 状态
- `available` - 可用，可分配、可锁定、可经扫描变更
- `used` - 已使用，已被某台设备占用（扫描时可达）但未绑定申请，可再次分配
- `allocated` - 已分配，绑定到已批准的申请，可被回收或释放
- `occupied` - 被探测占用但无有效申请（历史/兜底状态）
- `manual_locked` - 管理员手动锁定，仅可解锁

### 申请状态
- `pending` - 等待审批
- `approved` - 已批准，IP 已分配
- `rejected` - 已拒绝

### 角色
- `role_admin` - 管理员，拥有全部权限
- `role_management` - 管理角色，可管理子网、IP 并审批申请
- `role_user` - 普通用户，可申请 IP 与查看信息

## API 密钥使用

### 创建
登录系统后进入「API 密钥」页面 → 点击「创建密钥」→ 填写名称与有效期（可选）→ 保存并妥善备份 Secret Key（仅显示一次）。

### 调用示例
```bash
curl -X GET http://localhost:8089/api/subnets \
  -H "X-Access-Key: ak_fb8ac3536f38fc9f43f8cb2e761a57a4" \
  -H "X-Secret-Key: sk_aa5101a93d5ce5b3e7389b4555ddb98de52b2b464bbd2e4421f22ffc1cf5d5b6"
```

### 注意事项
- Secret Key 仅创建时显示一次
- 密钥权限等同于创建者
- 过期密钥自动失效
- 仅 `role_admin` 与 `role_management` 可创建/删除密钥

## 项目结构

```
ipam/
├── config/        # 配置管理
├── database/      # 数据库连接
├── handlers/      # HTTP 请求处理器
├── middleware/    # 中间件（认证、RBAC）
├── models/        # 数据库模型
├── routes/        # API 路由
├── services/      # 业务逻辑
├── static/        # 静态文件（前端）
├── utils/         # 工具函数
├── main.go        # 应用入口
└── README.md
```

## IP 状态机

IP 状态的合法转换由集中的状态机定义（`models/ip_address.go` 中的 `ipStatusTransitions` 与 `CanTransition`），所有业务操作都会经过该校验，避免出现不一致的状态跳转。

### 转换规则

| 当前状态 | 可转换为 | 触发操作 |
|----------|----------|----------|
| `available`（可用） | `allocated` / `manual_locked` / `used` / `occupied` | 分配 / 锁定 / 扫描 |
| `used`（已使用） | `available` / `allocated` / `occupied` | 扫描 / 分配 |
| `allocated`（已分配） | `available` / `used` / `manual_locked` / `occupied` | 回收 / 释放 / 锁定 |
| `manual_locked`（手动锁定） | `available` | 解锁 |
| `occupied`（已占用） | `available` / `used` | 扫描 / 分配 |

### 关键流转说明

- **分配（allocate）**：仅 `available` / `used` 可转为 `allocated`，其余状态拒绝分配。
- **锁定 / 解锁（lock / unlock）**：仅 `available` 可锁定；仅 `manual_locked` 可解锁。
- **回收（reclaim）**：仅 `allocated` 且探测不可达（未 ping 通）时可回收为 `available`。
- **释放（release）**：释放已分配的 IP，按连通性归位 —— 可达归为 `used`，不可达归为 `available`。
- **扫描（scan）**：对 `allocated` / `manual_locked` / `occupied` 之外的 IP 做存活探测，可达标记为 `used`，不可达标记为 `available`。
- **强制变更（update_status）**：管理员通过 `ip:update_status` 权限可直接设置任意合法状态，作为兜底手段仅校验目标状态枚举合法，不强制经过上述转换矩阵。


## 许可证

MIT License
