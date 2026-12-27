package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type rpcResponse struct {
	JSONRPC string      `json:"jsonrpc"`
	ID      interface{} `json:"id"`
	Result  interface{} `json:"result,omitempty"`
	Error   *rpcError   `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

const mcpInstructions = `你是 STP（Strongest Protection）软件防御工具包的使用者。STP 本地牵引网关提供经过分类的防御工具索引与统一调用通道。
【固定使用流程】
1. 先用 stp_overview 查看 13 大战线分类与当前本机可直接运行的工具。
2. 需要某类能力时用 stp_search_tools 按关键词（如 "frida"、"ollvm"、"confuser"、"虚拟化"）检索，拿到准确的 tool_id。
3. 用 stp_tool_info 查看工具的入口、运行依赖（如 java）、参数说明与 README。
4. 调用现成可执行工具用 stp_run_tool（传 tool_id + args 字符串数组，例如 UPX 加壳：args=["-9","app.exe"]，建议加 -o 输出新文件，勿覆盖原件）。
5. 开源仓库源码类工具（kind=source）尚未编译：若已挂载源码目录，用 stp_tool_info 查看构建方式后用 stp_exec_in_tool 执行编译/测试命令；先审查第三方脚本再运行。
【纯 HTTP 固定格式（备用）】
若你的客户端不支持 MCP，也能直接发 HTTP：
POST http://127.0.0.1:<端口>/api/v1/invoke
Header: Authorization: Bearer <Token>，Content-Type: application/json
Body 固定格式: {"tool_id":"ready:upx","action":"run","args":["--version"],"timeout_sec":60}
（action 支持 run=执行现成工具、exec=在工具目录执行 command、read=读取 README）
响应固定格式: {"ok":true,"tool_id":"...","exit_code":0,"stdout":"...","stderr":"...","duration_ms":12}
安全红线：默认仅在用户明确授权的目录和目标文件上操作；加壳/混淆前提醒备份原文件；不要在没有确认的情况下运行来历不明的脚本。`

func mcpToolsList() []map[string]interface{} {
	objSchema := func(props map[string]interface{}, required []string) map[string]interface{} {
		m := map[string]interface{}{"type": "object", "properties": props}
		if len(required) > 0 {
			m["required"] = required
		}
		return m
	}
	strProp := func(desc string) map[string]interface{} { return map[string]interface{}{"type": "string", "description": desc} }
	arrProp := func(desc string) map[string]interface{} {
		return map[string]interface{}{"type": "array", "items": map[string]interface{}{"type": "string"}, "description": desc}
	}

	return []map[string]interface{}{
		{
			"name":        "stp_overview",
			"description": "获取 STP 防御工具包总览：13 大防御战线分类、工具数量、本机已就绪可直接调用的工具列表，以及固定调用格式说明。第一次使用建议先调它。",
			"inputSchema": objSchema(map[string]interface{}{}, nil),
		},
		{
			"name":        "stp_search_tools",
			"description": "搜索/筛选 STP 防御工具。支持关键词（空格分隔多个词需同时命中）、分类代码（READY/A~M/COMM）、工具类型（ready/source/link_only/commercial）。",
			"inputSchema": objSchema(map[string]interface{}{
				"query":    strProp("搜索关键词，如 upx、ollvm、frida、anti-debug、confuser、白盒 等；可留空"),
				"category": strProp("可选分类代码：READY(内置即用)、A~M 各类、COMM(商业参考)，留空查全部"),
				"kind":     strProp("可选类型筛选：ready / source / commercial / link_only"),
				"limit":    map[string]interface{}{"type": "integer", "description": "返回条数上限，默认 25", "default": 25},
			}, nil),
		},
		{
			"name":        "stp_tool_info",
			"description": "获取单个工具的详细信息：本机实际目录、可执行入口、依赖环境、调用方式说明以及 README 开头内容。调用前不确定参数就先查它。",
			"inputSchema": objSchema(map[string]interface{}{
				"tool_id": strProp("工具的 id，例如 ready:upx 或通过 stp_search_tools 查到的 id"),
			}, []string{"tool_id"}),
		},
		{
			"name":        "stp_run_tool",
			"description": "运行一个【现成可执行】的 STP 工具（kind=ready 且本机可用），如 UPX 加壳、ConfuserEx CLI 混淆、Apktool 解包、JADX 反编译。参数用 args 数组传递，不走 shell 拼接。",
			"inputSchema": objSchema(map[string]interface{}{
				"tool_id":     strProp("现成工具 id，如 ready:upx、ready:confuserex-cli、ready:proguard、ready:apktool、ready:jadx"),
				"args":        arrProp("传给程序的命令行参数数组，如 [\"-9\",\"-o\",\"packed.exe\",\"app.exe\"]"),
				"cwd":         strProp("可选工作目录；留空自动用工具目录"),
				"timeout_sec": map[string]interface{}{"type": "integer", "description": "超时秒数，默认 120，最大 1800", "default": 120},
			}, []string{"tool_id", "args"}),
		},
		{
			"name":        "stp_exec_in_tool",
			"description": "在某个工具的目录下执行一条 shell 命令（用于编译开源仓库源码、运行其 Python/构建脚本，或执行明确指定的命令）。未挂载源码库时需同时给 cwd。运行第三方脚本前先审查。",
			"inputSchema": objSchema(map[string]interface{}{
				"tool_id":     strProp("目标工具 id"),
				"command":     strProp("要执行的命令，如 cmake --build build 或 python setup.py 或 ls"),
				"cwd":         strProp("可选：自定义执行目录（绝对路径）。留空用该工具挂载目录"),
				"timeout_sec": map[string]interface{}{"type": "integer", "description": "超时秒数，默认 120，最大 1800", "default": 120},
			}, []string{"tool_id", "command"}),
		},
		{
			"name":        "stp_read_tool_file",
			"description": "读取工具目录内的文件内容（默认读 README.md），用于查看源码工具的使用说明或源码片段。仅限工具目录内文件。",
			"inputSchema": objSchema(map[string]interface{}{
				"tool_id":  strProp("目标工具 id"),
				"relpath":  strProp("相对工具目录的文件路径，默认 README.md"),
				"max_kb":   map[string]interface{}{"type": "integer", "description": "最大读取 KB 数，默认 16", "default": 16},
			}, []string{"tool_id"}),
		},
	}
}

func handleMCPRequest(req rpcRequest) (interface{}, bool) {
	// 通知类消息无响应体
	if len(req.ID) == 0 || string(req.ID) == "null" || strings.HasPrefix(req.Method, "notifications/") {
		return nil, false
	}

	switch req.Method {
	case "initialize":
		protoVer := "2024-11-05"
		var p map[string]interface{}
		if json.Unmarshal(req.Params, &p) == nil {
			if v, ok := p["protocolVersion"].(string); ok && v != "" {
				protoVer = v
			}
		}
		return rpcResponse{
			JSONRPC: "2.0", ID: req.ID,
			Result: map[string]interface{}{
				"protocolVersion": protoVer,
				"capabilities":    map[string]interface{}{"tools": map[string]interface{}{"listChanged": false}},
				"serverInfo":      map[string]interface{}{"name": "stp-hub", "title": "STP 防御工具牵引网关", "version": "1.0", "author": "kongbai"},
				"instructions":    mcpInstructions,
			},
		}, true

	case "ping":
		return rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: map[string]interface{}{}}, true

	case "tools/list":
		return rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: map[string]interface{}{"tools": mcpToolsList()}}, true

	case "resources/list":
		return rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: map[string]interface{}{"resources": []interface{}{}}}, true

	case "prompts/list":
		return rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: map[string]interface{}{"prompts": []interface{}{}}}, true

	case "tools/call":
		var p struct {
			Name      string                 `json:"name"`
			Arguments map[string]interface{} `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return rpcResponse{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{Code: -32602, Message: "invalid params: " + err.Error()}}, true
		}
		text, isErr := callMCPTool(p.Name, p.Arguments)
		return rpcResponse{
			JSONRPC: "2.0", ID: req.ID,
			Result: map[string]interface{}{
				"content": []map[string]interface{}{{"type": "text", "text": text}},
				"isError": isErr,
			},
		}, true
	}

	return rpcResponse{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{Code: -32601, Message: "method not found: " + req.Method}}, true
}

