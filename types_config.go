package main

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
)

type Config struct {
	Port           int    `json:"port"`
	BindAddr       string `json:"bind_addr"`       // 127.0.0.1 或 0.0.0.0
	Token          string `json:"token"`           // 访问令牌
	AuthEnabled    bool   `json:"auth_enabled"`    // 是否校验 Token（强烈建议开启）
	RequireAuthMCP bool   `json:"require_auth_mcp"`// 预留字段
	ServiceEnabled bool   `json:"service_enabled"` // AI 接入服务是否开启（关闭时控制台仍可用）
	LibraryRoot    string `json:"library_root"`    // 完整源码库根目录（指向 STP_防御资料库 或 01_开源防御工具源码）
	AutoOpenWindow bool   `json:"auto_open_window"`
}

func defaultConfig() Config {
	return Config{
		Port:           17890,
		BindAddr:       "127.0.0.1",
		Token:          randomToken(24),
		AuthEnabled:    true,
		RequireAuthMCP: true,
		ServiceEnabled: true,
		LibraryRoot:    "",
		AutoOpenWindow: true,
	}
}

var (
	cfgMu  sync.RWMutex
	appCfg Config
	exeDir string
)

func configPath() string {
	return filepath.Join(exeDir, "stp_config.json")
}

func loadConfig() Config {
	cfg := defaultConfig()
	b, err := os.ReadFile(configPath())
	if err == nil {
		_ = json.Unmarshal(b, &cfg)
	}
	if cfg.Port < 1024 || cfg.Port > 65535 {
		cfg.Port = 17890
	}
	if cfg.BindAddr == "" {
		cfg.BindAddr = "127.0.0.1"
	}
	if cfg.Token == "" {
		cfg.Token = randomToken(24)
	}
	// 若内置库同级存在解压后的 STP_防御资料库，自动挂载
	if cfg.LibraryRoot == "" {
		for _, cand := range []string{
			filepath.Join(exeDir, "STP_防御资料库"),
			filepath.Join(exeDir, "..", "STP_防御资料库"),
		} {
			if isDir(cand) {
				if abs, e := filepath.Abs(cand); e == nil {
					cfg.LibraryRoot = abs
					break
				}
			}
		}
	}
	return cfg
}

func saveConfigToDisk(cfg Config) error {
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(configPath(), b, 0600)
}

func getCfg() Config {
	cfgMu.RLock()
	defer cfgMu.RUnlock()
	return appCfg
}

func updateCfg(fn func(*Config)) {
	cfgMu.Lock()
	defer cfgMu.Unlock()
	fn(&appCfg)
}

func randomToken(n int) string {
	const letters = "abcdefghijkmnpqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	b := make([]byte, n)
	rb := make([]byte, n)
	if _, err := rand.Read(rb); err != nil {
		for i := range b {
			b[i] = letters[i%len(letters)]
		}
		return string(b)
	}
	for i := range b {
		b[i] = letters[int(rb[i])%len(letters)]
	}
	return string(b)
}

func isDir(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

// 预检端口可用性（listen 成功后立即关闭）
func probePort(bindAddr string, port int) error {
	ln, err := net.Listen("tcp", net.JoinHostPort(bindAddr, strconv.Itoa(port)))
	if err != nil {
		return fmt.Errorf("无法监听 %s:%d（可能被其它程序占用）：%v", bindAddr, port, err)
	}
	_ = ln.Close()
	return nil
}

func normalizeLibraryRoot(root string) (string, error) {
	root = strings.TrimSpace(root)
	if root == "" {
		return "", nil
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	if !isDir(abs) {
		return "", fmt.Errorf("目录不存在：%s", abs)
	}
	// 若用户指到 01_开源防御工具源码 目录，自动上溯一层以保持相对路径结构
	if filepath.Base(abs) == "01_开源防御工具源码" && isDir(filepath.Join(filepath.Dir(abs), "01_开源防御工具源码")) {
		abs = filepath.Dir(abs)
	}
	return abs, nil
}
