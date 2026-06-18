# IPAM - IP地址管理系统

基于 Go 和 Gin 框架构建的简单 IP 地址管理系统。

## 功能特性

1. **子网管理**
   - 管理员可以使用 CIDR 表示法添加子网
   - 子网可以启用或禁用（默认：禁用）
   - 创建子网时系统自动生成所有可用 IP 地址

2. **IP 分配**
   - 用户可以申请 IP 地址并说明用途
   - 管理员可以批准或拒绝 IP 分配请求
   - 已批准的 IP 不能再次分配

3. **IP 扫描**
   - 管理员可以扫描子网以检测被占用的 IP
   - 被占用的 IP（没有有效申请）会被标记并需要手动干预
   - IP 地址的手动锁定/解锁功能

4. **用户管理**
   - 支持用户创建、删除和角色管理
   - 基于 RBAC 的权限控制
   - 支持管理员和管理角色

5. **角色管理**
   - 系统角色管理（role_admin、role_management、role_user）
   - 自定义角色创建和编辑
   - 系统角色保护机制

6. **API 密钥管理**
   - 为外部系统对接提供 AK/SK 认证
   - 支持设置密钥有效期
   - 密钥状态管理和删除功能

7. **审计日志**
   - 记录系统操作日志
   - 支持按用户查询审计记录

## 系统要求

- Go 1.25 或更高版本
- PostgreSQL 12 或更高版本

## 安装部署

1. 克隆仓库
```bash
git clone <repository-url>
cd ipam
```

2. 安装依赖
```bash
go mod download
```

3. 配置数据库
```bash
# 编辑 config.yaml 配置数据库连接信息
```

4. 创建 PostgreSQL 数据库
```sql
CREATE DATABASE ipam;
```

5. 运行应用
```bash
go run .
```

服务器默认在 8089 端口启动。

## 构建和部署

### 使用 Makefile 构建

项目提供了 Makefile 用于构建支持多种系统和 CPU 架构的应用。

#### 查看所有可用命令
```bash
make help
```

#### 安装依赖
```bash
make deps
```

#### 构建当前平台
```bash
make build
```

#### 构建特定平台
```bash
# Linux amd64
make build-linux

# Linux ARM64
make build-linux-arm64

# macOS (Darwin) amd64
make build-darwin

# macOS (Darwin) ARM64 (Apple Silicon)
make build-darwin-arm64

# Windows amd64
make build-windows
```

#### 构建所有支持的平台
```bash
make build-all
```

#### 运行测试
```bash
make test
```

#### 生成测试覆盖率报告
```bash
make test-coverage
```

#### 清理构建产物
```bash
make clean
```

### 使用 Docker 构建

项目提供了 Dockerfile 用于构建容器镜像。

#### 构建镜像
```bash
make docker-build
```

或直接使用 Docker 命令：
```bash
docker build -t ipam:latest .
```

#### 构建多平台镜像
```bash
make docker-build-multi
```

或直接使用 Docker 命令：
```bash
docker buildx build --platform linux/amd64,linux/arm64 -t ipam:latest .
```

#### 运行容器
```bash
make docker-run
```

或直接使用 Docker 命令：
```bash
docker run -p 8089:8089 \
  -v $(pwd)/config.yaml:/app/config.yaml \
  -e DB_HOST=your_db_host \
  -e DB_PORT=5432 \
  -e DB_USER=your_db_user \
  -e DB_PASSWORD=your_db_password \
  -e DB_NAME=ipam \
  ipam:latest
```

#### 使用 Docker Compose

创建 `docker-compose.yml` 文件：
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
    volumes:
      - ./config.yaml:/app/config.yaml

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

启动服务：
```bash
docker-compose up -d
```

## 配置说明

系统支持通过配置文件 `config.yaml` 或环境变量进行配置。环境变量优先级高于配置文件。

### 配置文件

创建 `config.yaml` 文件：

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
  concurrency: 20  # IP扫描并发数
  jwt_secret: your-secret-key  # JWT签名密钥

keycloak:
  enabled: false
  base_url: https://sso.example.com/
  realm: your-realm
  client_id: your-client-id
  client_secret: your-client-secret
  redirect_uri: http://localhost:8089/callback

