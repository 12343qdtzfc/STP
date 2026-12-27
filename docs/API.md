# STP 接口与固定格式规范（API Reference）

- **作者**：kongbai
- **版本**：1.0

STP 对外提供两类 AI 接入协议，二者底层共用同一个工具索引与执行器，行为完全一致。

---

## 1. 鉴权与通用约定

除 `/api/v1/ping`、`/api/v1/schema` 外，所有 AI 接口均需通过以下任一方式携带 Token（默认开启）：

1. 请求头：`Authorization: Bearer <Token>`
2. 请求头：`X-STP-Token: <Token>`
3. URL 查询参数：`?token=<Token>`

**防跨站限制**：非 GET 请求必须携带 `Content-Type: application/json`。带 `text/plain` 或表单类型的跨站简单请求会被返回 `415 Unsupported Media Type` 拒绝，防止本机恶意网页偷调本地端口。

---

## 2. REST 固定格式接口

### 2.1 查询服务状态
- **端点**：`GET /api/v1/status`
- **响应**：
```json
{
  "ok": true,
  "service": "STP-Hub",
  "version": "1.0",
  "port": 17890,
  "service_enabled": true,
  "categories": [ { "code": "B", "name": "B·Native/LLVM混淆", "count": 35, "ready": 0 } ],
  "library_root": "",
  "format_doc": "/api/v1/schema"
}
```

### 2.2 查询分类列表
- **端点**：`GET /api/v1/categories`
- 返回全部 15 个分组（READY、A~M、COMM）的代码、名称、条目数与现成可用数。

### 2.3 搜索 / 查询工具
- **端点**：`GET /api/v1/tools`
- **Query 参数**：
  | 参数 | 说明 |
  |---|---|
  | `q` | 搜索关键词（多个空格分隔的词需全部命中名称/简介/平台/ID） |
  | `category` | 分类代码：`READY` / `A`~`M` / `COMM`，留空查全部 |
  | `kind` | 类型：`ready` / `source` / `commercial` / `link_only` |
  | `limit` | 返回上限（默认 100，最大 500） |
  | `id` | 指定单个工具 id 精确查询，返回详情并附 `readme_excerpt` |
- **响应**：`{"ok": true, "count": 5, "tools": [Tool]}`

**Tool 固定 JSON 结构关键字段**：
- `id`（string）：全局唯一 ID，如 `ready:upx`、`src:b:...`
- `name`、`category_code`、`category`、`description`
- `kind`：`ready`（内置现成可执行）/ `source`（开源源码仓库）/ `link_only`（仅链接收录）/ `commercial`（商业方案）
- `platforms`（string[]）：适用平台标签
- `available`（bool）：本机当前是否真实存在可用文件
- `resolved_dir`、`resolved_entry`：本机解析出的绝对目录与可执行文件路径
- `deps`（string[]）：需要的运行环境，如 `["java"]`
- `status_note`（string）：当前状态的人类可读说明

### 2.4 统一调用接口（核心固定格式）
- **端点**：`POST /api/v1/invoke`
- **Content-Type**：`application/json`

**请求体固定字段**：
| 字段 | 类型 | 必填 | 默认 | 说明 |
|---|---|---|---|---|
| `tool_id` | string | 是 | - | 工具 ID（先通过 `/api/v1/tools` 查询确认） |
| `action` | string | 否 | `run` | `run`=执行现成工具；`exec`=执行 shell 命令；`read`=读取 README |
| `args` | string[] | 条件 | `[]` | `action=run` 时的命令行参数数组（不走 shell 拼接，防注入） |
| `command` | string | 条件 | - | `action=exec` 时执行的 shell 命令字符串 |
| `cwd` | string | 否 | 工具目录 | 指定工作目录（`action=read` 时该字段表示相对文件路径） |
| `timeout_sec` | int | 否 | 120 | 超时秒数（最大 1800 秒，超时强制结束进程） |
| `max_output_kb` | int | 否 | 200 | 单个 stdout/stderr 流最大返回 KB 数（超出截断） |

**响应体固定字段**：
| 字段 | 类型 | 说明 |
|---|---|---|
| `ok` | bool | 执行是否成功（exit_code == 0 且未超时未出错） |
| `tool_id` | string | 本次调用的工具 ID |
| `exit_code` | int | 子进程退出码；参数/超时错误时为 `-1` |
| `stdout` | string | 标准输出（可能被截断） |
| `stderr` | string | 标准错误输出 |
| `duration_ms` | int | 执行耗时（毫秒） |
| `truncated` | bool | 输出是否因超长被截断 |
| `error` | string | 错误原因说明（仅在失败或异常时出现） |

**调用示例（Python）**：
```python
import requests

BASE = "http://127.0.0.1:17890"
HEADERS = {"Authorization": "Bearer <YOUR_TOKEN>"}

# 1. 搜索加壳工具
r = requests.get(f"{BASE}/api/v1/tools", params={"q": "upx", "kind": "ready"}, headers=HEADERS).json()
tool_id = r["tools"][0]["id"]

# 2. 按固定格式调用（建议加 -o 输出到新文件，不覆盖原件）
resp = requests.post(f"{BASE}/api/v1/invoke", headers=HEADERS, json={
    "tool_id": tool_id,
    "action": "run",
    "args": ["-9", "-o", "app_packed.exe", "app.exe"],
    "cwd": r"C:\\Work\\Demo",
    "timeout_sec": 60
}).json()
print(resp["ok"], resp["exit_code"], resp["stdout"], resp["stderr"])
```

---

## 3. MCP 协议端点

- **端点**：`POST /mcp`
- **协议**：Model Context Protocol，Streamable HTTP 传输，JSON-RPC 2.0。
- **支持的方法**：
  - `initialize`：返回协议版本、`serverInfo`（`name: stp-hub`, `version: 1.0`, `author: kongbai`）与使用指南 `instructions`。
  - `notifications/initialized` 等通知：返回 HTTP `202 Accepted`（无响应体）。
  - `ping`：返回空对象。
  - `tools/list`：返回 6 个牵引工具及其 JSON Schema。
  - `tools/call`：执行指定工具，返回标准 `{"content":[{"type":"text","text":"..."}],"isError":false}` 结构。
  - `resources/list` / `prompts/list`：返回空列表以兼容客户端探测。
- 支持批量 JSON-RPC 数组请求与单对象请求；支持无状态模式（服务端返回 `Mcp-Session-Id` 头）。

---

## 4. 常见错误码说明

| HTTP 状态码 | 含义 | 处理方法 |
|---|---|---|
| 200 | 请求正常到达（业务结果看 JSON 内 `ok` 字段） | 检查 `exit_code` 与 `error` |
| 401 | Token 错误或未携带 | 核对界面上的 Token 配置 |
| 405 | HTTP 方法不对（如对 invoke 用 GET） | 改为 POST |
| 415 | Content-Type 非 application/json | 加上正确请求头 |
| 503 | 用户在控制台暂停了 AI 接入服务 | 在控制台点击「启动 AI 接入」 |
