# 安全策略说明（SECURITY）

- 作者：kongbai ｜ 版本：1.0

STP 网关的本质是在本机开放一个能执行工具的 HTTP 端口，因此默认安全设计必须做扎实：

1. **仅本机回环监听**：默认 `BindAddr = 127.0.0.1`，外部网络无法直接连入。
2. **随机 Token 鉴权**：首次启动通过 `crypto/rand` 生成 24 位高熵令牌并写入 `stp_config.json`（文件权限 `0600`）。API 请求需校验 Bearer Header、`X-STP-Token` 或 URL Token。
3. **防浏览器 CSRF 攻击本机端口**：
   - 强制 POST 请求携带 `Content-Type: application/json`。浏览器跨站表单或简单 fetch 默认发的是 `text/plain` 或表单类型，会被直接拒绝，不会触发命令执行。
   - 管理页面 `GET /` 未带正确 Token 时返回 401 页面，不渲染控制台；首次带 Token 访问后种下 `SameSite=Strict` Cookie。
4. **命令注入防护**：
   - `action=run` 使用参数数组直接传递给程序入口，不经过 shell 解释器；对 `.bat` 入口采用临时包装 bat 文件调用并做参数引号转义，避免 `cmd.exe` 二次解析注入。
   - `action=exec` 是显式的 shell 执行能力，供编译源码用，请确保只让可信 AI 或你自己调用，并注意 Token 保密。
5. **路径穿越防护**：读取工具文件接口使用 `filepath.Clean` + `filepath.Rel` 校验目标路径必须位于该工具目录内部，拒绝 `..` 越界访问。
6. **资源保护**：单次执行默认超时 120 秒（上限 1800 秒），stdout/stderr 超出设定 KB 自动截断并标记 `truncated: true`，防止大输出撑爆内存或 AI 上下文。
7. **单实例防冲突**：重复双击 `STP.exe` 时若端口已有 STP 运行，只打开控制台而不重复绑定端口；改端口时先绑定新端口成功后再关闭旧监听，确保服务可用。

如发现问题，请勿在公开 Issue 附带你的真实 Token 或敏感路径。
