# 贡献指南

欢迎贡献代码！我们很高兴您能帮助改进这个项目。

## 开发流程

### 1. Fork 项目
首先 Fork 本项目到您的 GitHub 账户。

### 2. 克隆项目
```bash
git clone https://github.com/your-username/ai-qa-system.git
cd ai-qa-system
```

### 3. 创建分支
为您的功能创建一个新的分支：
```bash
git checkout -b feature/your-feature-name
```

### 4. 开发代码
进行您的代码修改，确保遵循项目的编码规范。

### 5. 运行测试
在提交前运行测试确保代码质量：
```bash
go test ./...
go vet ./...
```

### 6. 提交代码
提交您的更改：
```bash
git add .
git commit -m "feat: add your feature description"
```

### 7. 推送代码
推送分支到您的 Fork：
```bash
git push origin feature/your-feature-name
```

### 8. 创建 Pull Request
在 GitHub 上创建 Pull Request，我们会尽快 review。

## 代码规范

### 提交信息规范
- `feat`: 新功能
- `fix`: 修复bug  
- `docs`: 文档更新
- `style`: 代码格式调整
- `refactor`: 代码重构
- `test`: 测试相关
- `chore`: 构建过程或辅助工具变动

### Go 代码规范
- 使用 `gofmt` 格式化代码
- 遵循 Go 官方编码规范
- 变量命名使用驼峰式
- 包名使用小写字母

## 开发环境设置

### 依赖安装
```bash
# 安装 Go 依赖
go mod tidy

# 启动开发环境
docker-compose up -d
```

### 本地测试
```bash
# 运行所有测试
go test ./...

# 运行特定测试
go test ./internal/service/...

# 带覆盖率测试
go test -cover ./...
```

## 问题报告

如果您发现 bug 或有功能建议，请：

1. 在 GitHub Issues 中搜索是否已有相关 issue
2. 如果没有，请创建新的 issue
3. 提供详细的问题描述和复现步骤

## 功能建议

我们欢迎新的功能建议！请：

1. 在 Issues 中描述您的功能想法
2. 说明为什么这个功能有用
3. 提供使用场景示例

## 代码审查

所有 Pull Request 都需要经过代码审查：

- 确保代码符合项目规范
- 添加适当的测试用例
- 更新相关文档
- 通过 CI/CD 检查

## 联系方式

如果您有任何问题，可以通过以下方式联系：

- GitHub Issues: [问题反馈](https://github.com/your-username/ai-qa-system/issues)
- Email: your-email@example.com

感谢您的贡献！🎉