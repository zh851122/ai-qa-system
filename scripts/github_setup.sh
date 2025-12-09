#!/bin/bash

# GitHub项目设置脚本
# 用于初始化Git仓库并推送代码到GitHub

set -e

echo "🚀 AI智能问答系统 - GitHub项目设置脚本"
echo "========================================"

# 检查Git是否安装
if ! command -v git &> /dev/null; then
    echo "❌ Git未安装，请先安装Git"
    exit 1
fi

# 检查当前目录是否已经是Git仓库
if [ -d ".git" ]; then
    echo "⚠️  当前目录已经是Git仓库"
    read -p "是否继续初始化？(y/n): " -n 1 -r
    echo
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
        echo "操作取消"
        exit 0
    fi
fi

# 获取GitHub用户名
echo "📝 请输入GitHub信息："
read -p "GitHub用户名: " github_username
read -p "仓库名称 (默认: ai-qa-system): " repo_name
repo_name=${repo_name:-"ai-qa-system"}

# 验证输入
if [ -z "$github_username" ]; then
    echo "❌ GitHub用户名不能为空"
    exit 1
fi

echo ""
echo "📊 配置信息："
echo "  - GitHub用户名: $github_username"
echo "  - 仓库名称: $repo_name"
echo "  - 远程地址: https://github.com/$github_username/$repo_name.git"
echo ""

read -p "确认开始设置？(y/n): " -n 1 -r
echo
if [[ ! $REPLY =~ ^[Yy]$ ]]; then
    echo "操作取消"
    exit 0
fi

echo "🔄 开始Git仓库初始化..."

# 1. 初始化Git仓库
if [ ! -d ".git" ]; then
    git init
    echo "✅ Git仓库初始化完成"
else
    echo "⚠️  Git仓库已存在，跳过初始化"
fi

# 2. 添加文件到暂存区
git add .
echo "✅ 文件已添加到暂存区"

# 3. 提交初始代码
git commit -m "初始提交: AI智能问答系统 v0.1.0

- 完整项目架构设计
- RAG技术集成实现  
- Docker容器化部署
- CI/CD自动化配置
- 完整文档和测试"
echo "✅ 初始提交完成"

# 4. 设置主分支
git branch -M main

# 5. 添加远程仓库
git remote add origin "https://github.com/$github_username/$repo_name.git"
echo "✅ 远程仓库配置完成"

# 6. 推送代码
echo "📤 推送代码到GitHub..."
git push -u origin main

echo ""
echo "🎉 GitHub项目设置完成！"
echo ""
echo "📋 下一步操作建议："
echo "1. 访问 https://github.com/$github_username/$repo_name 查看仓库"
echo "2. 在仓库设置中配置Description和Topics"
echo "3. 创建第一个Release: v0.1.0"
echo "4. 分享项目到技术社区"
echo ""
echo "🔗 项目链接："
echo "   GitHub: https://github.com/$github_username/$repo_name"
echo "   README: https://github.com/$github_username/$repo_name#readme"
echo ""

# 检查是否需要创建第一个Release
read -p "是否创建第一个Release (v0.1.0)？(y/n): " -n 1 -r
echo
if [[ $REPLY =~ ^[Yy]$ ]]; then
    git tag v0.1.0
    git push origin v0.1.0
    echo "✅ Release v0.1.0 创建完成"
    echo "🔗 Release链接: https://github.com/$github_username/$repo_name/releases/tag/v0.1.0"
fi

echo ""
echo "🎊 项目上线成功！"
echo "💡 建议后续操作："
echo "   - 完善项目文档"
echo "   - 添加更多测试用例"
echo "   - 邀请贡献者参与"
echo "   - 定期更新维护"