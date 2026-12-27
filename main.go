package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

func main() {
	// 确定 EXE 所在目录（双击运行时不受 cwd 影响）
	exePath, err := os.Executable()
	if err != nil {
		exePath = os.Args[0]
	}
	exeDir, _ = filepath.Abs(filepath.Dir(exePath))

	appCfg = loadConfig()

	// 单实例复用：若当前配置端口上已有 STP-Hub 在跑，直接弹出它的控制台并退出本进程
	if alreadyRunning(appCfg.Port) {
		openConsoleWindow(consoleURL(appCfg.Port, appCfg.Token))
		return
	}

	// 若默认端口被非 STP 程序占用，自动顺延找一个空闲端口
	if err := startHTTPServer(appCfg); err != nil {
		for p := appCfg.Port + 1; p <= appCfg.Port+30; p++ {
			cand := appCfg
			cand.Port = p
			if err2 := startHTTPServer(cand); err2 == nil {
				appCfg.Port = p
				break
			}
		}
	}
	_ = saveConfigToDisk(appCfg)
	addLog("系统", "网关启动", true, 0, 0, fmt.Sprintf("监听 http://%s:%d", appCfg.BindAddr, appCfg.Port))

	if appCfg.AutoOpenWindow {
		go func() {
			time.Sleep(500 * time.Millisecond)
			openConsoleWindow(consoleURL(getCfg().Port, getCfg().Token))
		}()
	}

	// 运行托盘消息循环（Windows 上为原生托盘；Linux 自测时阻塞主线程）
	runTrayLoop()
}

func consoleURL(port int, token string) string {
	return fmt.Sprintf("http://127.0.0.1:%d/?token=%s", port, token)
}

func mcpURL(port int, token string) string {
	return fmt.Sprintf("http://127.0.0.1:%d/mcp?token=%s", port, token)
}

func alreadyRunning(port int) bool {
	client := &http.Client{Timeout: 800 * time.Millisecond}
	resp, err := client.Get(fmt.Sprintf("http://127.0.0.1:%d/api/v1/ping", port))
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	var m map[string]interface{}
	if json.Unmarshal(b, &m) == nil {
		if name, ok := m["name"].(string); ok && name == "STP-Hub" {
			return true
		}
	}
	return false
}
