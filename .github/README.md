# AI智能问答系统 (AI-QA-System)

[![Go Version](https://img.shields.io/badge/Go-1.21+-blue.svg)](https://golang.org)
[![License](https://img.shields.io/badge/License-MIT-green.svg)](LICENSE)
[![Docker](https://img.shields.io/badge/Docker-Ready-blue.svg)](docker-compose.yml)
[![CI/CD](https://github.com/your-username/ai-qa-system/actions/workflows/go.yml/badge.svg)](https://github.com/your-username/ai-qa-system/actions)

一个基于Golang开发的分布式AI智能问答系统，集成RAG技术和大语言模型，提供高性能的智能问答服务。

##  ✨ 特性

-  🔍 **智能文档检索和问答** - 基于RAG技术的智能问答
-  🧠 **大语言模型集成** - 支持OpenAI GPT系列模型
-  ⚡ **高性能分布式架构** - 微服务架构，支持水平扩展
-  📊 **实时监控和性能分析** - 集成Prometheus监控
-  🔄 **异步任务处理** - 支持文档异步处理
-  🐳 **容器化部署** - 完整的Docker支持
-  🔒 **安全可靠** - 支持会话管理和权限控制

##  🚀 快速开始

### 环境要求

- Go 1.19+
- Docker & Docker Compose
- OpenAI API Key

### 安装步骤

1. **克隆项目**
   ```bash
   git clone https://github.com/your-username/ai-qa-system.git
   cd ai-qa-system
   ```

2. **配置环境**
   ```bash
   cp configs/config.yaml.example configs/config.yaml
   # 编辑 configs/config.yaml，设置你的OpenAI API Key
   ```

3. **启动服务**
   ```bash
   # 启动依赖服务
   docker-compose up -d
   
   # 运行应用
   go run cmd/api/main.go
   ```

4. **访问服务**
   - API服务: http://localhost:8080
   - 健康检查: http://localhost:8080/health

##  📚 API文档

### 问答接口
```bash
POST /api/v1/qa
Content-Type: application/json

{
  "question": "什么是人工智能？",
  "session_id": "optional_session_id"
}
```

### 文档管理
```bash
POST /api/v1/documents
Content-Type: application/json

{
  "title": "文档标题",
  "content": "文档内容",
  "content_type": "text"
}
```

## ️ 架构设计

```
┌─────────────────┐    ┌─────────────────┐     ┌─────────────────┐
│   前端界面      │    │   API网关       │    │   业务服务      │
│   (Vue.js)      │────│   (Gin)         │────│   (Service)     │
└─────────────────┘    └─────────────────┘     └─────────────────┘
                              │                        │
                              │                        │
┌─────────────────┐    ┌─────────────────┐     ┌─────────────────┐
│   缓存层        │    │   数据访问层     │    │   AI服务层      │
│   (Redis)       │────│   (Repository)  │────│   (OpenAI)      │
└─────────────────┘    └─────────────────┘     └─────────────────┘
                              │
                              │
┌─────────────────────────────────────────────────────────────────┐
│                         数据存储层                              │
│          ┌─────────────┐  ┌─────────────┐  ┌─────────────────┐  │
│          │    MySQL    │  │   Milvus    │  │   文件存储      │  │
│          │  (元数据)    │  │ (向量数据)  │  │   (MinIO)       │  │
│          └─────────────┘  └─────────────┘  └─────────────────┘  │
└─────────────────────────────────────────────────────────────────┘
```

##  🔧 配置说明

主要配置选项：

```yaml
server:
  port: 8080
  mode: "debug"

ai:
  openai:
    api_key: "your-openai-api-key"
    model: "gpt-3.5-turbo"

database:
  mysql:
    host: "localhost"
    port: 3306
```

##  🤝 贡献指南

我们欢迎各种形式的贡献！请参考以下步骤：

1. Fork 本项目
2. 创建特性分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送到分支 (`git push origin feature/AmazingFeature`)
5. 开启 Pull Request

## 📄 许可证

本项目采用 MIT 许可证 - 查看 [LICENSE](LICENSE) 文件了解详情。

##  🙏 致谢

- [Gin Web Framework](https://github.com/gin-gonic/gin)
- [Milvus Vector Database](https://milvus.io/)
- [OpenAI API](https://openai.com/)

##  📞 联系我们

- 项目主页: https://github.com/your-username/ai-qa-system
- 问题反馈: [GitHub Issues](https://github.com/your-username/ai-qa-system/issues)

---

⭐ 如果这个项目对你有帮助，请给个星星支持一下！