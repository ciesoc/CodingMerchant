# Coding Merchant

> **Release Channel**: `Alpha` (`v20261203 - Alpha`) · **Internal Build**: `20261203`  
> 纯 Go 零依赖链驱动的跨平台算法可视化与沙盒实验平台。

---

## 核心特性

- **100% 纯 Go 后端（Zero-CGO）**：全线使用标准库与纯 Go 依赖（`CGO_ENABLED=0`），数据库采用纯 Go 驱动 `modernc.org/sqlite`（存储于 `data/merchant.db`）。
- **原生 HCJ 前端（零构建依赖）**：基于原生 HTML + CSS + JavaScript，动态多主题切换（默认 GCP Console MDUI 风格的 `Pure` 主题）与 i18n 多语言支持（`zh_cn`、`zh_tw`、`en_us`）。
- **沙盒算法执行与状态追踪**：通过隔离沙盒目录 `data/sandbox/` + 超时熔断执行源码，解析 `__CM_TRACE__` 状态快照并在前端动画舞台实时步进演示（支持 C++、Go、Node.js、Python，且在宿主机缺少 `g++`/`clang++` 时自动提供 C++ 教学追踪回退引擎）。
- **启动自愈 & Cloudreve 风格终端**：首次启动自动创建缺失目录、生成默认 `configs/*.json` 与基础资源并迁移 SQLite 表结构，默认监听 **`7963`** 端口。
- **伴生 CLI 工具 (`cm-cli`)**：支持独立运行或通过 `coding-merchant cli` 调用，交互式/命令行管理配置文件、主题、语言、课程包、扩展插件与 SQLite 数据库。
- **原生 4 平台跨架构支持**：`windows/amd64`、`windows/arm64`、`linux/amd64`、`linux/arm64`。

---

## 目录结构

```text
Coding-Merchant/
├── criterion.md                  # 架构准则、协议契约与 Git 规范
├── build.sh / build.ps1          # 4 平台 Zero-CGO 一键交叉编译脚本
├── .github/workflows/release.yml # GitHub Actions 自动测试、打包与发版工作流
├── cmd/
│   ├── server/main.go            # 服务端入口 (默认端口 7963)
│   └── cli/main.go               # 伴生 CLI 入口 (cm-cli)
├── internal/
│   ├── bootstrap/                # 启动自愈与 SQLite 自动建表
│   ├── config/                   # configs/*.json 读写与跨平台路径适配
│   ├── database/                 # SQLite 数据访问层 (modernc.org/sqlite)
│   ├── loader/                   # 动态扫描 resources/ 资源中心
│   ├── runner/                   # 沙盒执行引擎与 __CM_TRACE__ 解析
│   ├── cli/                      # 伴生 CLI 命令实现
│   └── webapi/                   # RESTful Web API 与静态资源路由
├── configs/                      # main.json / languages.json / themes.json
├── data/                         # 运行时 SQLite 数据库与沙盒目录 (Git 忽略)
├── libraries/                    # 按平台区分的工具链目录、C++/Go 探针与前端基础库
├── resources/                    # themes / languages / codes / extensions / documents
└── web/                          # 原生前端页面 (index.html / workspace.html / docs.html)
```

---

## 快速开始

### 1. 从源码运行

```bash
# 运行服务端（默认 http://localhost:7963）
CGO_ENABLED=0 go run ./cmd/server

# 运行伴生 CLI（交互式或单条命令）
CGO_ENABLED=0 go run ./cmd/cli
CGO_ENABLED=0 go run ./cmd/server cli db stats
```

常用参数：
- `-port 8080`：覆盖默认监听端口 `7963`
- `-root /path/to/workspace`：显式指定项目工作目录
- `-version`：查看程序版本、构建号与当前平台架构

### 2. 交叉编译全部 4 个目标平台

- **Windows (PowerShell)**：
  ```powershell
  .\build.ps1
  ```
- **Linux / macOS (Bash)**：
  ```bash
  chmod +x build.sh
  ./build.sh
  ```

编译产物会输出到 `dist/{windows_amd64,windows_arm64,linux_amd64,linux_arm64}/`。

### 3. 服务器部署

1. 上传对应平台的发布压缩包（或二进制 `coding-merchant`、`cm-cli` 搭配 `web/`、`resources/`、`libraries/` 目录）。
2. 赋予执行权限并启动：
   ```bash
   chmod +x coding-merchant cm-cli
   ./coding-merchant
   ```
3. 浏览器访问 `http://<服务器IP>:7963`（如需外网访问请在防火墙/安全组放行 TCP `7963`）。

---

## 伴生 CLI 常用命令

```bash
cm-cli config show                 # 查看全部配置文件
cm-cli config set server.port 8080 # 修改服务端口
cm-cli theme list                  # 查看可用主题
cm-cli theme use Pure              # 切换激活主题
cm-cli lang use en_us              # 切换默认语言 (zh_cn / zh_tw / en_us)
cm-cli pkg list                    # 列出本地算法课程包
cm-cli ext list                    # 列出扩展插件状态
cm-cli db stats                    # 查看 SQLite 数据库统计
cm-cli db history 20               # 查看最近 20 条运行记录
cm-cli db clear-history            # 清空运行历史
```

---

## 测试与发版

### 运行测试

```bash
CGO_ENABLED=0 go test -count=1 ./...
```

### GitHub Actions 自动发版

项目已内置 [release.yml](file:///C:/Users/meter/GolandProjects/CodingMerchant/.github/workflows/release.yml) 工作流，推送 `v*` 标签即可自动测试、编译 4 平台安装包并创建正式版 GitHub Release（`canary-*` 标签会自动标记为 Pre-release）：

```bash
git tag v20261203-alpha
git push origin v20261203-alpha
```

---

## 更多文档

启动服务后访问内置文档中心 `http://localhost:7963/docs`，或直接查阅：
- [工程准则与架构契约](file:///C:/Users/meter/GolandProjects/CodingMerchant/criterion.md)
- [Web API 参考文档](file:///C:/Users/meter/GolandProjects/CodingMerchant/resources/documents/web_api/index.md)
- [Extension API 插件开发指南](file:///C:/Users/meter/GolandProjects/CodingMerchant/resources/documents/extension_api/index.md)
