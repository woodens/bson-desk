# BSON Desk Navicat-inspired MongoDB Workbench 设计方案

日期: 2026-06-17
状态: 设计稿, 等待确认后进入实现计划
范围: 只定义客户端工作台体验、后端边界和阶段计划, 不修改生产源码

## 1. 目标

BSON Desk 现在已经有 Wails v2 + Go MongoDB driver v2 + Vue 3 的早期客户端壳: 左侧连接区、对象树、工作区 tab、连接管理和基础后端连接能力。下一步应把它升级为真正可日常使用的 MongoDB 桌面客户端。

本设计参考 Navicat for MongoDB 的成熟能力, 重点吸收用户明确喜欢的部分: Grid View、Tree View、JSON View, 导入/导出, 转储脚本文件, 运行脚本文件, MongoDump、MongoRestore、MongoImport、MongoExport, 命令列界面, 在数据库中查找, 维护菜单。参考只用于信息架构和交互密度, 不复制 Navicat 的商标、图形资产或视觉风格。

核心产品判断:

- BSON Desk 应优先成为信息密度高、操作可靠的 MongoDB workbench, 而不是营销型界面。
- 三视图是集合数据页的一等能力, 不是隐藏在 tab 后面的附属功能。
- 所有会改变远端数据的操作必须有预览、影响范围和确认 token。
- MongoDB 官方 Database Tools 先作为外部工具集成, 不在 MVP 阶段自研 dump/restore 格式。

## 2. 参考依据

- Navicat 官方产品页说明其 MongoDB 产品支持浏览集合与文档、构建查询、导入/导出等管理能力: https://www.navicat.com/en/products/navicat-for-mongodb
- Navicat 官方介绍 MongoDB 数据可用 Tree View、JSON View、Grid View 展示, 树视图可展开嵌套文档和数组: https://www.navicat.com/en/what-is-navicat-for-mongodb
- Navicat 帮助文档说明 MongoDB 备份/恢复功能使用 MongoDump 和 MongoRestore, 并要求安装 MongoDB 可执行文件: https://help.navicat.com/hc/en-us/articles/360009844351-How-can-I-backup-MongoDB-database
- MongoDB 官方 Database Tools 文档把 `mongodump` 定义为创建数据库内容二进制导出的工具: https://www.mongodb.com/docs/database-tools/mongodump/

## 3. 信息架构

主界面采用五层结构:

1. Native title/menu: Wails 原生菜单, 包含 File、Edit、View、Tools、Maintenance、Help。
2. Command bar: Run、Save、Stop、Find、More, 作为当前上下文最常用操作入口。
3. Connection rail: 保存的连接、状态、颜色标记、新建连接入口。
4. Object tree: Server -> Database -> Collection/View/GridFS/Time-series, 支持搜索、刷新和右键菜单。
5. Workspace: 多 tab 工作区, 当前集合页包含 Query bar、View switcher、Document stage、Inspector、Status bar。

连接对象模型:

```text
Connection
  Server
    Database
      Collection
        Documents: Grid | Tree | JSON
        Indexes
        Validation
        Stats
      View
      GridFS bucket
      Time-series collection
```

每个命令都以 `activeConnection + activeDatabase + activeCollection + activeView` 作为隐式上下文。状态栏必须一直显示当前目标, 防止用户误把操作跑到错误数据库。

## 4. 菜单与命令体系

### File

- New Connection
- Open Workspace
- Save Workspace
- Close Current Tab
- Export Connections
- Exit

### Edit

- Undo / Redo
- Find in Current View
- Find in Database
- Copy JSON Path
- Copy Document as EJSON
- Delete Selected Documents

### View

- Grid View
- Tree View
- JSON View
- Show Inspector
- Show Log Drawer
- Theme

### Tools

- Command Palette
- Command Line Interface
- Import Wizard
- Export Wizard
- Dump Script
- Run Script File
- MongoDump
- MongoRestore
- MongoImport
- MongoExport
- Refresh Object Tree

### Maintenance

- Validate Documents
- Refresh Stats
- Compact Collection
- Rebuild Indexes
- Drop Collection
- Drop Database