```

### 环境变量

所有配置项都支持通过环境变量覆盖，环境变量优先级最高。

#### 数据库配置

| 环境变量 | 说明 | 默认值 |
|----------|------|--------|
| `IPAM_DB_HOST` | 数据库主机地址 | localhost |
| `IPAM_DB_PORT` | 数据库端口 | 5432 |
| `IPAM_DB_USER` | 数据库用户名 | postgres |
| `IPAM_DB_PASSWORD` | 数据库密码 | - |
| `IPAM_DB_NAME` | 数据库名称 | ipam |

#### 服务器配置

| 环境变量 | 说明 | 默认值 |
|----------|------|--------|
| `IPAM_SERVER_PORT` | 服务监听端口 | 8080 |
| `IPAM_SERVER_DEBUG` | 调试模式（true/false/1/0/yes/on） | false |
| `IPAM_SERVER_CONCURRENCY` | IP扫描并发数 | 20 |
| `IPAM_JWT_SECRET` | JWT签名密钥 | - |

#### Keycloak 配置

| 环境变量 | 说明 | 默认值 |
|----------|------|--------|
| `IPAM_KEYCLOAK_ENABLED` | 启用Keycloak认证（true/false/1/0） | false |
| `IPAM_KEYCLOAK_BASE_URL` | Keycloak服务器地址 | - |
| `IPAM_KEYCLOAK_REALM` | Realm名称 | - |
| `IPAM_KEYCLOAK_CLIENT_ID` | 客户端ID | - |
| `IPAM_KEYCLOAK_CLIENT_SECRET` | 客户端密钥 | - |
| `IPAM_KEYCLOAK_REDIRECT_URI` | 回调地址 | - |

### 使用示例

#### 使用环境变量启动

```bash
# 设置环境变量
export IPAM_DB_HOST=192.168.1.100
export IPAM_DB_PORT=5432
export IPAM_DB_PASSWORD=secret123
export IPAM_SERVER_PORT=8089
export IPAM_SERVER_DEBUG=true

# 启动服务
./ipam
```

#### Docker 中使用环境变量

```bash
docker run -p 8089:8089 \
  -e IPAM_DB_HOST=postgres \
  -e IPAM_DB_PORT=5432 \
  -e IPAM_DB_USER=ipam \
  -e IPAM_DB_PASSWORD=ipam_password \
  -e IPAM_DB_NAME=ipam \
  -e IPAM_SERVER_PORT=8089 \
  ipam:latest
