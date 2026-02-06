# 会员管理Web系统

一个基于 Go + Vue3 的会员管理系统，支持会员管理、公告发布、好友关系和实时消息等功能。

## 技术栈

- **后端**: Go 1.21+ / Gin框架 / GORM
- **前端**: Vue3 + Naive UI + TypeScript + Vite
- **数据库**: PostgreSQL 15+
- **实时通信**: WebSocket (gorilla/websocket)
- **认证**: JWT
- **部署**: Docker / Docker Compose

## 项目结构

```
mini-app/
├── server/                    # Go后端
│   ├── cmd/main.go           # 入口
│   ├── config/               # 配置管理
│   ├── internal/
│   │   ├── handler/          # HTTP处理器
│   │   ├── service/          # 业务逻辑
│   │   ├── repository/       # 数据访问
│   │   ├── model/            # 数据模型
│   │   ├── middleware/       # 中间件
│   │   └── ws/               # WebSocket管理
│   └── pkg/
│       ├── database/         # 数据库连接
│       └── utils/            # 工具函数
├── web/                       # Vue3前端
│   ├── src/
│   │   ├── api/              # API请求
│   │   ├── components/       # 组件
│   │   ├── views/            # 页面
│   │   ├── router/           # 路由
│   │   └── stores/           # Pinia状态
├── scripts/                   # 管理脚本
└── docker-compose.yml
```

## 快速开始

### 使用 Docker Compose（推荐）

```bash
# 启动所有服务
docker compose up -d

# 查看日志
docker compose logs -f

# 停止服务
docker compose down
```

### 本地开发

#### 后端

```bash
cd server

# 安装依赖
go mod download

# 配置数据库（修改 config.yaml）

# 运行
go run cmd/main.go
```

#### 前端

```bash
cd web

# 安装依赖
npm install

# 开发模式
npm run dev

# 构建生产版本
npm run build
```

## 默认账号

- **管理员**: admin / admin123

## API 文档

### 管理端接口

| Method | Path | 描述 |
|--------|------|------|
| POST | /api/admin/auth/login | 管理员登录 |
| GET | /api/admin/auth/profile | 获取当前管理员信息 |
| GET | /api/admin/members | 会员列表(分页/搜索) |
| GET | /api/admin/members/:id | 会员详情 |
| POST | /api/admin/members | 注册会员 |
| PUT | /api/admin/members/:id | 更新会员信息 |
| DELETE | /api/admin/members/:id | 注销会员 |
| GET | /api/admin/members/stats | 会员统计 |
| GET | /api/admin/announcements | 公告列表 |
| POST | /api/admin/announcements | 创建公告 |
| PUT | /api/admin/announcements/:id | 更新公告 |
| DELETE | /api/admin/announcements/:id | 删除公告 |
| PUT | /api/admin/announcements/:id/publish | 发布公告 |
| GET | /api/admin/friend-requests | 好友请求列表 |
| GET | /api/admin/friendships | 好友关系列表 |
| GET | /api/admin/messages | 消息列表 |
| GET | /api/admin/messages/stats | 消息统计 |

### 会员端接口

| Method | Path | 描述 |
|--------|------|------|
| POST | /api/member/auth/login | 会员登录(手机号) |
| GET | /api/member/profile | 获取个人信息 |
| PUT | /api/member/profile | 更新个人信息 |
| GET | /api/member/recommendations | 获取推荐会员 |
| POST | /api/member/like/:id | 喜欢某会员 |
| POST | /api/member/friend-request/:id | 发送好友请求 |
| GET | /api/member/friend-requests | 收到的好友请求 |
| PUT | /api/member/friend-requests/:id | 处理请求 |
| GET | /api/member/friends | 好友列表 |
| DELETE | /api/member/friends/:id | 删除好友 |
| GET | /api/member/conversations | 会话列表 |
| GET | /api/member/messages/:friend_id | 消息记录 |
| POST | /api/member/messages/:friend_id | 发送消息 |
| WS | /api/member/ws | WebSocket实时消息 |

## 功能特性

- [x] 管理员登录/认证
- [x] 会员CRUD管理
- [x] 会员统计仪表盘
- [x] 公告发布管理
- [x] 好友关系管理
- [x] 喜欢/好友请求
- [x] 实时消息(WebSocket)
- [x] 消息监控

## 环境变量

| 变量 | 说明 | 默认值 |
|------|------|--------|
| SERVER_PORT | 服务端口 | 8080 |
| SERVER_MODE | 运行模式 | debug |
| DATABASE_HOST | 数据库地址 | localhost |
| DATABASE_PORT | 数据库端口 | 5432 |
| DATABASE_USER | 数据库用户 | postgres |
| DATABASE_PASSWORD | 数据库密码 | postgres |
| DATABASE_DBNAME | 数据库名 | mini_app |
| JWT_SECRET | JWT密钥 | your-secret-key |
| JWT_EXPIRE_HOUR | JWT过期时间(小时) | 24 |

## License

MIT
