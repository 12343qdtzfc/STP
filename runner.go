package main

import (
	"os"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

type InvokeRequest struct {
	ToolID     string   `json:"tool_id"`
	Action     string   `json:"action"` // run（执行入口） / exec（在工具目录执行自定义命令） / read（读说明文件）
	Args       []string `json:"args"`   // 参数数组（action=run 时推荐）
	Command    string   `json:"command"`// shell 命令（action=exec 时使用）
	CWD        string   `json:"cwd"`    // 自定义工作目录（可选，默认工具目录）
	TimeoutSec int      `json:"timeout_sec"`
	MaxOutput  int      `json:"max_output_kb"` // 默认 200 KB
}

type InvokeResponse struct {
	OK         bool   `json:"ok"`
	ToolID     string `json:"tool_id"`
	ExitCode   int    `json:"exit_code"`
	Stdout     string `json:"stdout"`
	Stderr     string `json:"stderr"`
	DurationMs int64  `json:"duration_ms"`
	Truncated  bool   `json:"truncated"`
	Error      string `json:"error,omitempty"`
}

type cappedBuffer struct {
	buf       bytes.Buffer
	limit     int
	truncated bool
}

func (b *cappedBuffer) Write(p []byte) (int, error) {
	n := len(p)
	if b.buf.Len() < b.limit {
		remain := b.limit - b.buf.Len()
		if len(p) > remain {
			b.buf.Write(p[:remain])
			b.truncated = true
		} else {
			b.buf.Write(p)
		}
	} else {
		b.truncated = true
	}
	return n, nil
}

func (b *cappedBuffer) String() string { return b.buf.String() }

func execProcess(cmdName string, args []string, cwd string, timeoutSec int, maxKB int) InvokeResponse {
	if timeoutSec <= 0 {
		timeoutSec = 120
	}
	if timeoutSec > 1800 {
		timeoutSec = 1800
	}
	limit := maxKB * 1024
	if limit <= 0 {
		limit = 200 * 1024
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeoutSec)*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, cmdName, args...)
	if cwd != "" {
		cmd.Dir = cwd
	}
	stdout := &cappedBuffer{limit: limit}
	stderr := &cappedBuffer{limit: limit}
	cmd.Stdout = stdout
	cmd.Stderr = stderr

	start := time.Now()
	err := cmd.Run()
	dur := time.Since(start).Milliseconds()
	resp := InvokeResponse{
		ToolID:     "",
		Stdout:     stdout.String(),
		Stderr:     stderr.String(),
		DurationMs: dur,
		Truncated:  stdout.truncated || stderr.truncated,
	}
	if ctx.Err() == context.DeadlineExceeded {
		resp.ExitCode = -1
		resp.Error = fmt.Sprintf("执行超过 %d 秒已被终止（超时）", timeoutSec)
		resp.OK = false
		return resp
	}
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			resp.ExitCode = ee.ExitCode()
			resp.OK = resp.ExitCode == 0
		} else {
			resp.ExitCode = -1
			resp.Error = err.Error()
			resp.OK = false
		}
	} else {
		resp.ExitCode = 0
		resp.OK = true
	}
	return resp
}

func lookPath(name string) string {
	p, err := exec.LookPath(name)
	if err != nil {
		return ""
	}
	return p
}

// 执行现成工具入口
func runToolEntry(t Tool, args []string, cwd string, timeoutSec, maxKB int) InvokeResponse {
	var cmdName string
	var cmdArgs []string
	entry := t.ResolvedEntry
	low := strings.ToLower(entry)

	if entry == "" {
		// 若未指定 entry 但有 jar，尝试 java -jar
		return InvokeResponse{OK: false, ExitCode: -1, Error: "该工具没有预置可执行入口（属于源码或未指定入口），请用 action=exec 指定构建/运行命令，或用 stp_tool_info 查看用法"}
	}

	switch {
	case strings.HasSuffix(low, ".bat") || strings.HasSuffix(low, ".cmd"):
		if runtime.GOOS == "windows" {
			// Windows 下通过临时包装 bat 执行，彻底避开 Go->cmd 二次引号转义坑
			var sb strings.Builder
			sb.WriteString("@echo off\r\ncall \"" + entry + "\"")
			for _, a := range args {
				sb.WriteString(" " + winQuoteArg(a))
			}
			sb.WriteString("\r\n")
			return runTempBat(sb.String(), firstNonEmpty(cwd, t.ResolvedDir), timeoutSec, maxKB, t.ID)
		} else {
			cmdName = entry
			cmdArgs = args
		}
	case strings.HasSuffix(low, ".jar"):
		if lookPath("java") == "" {
			return InvokeResponse{OK: false, ExitCode: -1, Error: "未检测到本机 Java（java 不在 PATH 中），请先安装 JDK"}
		}
		cmdName = "java"
		cmdArgs = append([]string{"-jar", entry}, args...)
	case strings.HasSuffix(low, ".sh"):
		cmdName = "bash"
		cmdArgs = append([]string{entry}, args...)
	default:
		cmdName = entry
		cmdArgs = args
	}

	if cwd == "" {
		cwd = t.ResolvedDir
		if cwd == "" && entry != "" {
			cwd = exeDir
		}
	}
	resp := execProcess(cmdName, cmdArgs, cwd, timeoutSec, maxKB)
	resp.ToolID = t.ID
	return resp
}