```

## API 接口

### 认证方式

系统支持两种认证方式：

#### 1. JWT Token 认证
登录后获取 JWT token，在请求头中携带：
```
Authorization: Bearer <token>
```

#### 2. API 密钥认证（AK/SK）
适用于外部系统对接，在请求头中携带：
```
X-Access-Key: ak_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
X-Secret-Key: sk_xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
```

### 子网管理

- `POST /api/subnets` - 创建新子网
  ```json
  {
    "cidr": "192.168.1.0/24",
    "name": "办公网络",
    "description": "主办公网络",
    "enabled": false
  }
  ```

- `GET /api/subnets` - 获取所有子网
- `GET /api/subnets/:id` - 根据 ID 获取子网
- `PUT /api/subnets/:id/enabled` - 启用/禁用子网
  ```json
  {
    "enabled": true
  }
  ```
- `DELETE /api/subnets/:id` - 删除子网

### IP 地址管理

- `GET /api/subnets/:subnet_id/ips/available` - 获取子网中的可用 IP
- `GET /api/subnets/:subnet_id/ips` - 获取子网中的所有 IP
- `POST /api/subnets/:subnet_id/ips/scan` - 扫描子网以检测被占用的 IP
- `PUT /api/ips/:ip_id/lock` - 手动锁定 IP
- `PUT /api/ips/:ip_id/unlock` - 解锁手动锁定的 IP

### IP 申请管理

- `POST /api/requests` - 创建 IP 分配申请
  ```json
  {
    "username": "zhangsan",
    "ip_address": "192.168.1.10",
    "description": "项目 X 的 Web 服务器"
  }
  ```

- `GET /api/requests/pending` - 获取所有待审批申请
- `GET /api/requests` - 获取所有申请
- `PUT /api/requests/:id/approve` - 批准申请
  ```json
  {
    "reviewer": "admin",
    "comment": "已批准用于 Web 服务器"
  }
  ```
- `PUT /api/requests/:id/reject` - 拒绝申请
  ```json
  {
    "reviewer": "admin",
    "comment": "理由不充分"
  }
  ```

### 用户管理

- `POST /api/users` - 创建用户
  ```json
  {
    "username": "zhangsan",
    "email": "zhangsan@example.com",
    "preferred_name": "张三",
    "password": "password123",
    "roles": ["role_user"]
  }
  ```

- `GET /api/users` - 获取所有用户
- `GET /api/users/:id` - 根据 ID 获取用户
- `PUT /api/users/:id/role` - 更新用户角色
  ```json
  {
    "roles": ["role_management"]
  }
  ```
- `DELETE /api/users/:id` - 删除用户

### 角色管理

- `GET /api/roles` - 获取所有角色
- `GET /api/roles/:id` - 根据 ID 获取角色
- `POST /api/roles` - 创建角色
  ```json
  {
    "name": "custom_role",
    "description": "自定义角色"
  }
  ```
- `PUT /api/roles/:id` - 更新角色
  ```json
  {
    "name": "custom_role",
    "description": "更新后的描述"
  }
  ```
- `DELETE /api/roles/:id` - 删除角色（系统角色不可删除）

### API 密钥管理

- `GET /api/api-keys` - 获取当前用户的所有 API 密钥
- `GET /api/api-keys/:id` - 根据 ID 获取 API 密钥
- `POST /api/api-keys` - 创建 API 密钥
  ```json
  {
    "name": "外部系统集成",
    "expires_in_days": 365
  }
  ```
  - `name`: 密钥名称（必填）
  - `expires_in_days`: 有效期天数（可选，留空表示永久有效）
  
  创建成功后会返回完整的 Access Key 和 Secret Key，Secret Key 只显示一次，请妥善保存。

- `DELETE /api/api-keys/:id` - 删除 API 密钥

### 审计日志

- `GET /api/audit` - 获取审计日志

## 数据库结构

### 子网 (subnets)
- `id` - 主键
- `cidr` - 子网 CIDR（唯一）
- `name` - 子网名称
- `description` - 子网描述
- `enabled` - 是否启用（默认：false）
- `created_at` - 创建时间戳
- `updated_at` - 最后更新时间戳

### IP 地址 (ip_addresses)
- `id` - 主键
- `subnet_id` - 子网外键
- `ip` - IP 地址
- `status` - 状态（available、allocated、occupied、manual_locked）
- `request_id` - 申请外键（可为空）
- `created_at` - 创建时间戳
- `updated_at` - 最后更新时间戳

### IP 申请 (ip_requests)
- `id` - 主键
- `username` - 申请人用户名
- `ip_address` - 申请的 IP 地址
- `description` - 使用描述
- `status` - 状态（pending、approved、rejected）
- `created_at` - 创建时间戳
- `updated_at` - 最后更新时间戳
- `reviewed_by` - 审批人用户名（可为空）
- `reviewed_at` - 审批时间戳（可为空）
- `review_comment` - 审批意见（可为空）

### 用户 (users)
- `id` - 主键
- `username` - 用户名（唯一）
- `email` - 邮箱
- `preferred_name` - 显示名称
- `password_hash` - 密码哈希
- `is_active` - 是否激活
- `keycloak_id` - Keycloak 用户 ID（可为空）
- `created_at` - 创建时间戳
- `updated_at` - 最后更新时间戳

### 角色 (roles)
- `id` - 主键
- `name` - 角色名称（唯一）
- `description` - 角色描述
- `type` - 角色类型（system/custom）
- `created_at` - 创建时间戳
- `updated_at` - 最后更新时间戳

### 用户角色关联 (user_roles)
- `user_id` - 用户 ID
- `role_id` - 角色 ID

### API 密钥 (api_keys)
- `id` - 主键
- `user_id` - 用户 ID
- `access_key` - 访问密钥（唯一）
- `secret_key` - 密钥
- `name` - 密钥名称
- `is_active` - 是否激活
- `expires_at` - 过期时间（可为空）
- `created_at` - 创建时间戳
- `updated_at` - 最后更新时间戳

### 审计日志 (audit_logs)
- `id` - 主键
- `user_id` - 用户 ID（可为空）
- `action` - 操作类型
- `resource` - 资源类型
- `resource_id` - 资源 ID
- `ip_address` - IP 地址
- `details` - 详细信息
- `created_at` - 创建时间戳

## IP 状态值

- `available` - IP 可用于分配
- `allocated` - IP 已分配给批准的申请
- `occupied` - IP 被检测为占用但没有有效申请
- `manual_locked` - IP 被管理员手动锁定

## 申请状态值

- `pending` - 申请等待审批
- `approved` - 申请已批准，IP 已分配
- `rejected` - 申请已拒绝

## 角色说明

- `role_admin` - 管理员角色，拥有系统所有权限
- `role_management` - 管理角色，可以管理子网、IP 和审批申请
- `role_user` - 普通用户角色，可以申请 IP 和查看信息

## API 密钥使用说明

### 创建 API 密钥

1. 登录系统后，进入"API密钥"页面
2. 点击"创建密钥"按钮
3. 填写密钥名称和有效期（可选）
4. 点击"创建"按钮
5. 系统会显示完整的 Access Key 和 Secret Key，请妥善保存 Secret Key（只显示一次）

### 使用 API 密钥调用接口

外部系统在调用 API 时，需要在 HTTP 请求头中添加以下两个字段：

```bash
curl -X GET http://localhost:8089/api/subnets \
  -H "X-Access-Key: ak_fb8ac3536f38fc9f43f8cb2e761a57a4" \
  -H "X-Secret-Key: sk_aa5101a93d5ce5b3e7389b4555ddb98de52b2b464bbd2e4421f22ffc1cf5d5b6"
```

### 注意事项

- Secret Key 只在创建时显示一次，请妥善保存
- API 密钥具有与创建用户相同的权限
- 如果密钥设置了有效期，过期后将无法使用
- 可以随时删除不再需要的 API 密钥
- 只有 role_admin 和 role_management 角色可以创建和删除 API 密钥

## 项目结构

```
ipam/
├── config/          # 配置管理
├── database/        # 数据库连接
├── handlers/        # HTTP 请求处理器
├── middleware/     # 中间件（认证、RBAC 等）
├── models/          # 数据库模型
├── routes/          # API 路由
├── services/        # 业务逻辑
├── static/          # 静态文件（前端）
├── utils/           # 工具函数
├── main.go          # 应用入口
└── README.md        # 本文件
```

## IP状态机
![IP状态机](ip_status.png)

## 许可证

MIT License