### Command Palette

`Ctrl+K` 打开命令面板, 支持搜索菜单项、最近集合、脚本、导入导出任务和维护操作。命令统一用结构化数据描述:

```ts
type CommandItem = {
  id: string
  title: string
  group: "file" | "edit" | "view" | "tools" | "maintenance"
  shortcut?: string
  requires: "none" | "connection" | "database" | "collection" | "document"
  dangerLevel: 0 | 1 | 2 | 3
}
```

危险等级大于 0 的命令可以被搜索到, 但执行前必须进入预览确认流程。

## 5. 集合数据页

集合页是 MVP 的主战场:

```text
Header: connection / database / collection breadcrumb, tab title, dirty marker
Query bar: filter, projection, sort, limit, skip, Run, Stop, Explain
View switcher: Grid | Tree | JSON
Document stage: current view content
Inspector: selected document summary, field types, index hints, operation preview
Status bar: connection, namespace, loaded/total, latency, server version
```

Query bar 默认保持紧凑, 展示 filter、projection、sort、limit、skip。高级模式展开为多行编辑器。输入支持 EJSON, 允许用户在未完成输入时出现临时解析错误, 但 Run 前必须校验通过。

状态栏五段:

- 连接状态: connected, idle, reconnecting, error
- 当前 namespace: `sample_mflix.movies`
- 加载状态: `100 / 12,420 loaded`
- 执行耗时: `18 ms`
- 服务端信息: `MongoDB 7.0, wire 17`

点击 `loaded/total` 的 “load all” 必须二次确认, 避免误触全表扫描。

## 6. Grid View

Grid View 用于快速扫描和批量编辑。

布局规则:

- 行是文档, 列是字段。
- `_id` 默认显示并锁定, 允许复制, 不允许直接改写。需要修改 `_id` 时走复制为新文档 + 删除旧文档的危险流程。
- 嵌套对象和数组在单元格中显示摘要, 如 `{ 5 fields }` 或 `[ 12 items ]`, 点击后打开内联子编辑器。
- 字段列由后端 sample 推断, 初始采样 200 条, 后续滚动遇到新字段再追加列。
- 大集合使用分页加虚拟滚动, 不一次性拉全量数据。

编辑规则:

- 双击单元格进入编辑。
- `Enter` 提交当前单元格, `Esc` 撤销。
- 保存前生成 patch 预览: path、旧值、新值、目标 `_id`。
- patch 成功后同步到 Tree/JSON, 失败则回滚并在行上显示错误。
- 多行删除只进入删除预览, 不直接执行。

## 7. Tree View

Tree View 用于理解嵌套结构和精确编辑路径。

交互规则:

- 单个文档以树展示, 列包含 Path、Type、Value、Actions。
- Object 和 Array 节点可展开/折叠。
- Array 子节点以索引展示, 如 `items[0].name`。
- Object 节点支持新增 key/value。
- Array 节点支持 push、insert before、remove。
- Path 重命名会生成 `$rename` 或等价 replace preview。
- Type 切换必须显示类型转换结果, 无法无损转换时要求二次确认。

Tree View 的优势是路径清晰。用户从 Grid 打开某个对象/数组单元格时, 应直接定位到对应树节点。

## 8. JSON View

JSON View 用于原始文档编辑和复制。

MVP 可以先使用 `<textarea>` + EJSON 校验, 后续再引入 CodeMirror 6。不要在第一版为了编辑器体验阻塞核心数据路径。

规则:

- 使用 Extended JSON 表达 BSON 类型, 保留 ObjectId、Date、Decimal128、Long 等类型语义。
- `Ctrl+S` 保存前必须解析为 BSON 文档。
- 保存策略优先 `ReplaceOne({_id}, doc)`。如果 `_id` 改变, 阻止保存并提示用复制/删除流程。
- 格式化按钮提供 pretty/minified 两种模式。
- 右键或按钮支持 Copy as JSON、Copy as EJSON、Copy JSON Path。

三视图同步由一个 `DocumentBuffer` 概念承担。实现时可以先用 Vue composable 管理, 等状态复杂度上来后再决定是否引入 Pinia。不要在 MVP 阶段无必要地增加状态库。

