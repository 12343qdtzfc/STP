# STP — Strongest Protection 防御工具本地牵引网关

![Version](https://img.shields.io/badge/version-1.0-F7B83D)
![Author](https://img.shields.io/badge/author-kongbai-0D1013)
![Language](https://img.shields.io/badge/language-Go%20%2B%20原生内嵌HTML-5AB0FF)
![License](https://img.shields.io/badge/license-MIT-green)

> **项目名称**：STP（Strongest Protection，中文代号「御一切」）
> **版本号**：`1.0`　|　**作者**：**kongbai**
> **项目定位**：对标 REA（Reverse Engineer Anything）这类 AI 自动逆向工具包，做一个面向**软件防御 / 反逆向 / 加固保护**的统一本地工具牵引网关。

REA 把 Ghidra、IDA、JADX、Frida 等逆向工具接给一个本地端口交给 AI 调用；**STP 反过来把各类「防御工具」分类收拢到一个本地端口**，让 AI 通过统一固定格式或标准 MCP 协议查工具、调工具、做防护验证，而不用人工翻几百个目录找命令。

---

## ✨ 核心特性

- **单文件 EXE 桌面程序（Windows）**：Go 交叉编译原生 Windows GUI 程序（无黑色命令行窗口），自带图标与任务栏托盘菜单，双击即用。
- **本地牵引端口**：默认监听 `http://127.0.0.1:17890`，端口可在界面修改，保存后**热切换端口**（先绑定新端口再释放旧端口，失败不影响原服务）。
- **独立控制台窗口**：优先用 Edge / Chrome 的 `--app=` 模式弹无地址栏独立窗口；支持修改端口、监听地址、Token、源码库路径、启停 AI 接入服务。
- **暂停不锁死**：点击「暂停 AI 接入」后，AI 调用接口返回 `503` 拒绝服务，但管理控制台继续在线，随时可以一键恢复。
- **双协议接入**：
  - **MCP 协议**（`POST /mcp`，Streamable HTTP）：Codex、Claude Code、Cherry Studio、Cursor 等原生支持。
  - **纯 HTTP 固定格式 REST API**：任何能发 HTTP 请求的 AI 都能按统一 JSON 契约调用。
- **13 大战线 + 分类检索**：286 个开源防御仓库按功能划分为 A~M 13 个战线分类，另设内置现成即用分组 `READY` 与商业参考分组 `COMM`。AI 先分类检索再精准调用，避免几百个工具撑爆上下文。
- **安全设计**：默认仅监听本机回环地址、随机 Token 鉴权、强制 JSON Content-Type 防跨站简单请求（CSRF）攻击、目录穿越防护、命令执行超时与输出截断保护。

---

## 🧩 支持的内置现成工具（预编译即用）

将可执行工具放入 EXE 同级 `builtin_tools/` 目录，STP 会自动识别并在 `READY` 分组暴露给 AI：

| 工具 ID | 名称 | 运行条件 | 用途 |
|---|---|---|---|
| `ready:upx` | UPX 5.3.1 | 直接运行 `upx.exe` | PE 可执行文件加壳压缩 / 脱壳 |
| `ready:confuserex-cli` | ConfuserEx CLI | .NET Framework（Win10/11 自带） | .NET 混淆命令行批处理 |
| `ready:confuserex-gui` | ConfuserEx GUI | .NET Framework | 图形界面配置混淆规则并导出工程 |
| `ready:proguard` | ProGuard 7.10 | 需要 JDK | Java/Android 字节码混淆压缩 |
| `ready:apktool` | Apktool 3.0.3 | 需要 JDK | APK 解包与重打包（自测验证） |
| `ready:jadx` | JADX 1.5.7 CLI | 需要 JDK | APK 反编译（检验防护效果） |
| `ready:jadx-gui` | JADX-GUI 1.5.7 | 需要 JDK | 可视化反编译查看 |
| `ready:dpt-shell` | dpt-shell 2.23.1 | 需要 JDK 与 Android SDK | Android DEX 加壳保护 |

> 开源仓库源码类工具（`kind=source`）默认不会直接盲跑二进制，而是引导 AI 先读取 README 查看构建方式，再在挂载目录执行受控构建命令。

---

## 🚀 快速开始

### 方式一：使用编译好的版本（无需安装 Go）
1. 获取发布包（含 `STP.exe` 与 `builtin_tools/` 现成工具目录），解压到一个简短路径，如 `D:\STP\`。
2. 双击 `STP.exe`。首次运行若出现 Windows SmartScreen 蓝色提示（程序未购买商业代码签名证书），点击「仍要运行」。
3. 托盘图标右键可随时打开控制台、启停服务或复制 MCP 连接地址。

### 方式二：从源码一键编译（作者 kongbai 提供构建脚本）
需要安装 **Go 1.23+**；生成图标脚本 `gen_icon.py` 为**纯 Python 标准库**实现（无需 pip 安装任何库）：
- **Windows**：双击或在终端运行
  ```bat
  build_windows.bat
  ```
- **Linux 交叉编译 Windows EXE**：
  ```bash
  chmod +x build_linux.sh && ./build_linux.sh
  ```
编译完成后会在目录下生成带多尺寸图标、无控制台黑框的 `STP.exe`。

---

## ⚙️ 端口与界面说明

控制台左侧共 4 个页面：

1. **连接与端口**：启停 AI 服务、修改端口（1024~65535）、监听地址（`127.0.0.1` 仅本机 / `0.0.0.0` 局域网）、Token 令牌重置、挂载完整源码库目录、本机环境自检（Java/Node/Python/Git）。
2. **如何让 AI 连接**：根据当前端口和 Token **实时生成**各种 AI 客户端的配置并支持一键复制；内置一键自检按钮，模拟 AI 跑通 `initialize` → `tools/list` → `tools/call` 全链路。
3. **分类工具库**：按分类标签筛选、关键词搜索、查看工具详情与 README、在线试跑工具命令。
4. **调用日志**：实时滚动记录每次调用的来源、目标、耗时与结果摘要。

---

## 🔗 如何让 AI 连接到 STP

以下配置界面里都会自动生成（含端口与 Token）。假设端口为 `17890`、Token 为 `<YOUR_TOKEN>`：

### 1. Codex（`config.toml`）
把以下内容加入 Codex 配置文件（Windows 通常为 `C:\Users\<用户名>\.codex\config.toml`）后重启 Codex：
```toml
[mcp_servers.stp]
url = "http://127.0.0.1:17890/mcp?token=<YOUR_TOKEN>"
startup_timeout_sec = 30.0
tool_timeout_sec = 180.0
```

### 2. Claude Code
终端执行一行命令即可：
```bash
claude mcp add --transport http stp "http://127.0.0.1:17890/mcp?token=<YOUR_TOKEN>"
```

### 3. 通用 MCP JSON（Cherry Studio / Cursor / Claude Desktop 等）
```json
{
  "mcpServers": {
    "stp": {
      "url": "http://127.0.0.1:17890/mcp?token=<YOUR_TOKEN>",
      "headers": {
        "Authorization": "Bearer <YOUR_TOKEN>"
      }
    }
  }
}
```

### 4. 不支持 MCP 的 AI（纯 HTTP 固定格式）
任何能执行 `curl` 或 Python 的 AI 都能调用：
```bash
curl -X POST "http://127.0.0.1:17890/api/v1/invoke" \
  -H "Authorization: Bearer <YOUR_TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{"tool_id":"ready:upx","action":"run","args":["--version"],"timeout_sec":60}'
```
统一响应格式：
```json
{
  "ok": true,
  "tool_id": "ready:upx",
  "exit_code": 0,
  "stdout": "...",
  "stderr": "...",
  "duration_ms": 30,
  "truncated": false
}
```
详细字段、端点与错误码见 **[docs/API.md](docs/API.md)**。

---

## 🤖 MCP 牵引工具列表（AI 可见的 6 个工具）

STP 不会把 400 多个条目直接作为 400 个 MCP 工具塞给 AI，而是抽象成 6 个高内聚的「牵引工具」：

| MCP 工具名 | 作用 |
|---|---|
| `stp_overview` | 获取 13 大分类总览、本机可直接运行的现成工具列表、固定格式说明 |
| `stp_search_tools` | 按关键词 / 分类代码 / 工具类型筛选搜索工具，返回精简索引 |
| `stp_tool_info` | 查询指定工具的绝对路径、入口、运行依赖、参数说明与 README 摘要 |
| `stp_run_tool` | 运行现成可执行工具（传 `tool_id` 与 `args` 字符串数组，不经 shell 拼接防注入） |
| `stp_exec_in_tool` | 在工具目录下执行指定 shell 命令（用于编译开源仓库源码、跑构建脚本） |
| `stp_read_tool_file` | 读取工具目录内的 README 或源码片段（防目录穿越） |

---

## 🛡 13 大战线分类体系（A ~ M）

| 代码 | 分类 | 说明 |
|---|---|---|
| READY | 现成即用工具 | 已预编译可直接执行的防御/自测工具 |
| A | 规范与 Awesome 索引 | OWASP MASVS 安全规范、资源索引 |
| B | Native / LLVM 混淆 | OLLVM 控制流平坦化、字符串加密等 |
| C | .NET 混淆保护 | ConfuserEx 系混淆保护 |
| D | Android / Java 加固 | DEX 加壳、字节码保护 |
| E | JS / Python 混淆 | 脚本语言混淆与反调试 |
| F | 加壳与虚拟化保护 | PE 加壳、VM 代码虚拟化（对抗 AI 逆向最有效方向之一） |
| G | 反调试与反分析 | 反调试器、反沙箱、反虚拟机检测 |
| H | 反 Hook 与 RASP | 反 Frida / Xposed / 注入与运行时自我保护 |
| I | Root / 模拟器检测 | Root 环境、模拟器与越狱识别 |
| J | 反篡改与完整性 | 签名校验、哈希校验、防二次打包 |
| K | 白盒与软件多样性 | 白盒密码、软件多样化、水印 |
| L | 抗 AI 逆向 | 针对 LLM 自动逆向的防护与评测 |
| M | 自测对抗工具 | Frida、JADX、Apktool 等用来验证防护强度的工具 |
| COMM | 商业闭源参考 | 27 家商业保护方案官方信息档案（不含破解） |

每个分类下的具体代表项目与 Stars 列表见 **[docs/CATEGORIES.md](docs/CATEGORIES.md)**。

---

## 📁 目录结构

```text
STP/
├── main.go                # 入口：端口启动、单实例检测、窗口自动打开与托盘调度
├── types_config.go        # 配置结构体、持久化与随机 Token 生成
├── catalog.go             # 内嵌工具目录索引、路径挂载解析、检索与分类统计
├── runner.go              # 工具执行器（参数数组防注入、临时 bat 包装防 cmd 转义坑）
├── server.go              # HTTP 路由、热切换端口、鉴权、管理 API、REST API 与 MCP 端点
├── mcp.go                 # MCP JSON-RPC 2.0 协议与 6 个牵引工具实现
├── desktop_windows.go     # Windows 原生托盘菜单、Edge/Chrome 独立窗口启动
├── desktop_other.go       # 非 Windows 平台兼容层
├── index.html             # 内嵌单页控制台前端（离线原生 JS，无 CDN 依赖）
├── catalog_parts/         # 工具索引分片（共 406 条：286 源码 + 85 链接 + 8 内置 + 27 商业）
│   ├── 01_ready_and_comm.json
│   ├── 02_group_A_B.json
│   ├── 03_group_C_D_E.json
│   ├── 04_group_F_G_H.json
│   └── 05_group_I_J_K_L_M_and_rest.json
├── gen_icon.py            # 纯 Python 标准库多尺寸 ICO 图标生成器
├── build_windows.bat      # Windows 一键构建脚本
├── build_linux.sh         # Linux 交叉编译脚本
├── VERSION                # 当前版本号：1.0
├── LICENSE                # MIT 许可证（作者 kongbai）
└── docs/                  # 详细说明文档
    ├── API.md             # 接口与固定格式规范
    ├── GUIDE.md           # 详细使用手册与常见问题 FAQ
    └── CATEGORIES.md      # 13 大战线分类详解与代表项目
```

---

## ⚠️ 安全与法律声明

1. **仅供合法授权的安全防护研究与软件保护用途**。使用本工具包加固、混淆或自测时，请确保你对目标程序拥有合法授权。
2. **不内置任何商业软件破解**：商业保护器（VMProtect、Themida、DexGuard 等）仅收录官方信息与链接，不含盗版或破解。
3. **第三方脚本与二进制安全**：本仓库网关代码由 kongbai 编写，但索引的第三方开源仓库由各自作者维护。运行未编译第三方源码或构建脚本前，**请务必先审查代码与脚本内容**。
4. **默认安全**：STP 默认只监听 `127.0.0.1` 且强制 Token 鉴权。若手动开启 `0.0.0.0` 局域网访问，请妥善保管 Token 并在使用后及时关闭。

## 📄 许可证与作者

- 网关本体代码许可证：**MIT License**
- **作者：kongbai**
- **当前版本：1.0**
