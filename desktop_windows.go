//go:build windows

package main

import (
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/getlantern/systray"
)

//go:embed icon.ico
var trayIconBytes []byte

func openConsoleWindow(url string) {
	// 优先用 Edge / Chrome 的 --app= 模式打开成无地址栏的独立桌面窗口
	candidates := []string{}
	for _, envKey := range []string{"ProgramFiles(x86)", "ProgramFiles"} {
		pf := os.Getenv(envKey)
		if pf != "" {
			candidates = append(candidates,
				filepath.Join(pf, "Microsoft", "Edge", "Application", "msedge.exe"),
				filepath.Join(pf, "Google", "Chrome", "Application", "chrome.exe"),
			)
		}
	}
	candidates = append(candidates, `C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe`, `C:\Program Files\Microsoft\Edge\Application\msedge.exe`)
	for _, exe := range candidates {
		if _, err := os.Stat(exe); err == nil {
			cmd := exec.Command(exe, "--app="+url, "--window-size=1180,780")
			if err := cmd.Start(); err == nil {
				return
			}
		}
	}
	// 回退默认浏览器
	_ = exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
}

func openPathInOS(path string) {
	_ = exec.Command("explorer.exe", path).Start()
}

func copyClipboard(s string) {
	cmd := exec.Command("cmd.exe", "/c", "clip")
	cmd.Stdin = strings.NewReader(s)
	_ = cmd.Run()
}

func runTrayLoop() {
	systray.Run(func() {
		systray.SetIcon(trayIconBytes)
		systray.SetTitle("STP")
		systray.SetTooltip("STP 防御工具本地牵引网关")

		mOpen := systray.AddMenuItem("打开 STP 控制台", "打开端口与 AI 连接设置界面")
		systray.AddSeparator()
		mSvc := systray.AddMenuItem("", "启动或暂停对 AI 开放的服务")
		mCopyMCP := systray.AddMenuItem("复制 MCP 连接地址", "复制带 Token 的 MCP 地址到剪贴板")
		mOpenDir := systray.AddMenuItem("打开 STP 安装目录", "查看内置工具与配置文件")
		systray.AddSeparator()
		mQuit := systray.AddMenuItem("退出 STP", "停止本地服务并退出")

		refreshMenu := func() {
			cfg := getCfg()
			if cfg.ServiceEnabled {
				mSvc.SetTitle(fmt.Sprintf("AI 接入服务：运行中（端口 %d）· 点击暂停", cfg.Port))
			} else {
				mSvc.SetTitle(fmt.Sprintf("AI 接入服务：已暂停（端口 %d）· 点击启动", cfg.Port))
			}
		}
		refreshMenu()

		go func() {
			ticker := time.NewTicker(3 * time.Second)
			defer ticker.Stop()
			for range ticker.C {
				refreshMenu()
			}
		}()

		for {
			select {
			case <-mOpen.ClickedCh:
				cfg := getCfg()
				openConsoleWindow(consoleURL(cfg.Port, cfg.Token))
			case <-mSvc.ClickedCh:
				updateCfg(func(c *Config) { c.ServiceEnabled = !c.ServiceEnabled })
				_ = saveConfigToDisk(getCfg())
				refreshMenu()
			case <-mCopyMCP.ClickedCh:
				cfg := getCfg()
				copyClipboard(mcpURL(cfg.Port, cfg.Token))
				systray.SetTooltip("MCP 地址已复制到剪贴板！端口 " + fmt.Sprint(cfg.Port))
				time.Sleep(2 * time.Second)
				systray.SetTooltip("STP 防御工具本地牵引网关")
			case <-mOpenDir.ClickedCh:
				openPathInOS(exeDir)
			case <-mQuit.ClickedCh:
				systray.Quit()
				return
			}
		}
	}, func() {
		os.Exit(0)
	})
}
