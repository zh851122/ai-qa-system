#!/bin/bash

# AI智能问答系统启动脚本

echo "🚀 启动AI智能问答系统..."

# 检查Docker是否运行
if ! docker info > /dev/null 2>&1; then
    echo "❌ Docker未运行，请先启动Docker"
    exit 1
fi

# 启动依赖服务
echo "📦 启动依赖服务 (MySQL, Redis, Milvus)..."
docker-compose up -d

# 等待服务启动
echo "⏳ 等待服务启动..."
sleep 10

# 检查服务状态
echo "🔍 检查服务状态..."
docker-compose ps

# 安装Go依赖
echo "📦 安装Go依赖..."
go mod tidy

# 启动API服务
echo "🌐 启动API服务..."
go run cmd/api/main.go

echo "✅ 系统启动完成！"
echo "📚 API文档: http://localhost:8080/api/v1"
echo "❤️  健康检查: http://localhost:8080/health"