// 在工具目录内执行 shell 命令（供源码编译/运行自定义命令用）
func runShellInTool(t Tool, command, cwd string, timeoutSec, maxKB int) InvokeResponse {
	if command == "" {
		return InvokeResponse{OK: false, ExitCode: -1, Error: "command 不能为空"}
	}
	if cwd == "" {
		cwd = t.ResolvedDir
	}
	if cwd == "" {
		return InvokeResponse{OK: false, ExitCode: -1, Error: "工具目录未挂载且未指定 cwd"}
	}
	var cmdName string
	var args []string
	if runtime.GOOS == "windows" {
		return runTempBat("@echo off\r\n"+command+"\r\n", cwd, timeoutSec, maxKB, t.ID)
	} else {
		cmdName = "bash"
		args = []string{"-lc", command}
	}
	resp := execProcess(cmdName, args, cwd, timeoutSec, maxKB)
	resp.ToolID = t.ID
	return resp
}

func winQuoteArg(a string) string {
	if a == "" {
		return `""`
	}
	// 对 cmd 元字符加双引号包裹；内部双引号转义
	if strings.ContainsAny(a, ` &|<>^()%!"`) {
		a = strings.ReplaceAll(a, `"`, `\"`)
		return `"` + a + `"`
	}
	return a
}

func handleInvoke(req InvokeRequest) InvokeResponse {
	if req.ToolID == "" {
		return InvokeResponse{OK: false, ExitCode: -1, Error: "缺少 tool_id"}
	}
	t, ok := findTool(req.ToolID)
	if !ok {
		return InvokeResponse{OK: false, ExitCode: -1, Error: "未找到 tool_id=" + req.ToolID + "，请先用 /api/v1/tools 或 stp_search_tools 查询准确的 tool_id"}
	}
	action := req.Action
	if action == "" {
		action = "run"
	}
	maxKB := req.MaxOutput
	if maxKB <= 0 {
		maxKB = 200
	}

	switch action {
	case "run":
		if !t.Available {
			return InvokeResponse{OK: false, ToolID: t.ID, ExitCode: -1, Error: "工具当前不可直接运行：" + t.StatusNote}
		}
		if t.Kind != "ready" {
			return InvokeResponse{OK: false, ToolID: t.ID, ExitCode: -1, Error: "该条目是开源仓库源码（尚未编译为可执行程序），不能直接 run。请先用 stp_tool_info 查看构建方式，再用 action=exec 执行构建命令"}
		}
		if len(t.Deps) > 0 {
			missing := checkDependencies(t.Deps)
			if len(missing) > 0 {
				return InvokeResponse{OK: false, ToolID: t.ID, ExitCode: -1, Error: "缺少运行环境依赖：" + strings.Join(missing, ", ") + "（例如需安装 JDK 并加入 PATH）"}
			}
		}
		return runToolEntry(t, req.Args, req.CWD, req.TimeoutSec, maxKB)
	case "exec":
		if req.CWD == "" && !t.Available {
			return InvokeResponse{OK: false, ToolID: t.ID, ExitCode: -1, Error: "工具源码未挂载：请在 STP 控制台设置【源码库目录】，或直接传入明确的 cwd 路径"}
		}
		return runShellInTool(t, req.Command, req.CWD, req.TimeoutSec, maxKB)
	case "read":
		content, err := readToolFile(t, firstNonEmpty(req.CWD, "README.md"), int64(maxKB*1024))
		if err != nil {
			return InvokeResponse{OK: false, ToolID: t.ID, ExitCode: -1, Error: err.Error()}
		}
		return InvokeResponse{OK: true, ToolID: t.ID, ExitCode: 0, Stdout: content}
	default:
		return InvokeResponse{OK: false, ToolID: t.ID, ExitCode: -1, Error: "未知 action: " + action + "（支持 run / exec / read）"}
	}
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func toPrettyJSON(v interface{}) string {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Sprint(v)
	}
	return string(b)
}

func runTempBat(script, cwd string, timeoutSec, maxKB int, toolID string) InvokeResponse {
	f, err := os.CreateTemp("", "stp_cmd_*.bat")
	if err != nil {
		return InvokeResponse{OK: false, ExitCode: -1, Error: "无法创建临时执行脚本：" + err.Error()}
	}
	batPath := f.Name()
	// Windows cmd 读取 bat 对 UTF-8 BOM 敏感，直接写 ANSI/UTF8 无 BOM 或纯命令行；这里写入原始字节
	_, werr := f.WriteString("@echo off\r\nchcp 65001 >nul\r\n" + script)
	f.Close()
	if werr != nil {
		os.Remove(batPath)
		return InvokeResponse{OK: false, ExitCode: -1, Error: "写入临时脚本失败：" + werr.Error()}
	}
	defer os.Remove(batPath)
	resp := execProcess("cmd.exe", []string{"/d", "/c", batPath}, cwd, timeoutSec, maxKB)
	resp.ToolID = toolID
	return resp
}
