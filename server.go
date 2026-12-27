package main

import (
	"encoding/json"
	_ "embed"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed index.html
var indexHTML []byte

type LogItem struct {
	Time     string `json:"time"`
	Source   string `json:"source"`
	Target   string `json:"target"`
	OK       bool   `json:"ok"`
	Duration int64  `json:"duration_ms"`
	Code     int    `json:"exit_code"`
	Detail   string `json:"detail"`
}

var (
	srvMu     sync.Mutex
	curServer *http.Server
	curLn     net.Listener
	activePort int

	logMu   sync.Mutex
	logList []LogItem
)

func addLog(source, target string, ok bool, dur int64, code int, detail string) {
	logMu.Lock()
	defer logMu.Unlock()
	if len(detail) > 400 {
		detail = detail[:400] + "..."
	}
	detail = strings.ReplaceAll(strings.ReplaceAll(detail, "\n", " "), "\r", "")
	logList = append(logList, LogItem{
		Time: time.Now().Format("15:04:05"), Source: source, Target: target,
		OK: ok, Duration: dur, Code: code, Detail: detail,
	})
	if len(logList) > 300 {
		trimmed := make([]LogItem, 300)
		copy(trimmed, logList[len(logList)-300:])
		logList = trimmed
	}
}

func getLogs() []LogItem {
	logMu.Lock()
	defer logMu.Unlock()
	out := make([]LogItem, len(logList))
	copy(out, logList)
	return out
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func checkAuth(r *http.Request) bool {
	cfg := getCfg()
	if !cfg.AuthEnabled || cfg.Token == "" {
		return true
	}
	token := cfg.Token
	if h := r.Header.Get("Authorization"); strings.HasPrefix(strings.ToLower(h), "bearer ") {
		if strings.TrimSpace(h[7:]) == token {
			return true
		}
	}
	if r.Header.Get("X-STP-Token") == token {
		return true
	}
	if r.URL.Query().Get("token") == token {
		return true
	}
	// 允许管理控制台同源会话 Cookie
	if c, err := r.Cookie("stp_token"); err == nil && c.Value == token {
		return true
	}
	return false
}

// 拒绝跨站简单请求（防止恶意网页用 text/plain 打本地端口执行命令）
func checkContentType(r *http.Request) bool {
	if r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodOptions {
		return true
	}
	ct := strings.ToLower(r.Header.Get("Content-Type"))
	return strings.Contains(ct, "application/json")
}

func aiServiceGuard(w http.ResponseWriter, r *http.Request) bool {
	if !getCfg().ServiceEnabled {
		writeJSON(w, http.StatusServiceUnavailable, map[string]interface{}{
			"ok": false, "error": "STP AI 接入服务当前已被用户暂停（可在 EXE 控制台点击「启动服务」恢复）", "service_paused": true,
		})
		return false
	}
	if !checkContentType(r) {
		writeJSON(w, http.StatusUnsupportedMediaType, map[string]interface{}{"ok": false, "error": "Content-Type 必须为 application/json"})
		return false
	}
	if !checkAuth(r) {
		writeJSON(w, http.StatusUnauthorized, map[string]interface{}{"ok": false, "error": "鉴权失败：请在 Header 带 Authorization: Bearer <Token> 或 URL 参数 ?token=..."})
		return false
	}
	return true
}

func newRouter() http.Handler {
	mux := http.NewServeMux()

	// 控制台首页（校验 token 或种 cookie 以方便后续 fetch）
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" && !strings.HasPrefix(r.URL.Path, "/api/") {
			http.NotFound(w, r)
			return
		}
		if !strings.HasPrefix(r.URL.Path, "/api/") {
			if !checkAuth(r) {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`<!doctype html><meta charset="utf-8"><body style="background:#0D1013;color:#F7B83D;font-family:sans-serif;padding:40px"><h2>STP 需要访问令牌</h2><p style="color:#ccc">请从 STP.exe 托盘菜单「打开控制台」进入，或在网址后加 <code>?token=你的令牌</code>。</p></body>`))
				return
			}
			if q := r.URL.Query().Get("token"); q != "" {
				http.SetCookie(w, &http.Cookie{Name: "stp_token", Value: q, Path: "/", HttpOnly: false, SameSite: http.SameSiteStrictMode})
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			_, _ = w.Write(indexHTML)
			return
		}
		http.NotFound(w, r)
	})

	// ---------- 管理控制台 API ----------
	mux.HandleFunc("/api/ui/ping", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]interface{}{"ok": true, "name": "STP-Hub", "version": "2.0"})
	})

	mux.HandleFunc("/api/ui/state", func(w http.ResponseWriter, r *http.Request) {
		if !checkAuth(r) {
			writeJSON(w, 401, map[string]interface{}{"ok": false, "error": "unauthorized"})
			return
		}
		cfg := getCfg()
		cats := listCategories()
		tools := allToolsResolved()
		readyCnt, availSrc, totalCount := 0, 0, len(tools)
		for _, t := range tools {
			if t.Kind == "ready" && t.Available {
				readyCnt++
			} else if t.Kind == "source" && t.Available {
				availSrc++
			}
		}
		srvMu.Lock()
		running := curLn != nil
		srvMu.Unlock()
		writeJSON(w, 200, map[string]interface{}{
			"ok": true, "config": cfg, "listening": running, "port": activePort,
			"categories": cats, "total_tools": totalCount,
			"ready_count": readyCnt, "mounted_source_count": availSrc,
			"builtin_dir": exeDir, "env": envReport(),
		})
	})

	mux.HandleFunc("/api/ui/config", func(w http.ResponseWriter, r *http.Request) {
		if !checkAuth(r) {
			writeJSON(w, 401, map[string]interface{}{"ok": false, "error": "unauthorized"})
			return
		}
		if r.Method == http.MethodGet {
			writeJSON(w, 200, map[string]interface{}{"ok": true, "config": getCfg()})
			return
		}
		if r.Method != http.MethodPost {
			writeJSON(w, 405, map[string]interface{}{"ok": false, "error": "method not allowed"})
			return
		}
		var in Config
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			writeJSON(w, 400, map[string]interface{}{"ok": false, "error": "JSON 解析失败：" + err.Error()})
			return
		}
		if in.Port < 1024 || in.Port > 65535 {
			writeJSON(w, 400, map[string]interface{}{"ok": false, "error": "端口号必须在 1024 ~ 65535 之间"})
			return
		}
		if in.BindAddr != "127.0.0.1" && in.BindAddr != "0.0.0.0" {
			writeJSON(w, 400, map[string]interface{}{"ok": false, "error": "监听地址只支持 127.0.0.1（仅本机）或 0.0.0.0（局域网）"})
			return
		}
		root, err := normalizeLibraryRoot(in.LibraryRoot)
		if err != nil {
			writeJSON(w, 400, map[string]interface{}{"ok": false, "error": err.Error()})
			return
		}
		in.LibraryRoot = root
		if in.Token == "" {
			in.Token = randomToken(24)
		}

		oldCfg := getCfg()
		// 先尝试切到新端口监听，成功后再换配置
		needRebind := (in.Port != activePort) || (in.BindAddr != oldCfg.BindAddr)
		if needRebind {
			newLn, err := net.Listen("tcp", net.JoinHostPort(in.BindAddr, strconv.Itoa(in.Port)))
			if err != nil {
				writeJSON(w, 400, map[string]interface{}{"ok": false, "error": fmt.Sprintf("端口 %d 绑定失败（可能被占用）：%v。原端口 %d 保持不变。", in.Port, err, activePort)})
				return
			}
			srvMu.Lock()
			oldLn := curLn
			oldSrv := curServer
			curLn = newLn
			srv := &http.Server{Handler: newRouter(), ReadHeaderTimeout: 15 * time.Second}
			curServer = srv
			activePort = in.Port
			srvMu.Unlock()
			go func(l net.Listener, s *http.Server) {
				_ = s.Serve(l)
			}(newLn, srv)
			if oldLn != nil {
				go func(ln net.Listener, s *http.Server) {
					time.Sleep(800 * time.Millisecond) // 给旧页面返回响应留一点时间
					_ = ln.Close()
					_ = s.Close()
				}(oldLn, oldSrv)
			}
		}

		updateCfg(func(c *Config) { *c = in })
		if err := saveConfigToDisk(in); err != nil {
			addLog("控制台", "保存配置", false, 0, -1, err.Error())
		} else {
			addLog("控制台", "保存配置", true, 0, 0, fmt.Sprintf("端口=%d 监听=%s 源码库=%s", in.Port, in.BindAddr, in.LibraryRoot))
		}
		writeJSON(w, 200, map[string]interface{}{
			"ok": true, "rebind": needRebind, "config": getCfg(),
			"new_url": fmt.Sprintf("http://127.0.0.1:%d/?token=%s", in.Port, in.Token),
		})
	})

	mux.HandleFunc("/api/ui/service", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || !checkAuth(r) {
			writeJSON(w, 401, map[string]interface{}{"ok": false, "error": "unauthorized"})
			return
		}
		var body struct {
			Action string `json:"action"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		enable := body.Action == "start"
		updateCfg(func(c *Config) { c.ServiceEnabled = enable })
		_ = saveConfigToDisk(getCfg())
		addLog("控制台", "AI服务开关", true, 0, 0, map[bool]string{true: "启动服务", false: "暂停服务"}[enable])
		writeJSON(w, 200, map[string]interface{}{"ok": true, "service_enabled": enable})
	})

	mux.HandleFunc("/api/ui/invoke", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || !checkAuth(r) {
			writeJSON(w, 401, map[string]interface{}{"ok": false, "error": "unauthorized"})
			return
		}
		var req InvokeRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, 400, map[string]interface{}{"ok": false, "error": err.Error()})
			return
		}
		resp := handleInvoke(req)
		addLog("控制台测试", req.ToolID+" ("+req.Action+")", resp.OK, resp.DurationMs, resp.ExitCode, firstNonEmpty(resp.Error, resp.Stdout))
		writeJSON(w, 200, resp)
	})

	mux.HandleFunc("/api/ui/logs", func(w http.ResponseWriter, r *http.Request) {
		if !checkAuth(r) {
			writeJSON(w, 401, map[string]interface{}{"ok": false, "error": "unauthorized"})
			return
		}
		writeJSON(w, 200, map[string]interface{}{"ok": true, "logs": getLogs()})
	})

	mux.HandleFunc("/api/ui/open-folder", func(w http.ResponseWriter, r *http.Request) {
		if !checkAuth(r) {
			writeJSON(w, 401, map[string]interface{}{"ok": false, "error": "unauthorized"})
			return
		}
		openPathInOS(exeDir)
		writeJSON(w, 200, map[string]interface{}{"ok": true})
	})

	// ---------- AI 开放接口（REST 固定格式 + MCP） ----------
	mux.HandleFunc("/api/v1/ping", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]interface{}{"ok": true, "name": "STP-Hub", "version": "2.0", "service_enabled": getCfg().ServiceEnabled})
	})

	mux.HandleFunc("/api/v1/status", func(w http.ResponseWriter, r *http.Request) {
		if !aiServiceGuard(w, r) {
			return
		}
		cats := listCategories()
		writeJSON(w, 200, map[string]interface{}{
			"ok": true, "service": "STP-Hub", "version": "2.0",
			"port": activePort, "service_enabled": true, "categories": cats,
			"library_root": getCfg().LibraryRoot,
			"format_doc":   "/api/v1/schema",
		})
	})

	mux.HandleFunc("/api/v1/schema", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]interface{}{
			"protocol": "STP Unified Tool Invocation Format v1.0",
			"invoke_endpoint": "POST http://127.0.0.1:" + strconv.Itoa(activePort) + "/api/v1/invoke",
			"headers": map[string]string{"Authorization": "Bearer <Token>", "Content-Type": "application/json"},
			"request_fields": map[string]string{
				"tool_id": "string 必填，工具 ID，先用 GET /api/v1/tools 查询",
				"action": "string 可选 run(默认,执行现成工具) / exec(执行 shell 命令 command) / read(读取说明)",
				"args": "string[] 参数数组（action=run）",
				"command": "string shell 命令（action=exec）",
				"cwd": "string 可选工作目录",
				"timeout_sec": "int 超时秒数，默认 120",
			},
			"response_fields": map[string]string{
				"ok": "bool", "exit_code": "int (0=成功)", "stdout": "string", "stderr": "string",
				"duration_ms": "int", "truncated": "bool 输出是否被截断", "error": "string 错误原因（失败时）",
			},
			"mcp_endpoint": "POST http://127.0.0.1:" + strconv.Itoa(activePort) + "/mcp",
		})
	})

	mux.HandleFunc("/api/v1/categories", func(w http.ResponseWriter, r *http.Request) {
		if !aiServiceGuard(w, r) {
			return
		}
		writeJSON(w, 200, map[string]interface{}{"ok": true, "categories": listCategories()})
	})

	mux.HandleFunc("/api/v1/tools", func(w http.ResponseWriter, r *http.Request) {
		if !aiServiceGuard(w, r) {
			return
		}
		q := r.URL.Query()
		limit := 100
		if v, err := strconv.Atoi(q.Get("limit")); err == nil && v > 0 && v <= 500 {
			limit = v
		}
		id := q.Get("id")
		if id != "" {
			if t, ok := findTool(id); ok {
				readme := ""
				if t.Available {
					readme, _ = readToolFile(t, "README.md", 5000)
				}
				writeJSON(w, 200, map[string]interface{}{"ok": true, "tool": t, "readme_excerpt": readme})
				return
			}
			writeJSON(w, 404, map[string]interface{}{"ok": false, "error": "tool not found"})
			return
		}
		list := queryTools(q.Get("q"), q.Get("category"), q.Get("kind"), limit)
		writeJSON(w, 200, map[string]interface{}{"ok": true, "count": len(list), "tools": list})
	})

	mux.HandleFunc("/api/v1/invoke", func(w http.ResponseWriter, r *http.Request) {
		if !aiServiceGuard(w, r) {
			return
		}
		if r.Method != http.MethodPost {
			writeJSON(w, 405, map[string]interface{}{"ok": false, "error": "请使用 POST"})
			return
		}
		body, _ := io.ReadAll(io.LimitReader(r.Body, 4*1024*1024))
		var req InvokeRequest
		if err := json.Unmarshal(body, &req); err != nil {
			writeJSON(w, 400, InvokeResponse{OK: false, ExitCode: -1, Error: "JSON 格式错误：" + err.Error()})
			return
		}
		resp := handleInvoke(req)
		addLog("HTTP API", req.ToolID+" ("+req.Action+")", resp.OK, resp.DurationMs, resp.ExitCode, firstNonEmpty(resp.Error, resp.Stdout))
		writeJSON(w, 200, resp)
	})

	mux.HandleFunc("/mcp", func(w http.ResponseWriter, r *http.Request) {
		if !aiServiceGuard(w, r) {
			return
		}
		// 兼容 Streamable HTTP 客户端的会话头
		if sid := r.Header.Get("Mcp-Session-Id"); sid != "" {
			w.Header().Set("Mcp-Session-Id", sid)
		}
		switch r.Method {
		case http.MethodGet:
			// 无状态模式下不支持长连 SSE 流，规范允许返回 405
			w.Header().Set("Allow", "POST")
			writeJSON(w, 405, map[string]interface{}{"jsonrpc": "2.0", "error": map[string]interface{}{"code": -32601, "message": "Stateless STP endpoint: use POST"}})
			return
		case http.MethodDelete:
			w.WriteHeader(200)
			return
		case http.MethodPost:
		default:
			writeJSON(w, 405, map[string]interface{}{"error": "method not allowed"})
			return
		}

		body, err := io.ReadAll(io.LimitReader(r.Body, 4*1024*1024))
		if err != nil {
			writeJSON(w, 400, rpcResponse{JSONRPC: "2.0", Error: &rpcError{Code: -32700, Message: "read error"}})
			return
		}
		trim := strings.TrimSpace(string(body))
		w.Header().Set("Mcp-Session-Id", "stp-session")
		if strings.HasPrefix(trim, "[") {
			var batch []rpcRequest
			if err := json.Unmarshal(body, &batch); err != nil {
				writeJSON(w, 400, rpcResponse{JSONRPC: "2.0", Error: &rpcError{Code: -32700, Message: "parse error"}})
				return
			}
			var out []interface{}
			for _, item := range batch {
				if resp, ok := handleMCPRequest(item); ok {
					out = append(out, resp)
				}
			}
			if len(out) == 0 {
				w.WriteHeader(http.StatusAccepted)
				return
			}
			writeJSON(w, 200, out)
			return
		}
		var req rpcRequest
		if err := json.Unmarshal(body, &req); err != nil {
			writeJSON(w, 400, rpcResponse{JSONRPC: "2.0", Error: &rpcError{Code: -32700, Message: "JSON parse error"}})
			return
		}
		resp, ok := handleMCPRequest(req)
		if !ok {
			w.WriteHeader(http.StatusAccepted)
			return
		}
		// 若客户端 Accept 指定 text/event-stream 且不含 application/json，包装成 SSE 返回（兼容部分严格客户端）
		acc := r.Header.Get("Accept")
		if strings.Contains(acc, "text/event-stream") && !strings.Contains(acc, "application/json") {
			b, _ := json.Marshal(resp)
			w.Header().Set("Content-Type", "text/event-stream")
			w.WriteHeader(200)
			_, _ = fmt.Fprintf(w, "event: message\ndata: %s\n\n", b)
			return
		}
		writeJSON(w, 200, resp)
	})

	return mux
}

func startHTTPServer(cfg Config) error {
	ln, err := net.Listen("tcp", net.JoinHostPort(cfg.BindAddr, strconv.Itoa(cfg.Port)))
	if err != nil {
		return err
	}
	srv := &http.Server{Handler: newRouter(), ReadHeaderTimeout: 20 * time.Second}
	srvMu.Lock()
	curLn = ln
	curServer = srv
	activePort = cfg.Port
	srvMu.Unlock()
	go func() {
		if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
			addLog("系统", "HTTP服务异常退出", false, 0, -1, err.Error())
		}
	}()
	return nil
}
