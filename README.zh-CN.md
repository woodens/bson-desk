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

- 持久保存 MongoDB 连接配置，支持新建、编辑、复制、测试、连接、断开和删除
- 密码存入操作系统凭据存储，不写入明文连接配置
- 浏览 服务器 → 数据库 → 集合 的对象树
- 使用过滤、排序、投影、Skip、总数和分页浏览集合文档
- 在网格旁通过 Tree 或 JSON 检查器查看完整文档，不受网格投影影响
- 使用 MongoDB Extended JSON 插入、复制、替换和确认删除单个文档
- 查看真实索引元数据，并恢复或重新运行最近 50 条成功查询
- 使用集合多标签和可调整尺寸的网格，支持浅色、深色主题及中文、英语、日语、法语界面
- 在桌面端导入和导出 Extended JSON 数组与逐行 JSON 文件
- 将单个集合转储为 mongosh 脚本，可选择「仅结构」或「结构和数据」
- 预览可信的本地脚本，选择逐条确认或连续执行
- 在「数据库工具」中调用 `mongodump`、`mongorestore`、`mongoimport` 和 `mongoexport`

**明确延期**

- 聚合管道编辑器
- 索引新建与删除
- SSH 隧道和高级 TLS 配置
- 批量文档修改

本轮已经实现的范围和安全边界见[核心可用性设计](docs/superpowers/specs/2026-08-12-bson-desk-core-usability-design.md)。

### 数据库工具

从集合工具栏「数据库工具」或数据库、集合的右键菜单打开。归档备份恢复和
CSV 或 Extended JSON 导入导出依赖单独安装的 MongoDB Database Tools。恢复目前
接受未压缩的 `.archive`，可预检其中一个源库。默认保留目标库已有集合，
只有显式选择并确认后才会删除同名集合。

集合脚本保留原集合名以及受支持的集合选项和索引，恢复目的地是运行时所选的
数据库。应用内执行需要 `mongosh` 2.4 或更新版本，只应运行可信的 `.js` 文件，
上限为 1 MiB 和 10,000 条顶层语句。较大的转储可直接交给 `mongosh`。
脚本在本机无隔离运行。取消脚本或工具时，已生效的数据库修改不会回滚。
详见[脚本转储限制](internal/scriptdump/README.md)。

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
| Node.js | 22.12 及以上 |
| Wails CLI | v2.12 及以上 |

安装 Wails CLI 并检查工具链：

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@v2.12.0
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
npm --prefix frontend run test:unit  # 前端组件与工作流测试
npm --prefix frontend run build      # 类型检查与打包
go test ./...                        # Go 单元测试，嵌入已打包的前端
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
│   ├── document/        # BSON 安全查询与单文档增删改
│   ├── history/         # 有数量上限的成功查询历史
│   └── vault/           # 操作系统凭据存储抽象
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
