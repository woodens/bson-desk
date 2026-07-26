<div align="center">

<img src="frontend/src/assets/brand-mark.svg" alt="BSON Desk" width="88" height="88" />

# BSON Desk

**现代化的开源 MongoDB 桌面客户端。**

[![License](https://img.shields.io/badge/license-Apache--2.0-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.23%2B-00ADD8?logo=go&logoColor=white)](https://go.dev)
[![Vue](https://img.shields.io/badge/Vue-3-42b883?logo=vue.js&logoColor=white)](https://vuejs.org)
[![Wails](https://img.shields.io/badge/Wails-v2-d32a2a)](https://wails.io)
[![Status](https://img.shields.io/badge/status-alpha-orange.svg)](#项目状态)

[English](README.md) · 简体中文

</div>

---

## 项目简介

BSON Desk 是一个跨平台的 MongoDB 桌面工作台，面向每天与集合数据打交道的开发者。
它追求高信息密度和可预期、可回退的操作，而不是营销型界面。

技术上基于 [Wails v2](https://wails.io)：Go 后端使用官方 MongoDB Go Driver，
前端为 Vue 3 + TypeScript，最终打包成单个原生可执行文件。

## 项目状态

> **Alpha 阶段。** BSON Desk 正在活跃开发中，尚不适合生产使用。
> 目前没有正式发布版本，提交之间可能出现破坏性变更。

**已经可用**

- 新建并保存 MongoDB 连接，支持连接、断开与 ping
- 浏览 服务器 → 数据库 → 集合 的对象树
- 列出并分页浏览集合中的文档
- 文档的 Grid、Tree、JSON 三种视图
- 编辑并保存单个文档

**尚未实现**

- 通过操作系统钥匙串存储凭据（目前仅保存在内存中）
- 插入、删除与批量操作的确认流程
- 索引与查询构建器、查询历史
- 导入导出以及 `mongodump` / `mongorestore` 集成
- 中文界面本地化

完整的目标架构见[设计方案](docs/superpowers/specs/2026-06-17-bson-desk-navicat-inspired-workbench-design.md)。

## 设计原则

- **读优先，破坏性操作最后。** 任何会修改远端数据的操作，执行前必须展示目标连接、
  数据库、集合和过滤条件。
- **凭据绝不泄露。** 密码与私钥口令只存放在操作系统钥匙串中，不写入明文配置、
  日志或错误信息。
- **密度优先于装饰。** 工作台以「一屏能看到并操作多少信息」为优化目标。

## 环境要求

| 工具 | 版本 |
| --- | --- |
| Go | 1.23 及以上 |
| Node.js | 20 及以上 |
| Wails CLI | v2.12 及以上 |

安装 Wails CLI 并检查工具链：

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@latest
wails doctor
```

## 快速开始

```bash
git clone https://github.com/woodens/bson-desk.git
cd bson-desk
npm --prefix frontend install
wails dev
```

`wails dev` 会启动带前端热更新的开发模式，并在 Go 代码变更时自动重新编译后端。

### 构建发布版本

```bash
wails build
```

产物输出到 `build/bin/`。目标平台为 macOS、Windows 和 Linux，交叉编译的注意事项见
[Wails 平台指南](https://wails.io/docs/guides/crossplatform-build)。

## 开发

提交 Pull Request 前请运行以下检查：

```bash
go test ./...                        # Go 单元测试
npm --prefix frontend run test:unit  # 前端外壳契约检查
npm --prefix frontend run build      # 类型检查与打包
git diff --check                     # 空白字符问题
```

需要真实 MongoDB 的集成测试在未设置 `BSON_DESK_TEST_MONGODB_URI` 时会自动跳过：

```bash
BSON_DESK_TEST_MONGODB_URI="mongodb://localhost:27017" go test ./...
```

### 目录结构

```
.
├── app.go               # 暴露给 Wails 的应用 API
├── main.go              # 程序入口与窗口配置
├── internal/
│   ├── connection/      # 连接管理与 MongoDB 客户端生命周期
│   ├── document/        # 文档查询与更新服务
│   └── vault/           # 凭据存储抽象
├── frontend/            # Vue 3 + TypeScript 客户端
├── build/               # 各平台打包资源与图标
└── docs/                # 设计方案与调研记录
```

## 参与贡献

欢迎贡献代码。请先阅读 [CONTRIBUTING.md](CONTRIBUTING.md) 了解协作流程，
并遵守 [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md)。

- 缺陷与功能建议：[提交 issue](https://github.com/woodens/bson-desk/issues)
- 安全漏洞：请按 [SECURITY.md](SECURITY.md) 的流程私下报告，不要公开提交 issue

## 许可证

本项目使用 [Apache License 2.0](LICENSE) 授权，署名与第三方组件见 [NOTICE](NOTICE)。

BSON Desk 是独立的开源项目，与 MongoDB, Inc. 无隶属、认可或赞助关系。
「MongoDB」是 MongoDB, Inc. 的商标。
