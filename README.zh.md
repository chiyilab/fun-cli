<div align="center">

# fun-cli

**[fun](https://github.com/chiyilab/fun) 框架配套命令行工具**

项目脚手架 · 客户端代码生成 · 热更新开发循环 · 在线 API 文档站

[![Go Version](https://img.shields.io/badge/Go-1.26%2B-00ADD8?style=flat-square&logo=go)](https://go.dev/)
[![Release](https://img.shields.io/github/v/release/chiyilab/fun-cli?style=flat-square)](https://github.com/chiyilab/fun-cli/releases)

[English](README.md) · **简体中文**

[安装](#安装) · [命令一览](#命令一览) · [工作原理](#工作原理) · [元数据格式](#元数据-json)

</div>

---

纯 Go 标准库实现，零外部依赖，`go install` 即装即用；**不修改 `fun` 框架任何一行代码**，兼容 `fun v1.3.7+`。

> [!NOTE]
> - **当前 Module**：`github.com/chiyilab/fun-cli`（v1.6.0 起）
> - **历史路径**：`github.com/chiyiyilab/fun-cli`（v1.4.5–v1.5.1）、`github.com/cyi-cc/fun-cli`（≤ v1.4.4）经 GitHub 重定向仍可拉取，新环境请使用当前路径。
> - **目标框架**：兼容 `github.com/chiyilab/fun`（v1.6.1+）及历史 module 路径项目。

---

## 安装

```bash
go install github.com/chiyilab/fun-cli/cmd/fun@latest
```

验证安装：

```bash
fun version
```

---

## 命令一览

| 命令 | 用途 | 常用示例 |
|---|---|---|
| `fun new` | 初始化 `fun` 项目脚手架 | `fun new myapp` |
| `fun gen` | 生成 TypeScript / Go 强类型客户端 | `fun gen ts -o ./frontend/src/api` |
| `fun run` | 监听源码变更，无感编译热重启 | `fun run -p ./cmd/server` |
| `fun docs` | 启动本地交互式 API 文档站与调测台 | `fun docs -upstream http://127.0.0.1:9000` |

---

## 工作原理

为什么无需改造业务项目、也无需启动数据库即可生成客户端？

```mermaid
flowchart LR
    A["AST 扫描<br/>定位 BindService / BindServiceForGen"] --> B["在目标包临时生成<br/>go test 采集文件"]
    B --> C["调用 BindServiceForGen + GenCode<br/>采集完整元信息后立即删掉临时文件"]
    C --> D["输出 TS / Go 客户端<br/>或供 fun docs 渲染文档站"]
```

1. **AST 静态扫描**：定位项目中的所有 `BindService` 与 `BindServiceForGen` 调用（支持 `&pkg.Svc{}`、同包 `&Svc{}` 以及 `for _, x := range []any{...}` 循环注册），多入口项目自动取并集并去重。
2. **零侵入采集**：在调用所在包目录下临时生成一个 `go test` 辅助文件——测试文件天然可访问同包私有/未导出类型（即使服务写在 `package main` 中也不受影响），采集完成后立即清理。
3. **产物完全一致**：底层直接复用 `fun` 的 `BindServiceForGen + SetOutput + GenCode`，产物与框架内置生成器字节级一致。

---

## 命令详解

### 1. `fun new` —— 项目脚手架

快速生成可运行的 `fun` 项目骨架（包含 `go.mod`、`main.go`、`README.md` 与 `.gitignore`），自动执行 `go mod tidy` 后即可 `go run .` 启动。

```bash
fun new myapp                              # 创建 ./myapp（默认依赖 fun v1.6.1）
fun new github.com/me/myapp                # 指定完整 module 路径，目录名取末段
fun new myapp -local ../fun                # 生成 replace 指向本地 fun 源码（适合离线/本地联调）
fun new myapp -port 9000                   # 指定示例服务监听端口（默认 18080）
```

### 2. `fun gen` —— 生成客户端代码

```bash
fun gen                                    # 同时生成 Go + TypeScript → ./gen
fun gen ts                                 # 仅生成 TypeScript
fun gen go                                 # 仅生成 Go
fun gen ts -o ./frontend/src/api           # 指定输出目录（会清空重建目标子目录）
fun gen -p ./cmd/server                    # 指定业务 main 包路径（默认 .）
fun gen -from meta.json                    # 直接消费元数据 JSON 生成（跳过 go test 采集，CI 友好）
```

| 参数 | 默认值 | 说明 |
|---|---|---|
| `-o` | `./gen` | 输出根目录 |
| `-p` | `.` | 业务 `main` 包路径 |
| `-from` | — | 从元数据 JSON 文件读取，跳过 Go 编译采集 |

### 3. `fun run` —— 开发热更新

监听 `.go`、`go.mod`、`go.sum` 文件变更并自动重新编译重启：

```bash
fun run                                    # 监听当前目录并启动
fun run -p ./cmd/server                    # 指定入口包路径
fun run -- -config dev.yaml                # 透传命令行参数给业务进程
```

> [!TIP]
> **平滑切换**：每次变更都会**先编译成功再切换进程**；若编译出错，旧进程会继续保留运行，不影响正在联调的前端页面。按下 `Ctrl+C` 时会连同子进程一并优雅退出。

### 4. `fun docs` —— 在线 API 文档站

自动编译拉起后端并启动本地文档与在线调测站点，内置反向代理转发 `/cell` 请求，同源访问无 CORS 烦恼。

```bash
fun docs                                   # 自动启动后端 + 文档站（默认 127.0.0.1:7788）
fun docs -addr 0.0.0.0:7788                # 自定义文档站监听地址
fun docs -upstream http://127.0.0.1:9000   # 指定后端服务地址（默认 http://127.0.0.1:8080）
fun docs -no-run                           # 不自动启动后端（后端已在别处运行）
fun docs -from meta.json -no-run           # 静态元数据模式（不监听源码热更新）
```

**核心功能：**

- **源码热更新**：监听 `.go` / `go.mod` / `go.sum` 变更，自动重采元数据、重启后端并通知页面刷新（若正在编辑备注会智能推迟刷新）。
- **服务树与搜索**：侧栏展示服务/方法树（带 `stream` 流式徽标），支持 `/` 快捷键快速聚焦搜索。
- **参数表单与枚举**：自动生成 DTO 结构化参数表（含类型、示例值、可空标注、嵌套分层与枚举下拉框），表单实时同步请求 JSON。
- **可编辑文档与持久化**：支持在页面直接编辑方法说明与字段备注，自动保存至 `fun-docs-edits.json`（可用 `-edits` 指定路径）。
- **State 注入**：支持在界面配置键值字典（持久化于 `localStorage`），发送请求时自动注入请求体的 `state` 对象，方便配合后端 Guard 鉴权调试。
- **流式响应与深链分享**：普通响应语法高亮格式化，NDJSON 流式方法逐行实时追加；标题旁支持一键复制带请求体的深链（`#服务.方法?req=...`），打开即可还原现场。

| 参数 | 默认值 | 说明 |
|---|---|---|
| `-addr` | `127.0.0.1:7788` | 文档站监听地址 |
| `-upstream` | `http://127.0.0.1:8080` | 后端服务地址（反向代理目标） |
| `-p` | `.` | 业务 `main` 包路径 |
| `-no-run` | `false` | 不自动拉起后端进程 |
| `-from` | — | 从元数据 JSON 文件读取 |
| `-edits` | `fun-docs-edits.json` | 方法与字段备注的保存路径 |

---

## 元数据 JSON

`fun gen -from` 与 `fun docs -from` 消费的元数据格式（也可由生成的 TS 产物解析重建）：

```json
{
  "services": [
    {
      "name": "userSvc",
      "methods": [
        {
          "name": "login",
          "dto": {
            "kind": "struct",
            "name": "loginDto",
            "fields": [
              { "name": "email", "type": { "kind": "string", "name": "string" } }
            ]
          },
          "returns": { "kind": "string", "name": "string" }
        }
      ]
    }
  ]
}
```

---

## 已知边界

- `fun` ≤ v1.4.1 的 TS 模板对“流式 + DTO”方法会生成 `dto: dto:X` 的双前缀类型（已在 `fun` v1.4.2 修复）。`fun-cli` 的文档站解析器同时兼容新旧产物；若为老版本 `fun` 项目生成 TS 客户端，该模板行为仍随框架产物保留。

---

## 开发与测试

```bash
go test ./... # 覆盖代码生成渲染回归、元数据解析回环及 Node 门控的 TS 客户端行为测试
```

---

## 社区与联系

- **客服 QQ**：`1114639355`
- **QQ 交流群**：`605067997`
- **邮箱**：`1114639355@qq.com`