## 9. Import / Export

导入导出使用统一 Wizard Shell:

1. Select source/target
2. Detect format
3. Map fields or scope
4. Preview sample and impact
5. Confirm token when writing data
6. Execute with progress and cancel
7. Show result and error report

Import MVP:

- JSON Lines
- JSON Array
- Extended JSON
- 目标 collection 可选择已有或新建。
- `_id` 冲突策略: skip, replace, create new ObjectId。
- 导入前展示前 100 条样本、目标 namespace、预估写入数量。
- 写入 token: `IMPORT <database.collection>`。

Export MVP:

- JSON Lines
- JSON Array
- Extended JSON
- 范围: 当前 query 结果、选中文档、整个 collection。
- 默认不导出连接 URI、凭据或本地配置。
- 可选字段白名单/黑名单。

CSV 和 BSON 文件导入导出可放到 Phase 2.5。

## 10. Dump / Restore / Script

### Dump Script

用户截图里的“转储脚本文件”对应两个入口:

- 结构和数据
- 仅结构

MVP 推荐使用 MongoDB 官方 `mongodump` 子进程, 输出兼容标准 dump 目录:

```text
dump/
  sample_mflix/
    movies.bson
    movies.metadata.json
```

仅结构模式只导出 metadata、indexes、validator、collection options, 不导出文档数据。若官方工具对 “仅结构” 支持不够直接, BSON Desk 可以用 Go driver 读取 collection options 和 indexes 生成 `.metadata.json`。

### Restore

Restore Wizard 必须展示:

- dump 来源目录
- 将恢复到哪个 connection/database
- 是否 drop 目标 collection
- 是否保留现有数据
- 预计 collection 列表

危险 token:

- `RESTORE <database>`
- 如果包含 drop: `RESTORE DROP <database>`

### Run Script File

MVP 支持 `.js` 通过 `mongosh` 执行。不要自研 JS 解释器。

运行模式:

- Dry run: 解析文件、扫描危险关键词, 不执行。
- Step-by-step: 每条语句确认后执行。
- Continuous: 确认后连续执行。

危险关键词如 `dropDatabase`, `drop`, `deleteMany({})`, `eval` 需要在预览中高亮。确认 token 使用文件 hash: `RUN SCRIPT <sha256-prefix>`。

## 11. MongoDB Database Tools 集成

Tools 菜单独立暴露:

- MongoDump
- MongoRestore
- MongoImport
- MongoExport

后端新增 `internal/tools` 包封装外部命令:

```go
type ToolCommand struct {
	Name string
	Args []string
	Env []string
	WorkingDir string
}
```

安全规则:

- 只允许 hardcoded allowlist 中的二进制: `mongodump`, `mongorestore`, `mongoimport`, `mongoexport`, `mongosh`。
- 不接受用户输入的任意 shell command。
- 使用 `exec.CommandContext`, 支持取消。
- stdout/stderr 通过 redactor 过滤后再传给前端。
- 完整 URI 只在后端进程参数构造时短暂存在, 不写日志, 不回传前端。
- 找不到工具时给出明确提示: 安装 MongoDB Database Tools 或在设置里指定路径。

## 12. Find in Database

入口:

- Edit -> Find in Database
- 右键 database -> Find in Database
- Command Palette

流程:

1. 选择 scope: 当前 database、指定 collection、排除 system collection。
2. 输入 EJSON filter, 可选 projection。
3. 设置 per-collection limit。
4. 预览预计扫描 collection 数量。
5. 执行 fan-out find, 默认并发 4。
6. 结果按 collection 分组。
7. 双击结果打开对应 collection tab 并定位文档。

全库扫描超过阈值时要求确认 `FIND BROAD <database>`。

## 13. Maintenance

维护菜单按危险等级分层:

| 操作 | 危险等级 | 确认 |
| --- | --- | --- |
| Validate Documents | 0 | 不需要 |
| Refresh Stats | 0 | 不需要 |
| Compact Collection | 1 | `COMPACT <collection>` |
| Rebuild Indexes | 2 | `REBUILD <collection>` |
| Drop Collection | 2 | `DROP <collection>` |
| Drop Database | 3 | `DROP DATABASE <database> <YYYY-MM-DD>` |

