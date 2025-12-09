# 开发指南

## 项目概述

这是一个基于Golang开发的分布式AI智能问答系统，集成了RAG技术和大语言模型。

## 技术栈

- **后端**: Golang (Gin框架)
- **数据库**: MySQL, Redis, Milvus
- **AI服务**: OpenAI API
- **部署**: Docker, Docker Compose

## 快速开始

### 环境要求

- Go 1.19+
- Docker & Docker Compose
- OpenAI API Key

### 安装步骤

1. **克隆项目**
   ```bash
   git clone <your-repo-url>
   cd ai-qa-system
   ```

2. **配置环境**
   - 复制配置文件模板
     ```bash
     cp configs/config.yaml.example configs/config.yaml
     ```
   - 编辑 `configs/config.yaml`，设置你的OpenAI API Key和其他配置

3. **启动依赖服务**
   ```bash
   docker-compose up -d
   ```

4. **安装Go依赖**
   ```bash
   go mod tidy
   ```

5. **运行应用**
   ```bash
   go run cmd/api/main.go
   ```

## API接口说明

### 问答接口
- `POST /api/v1/qa` - 智能问答
- 请求体:
  ```json
  {
    "question": "你的问题",
    "session_id": "可选会话ID"
  }
  ```

### 文档管理
- `POST /api/v1/documents` - 上传文档
- `GET /api/v1/documents` - 获取文档列表

## 项目结构

```
ai-qa-system/
├── cmd/                 # 入口文件
│   ├── api/            # API服务
│   ├── worker/         # 工作节点
│   └── scheduler/       # 调度器
├── internal/           # 内部包
│   ├── api/           # API处理器
│   ├── service/       # 业务逻辑
│   ├── repository/    # 数据访问
│   ├── model/         # 数据模型
│   ├── utils/         # 工具函数
│   └── config/        # 配置管理
├── pkg/               # 可复用包
│   ├── ai/            # AI客户端
│   ├── vector/        # 向量数据库
│   ├── cache/         # 缓存管理
│   └── queue/         # 消息队列
├── configs/           # 配置文件
├── deployments/        # 部署配置
├── scripts/           # 脚本文件
└── docs/              # 文档
```

## 开发规范

### 代码风格
- 使用Go官方代码风格
- 变量命名使用驼峰式
- 包名使用小写字母

### 提交规范
- feat: 新功能
- fix: 修复bug
- docs: 文档更新
- style: 代码格式调整
- refactor: 代码重构
- test: 测试相关

## 测试

运行测试：
```bash
go test ./...
```

## 部署

### 生产环境部署
1. 构建Docker镜像
2. 使用Kubernetes部署
3. 配置监控和日志

### 环境变量配置
- `OPENAI_API_KEY`: OpenAI API密钥
- `DATABASE_URL`: 数据库连接字符串
- `REDIS_URL`: Redis连接字符串

## 故障排除

### 常见问题

1. **MySQL连接失败**
   - 检查MySQL服务是否启动
   - 确认配置中的数据库连接信息

2. **OpenAI API调用失败**
   - 检查API密钥是否正确
   - 确认网络连接

3. **Milvus连接失败**
   - 检查Milvus服务状态
   - 确认端口配置

## 贡献指南

1. Fork项目
2. 创建特性分支
3. 提交更改
4. 推送到分支
5. 创建Pull Request

## 许可证

MIT License