func getStrArg(m map[string]interface{}, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

func getIntArg(m map[string]interface{}, key string, def int) int {
	switch v := m[key].(type) {
	case float64:
		return int(v)
	case int:
		return v
	}
	return def
}

func getStrListArg(m map[string]interface{}, key string) []string {
	var out []string
	if arr, ok := m[key].([]interface{}); ok {
		for _, x := range arr {
			if s, ok := x.(string); ok {
				out = append(out, s)
			}
		}
	}
	return out
}

func mcpTextResult(text string, isErr bool) string {
	// 返回内容包装成 MCP text 文本
	b, _ := json.Marshal(text)
	return string(b)
}

func callMCPTool(name string, args map[string]interface{}) (string, bool) {
	switch name {
	case "stp_overview":
		cats := listCategories()
		ready := queryTools("", "READY", "ready", 50)
		cfg := getCfg()
		info := map[string]interface{}{
			"service":         "STP 防御工具本地牵引网关",
			"version":         "1.0",
			"port":            cfg.Port,
			"library_root":    cfg.LibraryRoot,
			"categories":      cats,
			"ready_to_run":    ready,
			"http_fixed_format": map[string]interface{}{
				"endpoint": "POST http://127.0.0.1:" + fmt.Sprint(cfg.Port) + "/api/v1/invoke",
				"request":  `{"tool_id":"ready:upx","action":"run","args":["--version"],"timeout_sec":60}`,
				"actions":  map[string]string{"run": "执行现成工具（args 数组传参）", "exec": "在工具目录执行 command shell 命令", "read": "读取 README 说明"},
			},
			"workflow": "stp_overview -> stp_search_tools -> stp_tool_info -> stp_run_tool(现成工具) 或 stp_exec_in_tool(源码构建)",
		}
		return toPrettyJSON(info), false

	case "stp_search_tools":
		limit := getIntArg(args, "limit", 25)
		if limit <= 0 {
			limit = 25
		}
		list := queryTools(getStrArg(args, "query"), getStrArg(args, "category"), getStrArg(args, "kind"), limit)
		// 精简字段避免塞爆上下文
		slim := make([]map[string]interface{}, 0, len(list))
		for _, t := range list {
			slim = append(slim, map[string]interface{}{
				"id": t.ID, "name": t.Name, "category_code": t.CategoryCode, "category": t.Category,
				"kind": t.Kind, "platforms": t.Platforms, "available": t.Available,
				"status": t.StatusNote, "deps": t.Deps, "description": t.Description,
			})
		}
		return toPrettyJSON(map[string]interface{}{"count": len(slim), "tools": slim}), false

	case "stp_tool_info":
		id := getStrArg(args, "tool_id")
		t, ok := findTool(id)
		if !ok {
			return "未找到工具：" + id, true
		}
		readme := ""
		if t.Available {
			if content, err := readToolFile(t, "README.md", 6000); err == nil {
				readme = content
			}
		}
		return toPrettyJSON(map[string]interface{}{
			"tool": t, "missing_deps": checkDependencies(t.Deps), "readme_excerpt": readme,
			"usage_hint": "现成工具用 stp_run_tool(tool_id, args)；源码工具先用 stp_exec_in_tool 构建或按其 README 编译后调用。",
		}), false

	case "stp_run_tool":
		id := getStrArg(args, "tool_id")
		a := args["args"]
		if _, exists := args["args"]; !exists || a == nil {
			return "缺少必填参数 args（字符串数组）", true
		}
		resp := handleInvoke(InvokeRequest{
			ToolID: id, Action: "run", Args: getStrListArg(args, "args"),
			CWD: getStrArg(args, "cwd"), TimeoutSec: getIntArg(args, "timeout_sec", 120), MaxOutput: 150,
		})
		addLog("MCP:stp_run_tool", id, resp.OK, resp.DurationMs, resp.ExitCode, firstNonEmpty(resp.Error, resp.Stdout))
		return toPrettyJSON(resp), !resp.OK

	case "stp_exec_in_tool":
		resp := handleInvoke(InvokeRequest{
			ToolID: getStrArg(args, "tool_id"), Action: "exec", Command: getStrArg(args, "command"),
			CWD: getStrArg(args, "cwd"), TimeoutSec: getIntArg(args, "timeout_sec", 120), MaxOutput: 150,
		})
		addLog("MCP:stp_exec_in_tool", getStrArg(args, "tool_id"), resp.OK, resp.DurationMs, resp.ExitCode, firstNonEmpty(resp.Error, getStrArg(args, "command")))
		return toPrettyJSON(resp), !resp.OK

	case "stp_read_tool_file":
		t, ok := findTool(getStrArg(args, "tool_id"))
		if !ok {
			return "未找到工具", true
		}
		content, err := readToolFile(t, getStrArg(args, "relpath"), int64(getIntArg(args, "max_kb", 16)*1024))
		if err != nil {
			return err.Error(), true
		}
		return content, false
	}
	return "未知 MCP 工具: " + name, true
}