所有等级 2/3 操作必须显示:

- 目标 connection
- 目标 database/collection
- 影响文档数或无法估算的说明
- 是否可恢复
- 最近一次备份/转储状态, 如果可用

## 14. 后端模块边界

在不重写现有 `internal/connection` 和 `internal/vault` 的前提下新增包:

```text
internal/
  connection/      existing
  vault/           existing
  workspace/       tabs, layout, recent targets
  document/        find, insert, update, delete, replace
  viewmodel/       grid columns, tree nodes, EJSON conversion
  query/           filter/projection/sort/explain
  importexport/    import/export jobs
  tools/           mongodump/mongorestore/mongoimport/mongoexport
  script/          mongosh script runner
  maintenance/     validate, compact, rebuild, drop
  safety/          preview, tokens, redaction
  audit/           local operation audit
  finder/          cross-collection search
```

`app.go` 作为组合根暴露 Wails-bindable 方法。每个方法都接收结构化 DTO, 返回结构化 DTO, 不返回明文 URI 或密码。

## 15. 安全规则

- 凭据不落盘: 继续使用 `vault.Store`, 后续替换为 OS Keychain 后端。
- URI 不打印: 所有错误、日志、stdout/stderr、审计记录都必须经过 redaction。
- 危险操作必须预览: 写入、删除、drop、restore、import、script 都不可直接执行。
- 确认 token 必须手输: 不提供“下次不再提醒”给破坏性操作。
- 长任务可取消: `context.Cancel` 贯穿 Go driver 操作和外部子进程。
- 本地审计: 存放在应用数据目录, 只记录脱敏连接信息、操作类型、目标、影响数量、token hash。
- PII 标记: 存放在应用数据目录的本地配置或 SQLite, 不使用浏览器 `localStorage` 或 chrome storage 作为长期方案。

## 16. MVP 阶段计划

### Phase 1.5: 三视图集合页

- `internal/document`: find, insert, update, delete, replace
- `internal/viewmodel`: Grid columns, Tree nodes, EJSON conversion
- 前端三视图切换: Grid / Tree / JSON
- Query bar 支持 filter/projection/sort/limit
- `_id` 锁定、patch preview、删除预览
- 验收: 同一文档在三视图之间切换不丢状态, 编辑后其他视图同步

### Phase 2.0: 工具与向导

- Command Palette
- Import Wizard JSONL/JSON/EJSON
- Export Wizard JSONL/JSON/EJSON
- MongoDump / MongoRestore / MongoImport / MongoExport 外部工具封装
- Dump Script: 结构和数据 / 仅结构
- Run Script File: mongosh `.js`
- 操作进度、取消、脱敏日志

### Phase 2.5: 搜索与维护

- Find in Database
- Maintenance 菜单
- CSV/BSON 导入导出
- 索引重建、统计刷新、compact
- 审计日志视图

### Phase 3.0: 高级能力

- Aggregation builder
- Schema profiling
- Visual explain
- GridFS 文件浏览
- 自动更新和跨平台签名

## 17. HTML 原型

配套原型文件:

`docs/opendesign/navicat-inspired-mongodb-workbench.html`

原型展示:

- 全局菜单和 command bar
- 左侧连接区和对象树
- 集合数据页
- Grid / Tree / JSON 三视图切换
- 导入导出和转储向导入口
- 危险操作确认 token
- 底部状态栏

## 18. 待确认事项

- Phase 1.5 是否引入 CodeMirror, 还是先用 textarea 交付 JSON View。
- 是否在 Phase 2.0 就加入 xterm.js CLI, 还是先提供脚本运行和工具日志面板。
- Dump Script “仅结构”是否必须兼容 mongodump 目录结构, 还是允许 BSON Desk 自有 manifest。
- 官网文案是否把 Navicat-inspired 描述写进路线图, 建议只写“professional MongoDB workbench”, 避免商标依赖。
