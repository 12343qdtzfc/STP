package main

import (
	"embed"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

//go:embed catalog_parts/*.json
var catalogPartsFS embed.FS

type Tool struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	CategoryCode string  `json:"category_code"`
	Category    string   `json:"category"`
	Platforms   []string `json:"platforms"`
	Kind        string   `json:"kind"` // ready / source / link_only / commercial
	Bundled     bool     `json:"bundled"`
	RelDir      string   `json:"rel_dir"`      // 相对完整资料库根目录，或 builtin_tools/...（相对 exeDir）
	Entry       string   `json:"entry"`        // 可执行入口（相对 exeDir 或挂载根）
	WorkdirSub  string   `json:"workdir_sub"`
	Description string   `json:"description"`
	Stars       string   `json:"stars"`
	License     string   `json:"license"`
	URL         string   `json:"url"`
	Deps        []string `json:"deps"`

	// 运行时计算字段
	Available    bool   `json:"available"`     // 当前本机是否真实存在可调用的文件
	ResolvedDir  string `json:"resolved_dir"`  // 工具目录绝对路径
	ResolvedEntry string `json:"resolved_entry"`// 可执行入口绝对路径
	StatusNote   string `json:"status_note"`   // 状态说明（如“内置就绪/已挂载源码/未挂载源码/需官方授权”）
}

type CategoryInfo struct {
	Code  string `json:"code"`
	Name  string `json:"name"`
	Count int    `json:"count"`
	Ready int    `json:"ready"`
}

var (
	seedTools []Tool
	catOnce   sync.Once
)

func loadSeed() {
	catOnce.Do(func() {
		entries, err := catalogPartsFS.ReadDir("catalog_parts")
		if err != nil {
			return
		}
		sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
				continue
			}
			b, err := catalogPartsFS.ReadFile("catalog_parts/" + e.Name())
			if err != nil {
				continue
			}
			var part []Tool
			if json.Unmarshal(b, &part) == nil {
				seedTools = append(seedTools, part...)
			}
		}
	})
}

// 解析工具在本机的真实路径
func resolveTool(t Tool) Tool {
	cfg := getCfg()
	t.ResolvedDir = ""
	t.ResolvedEntry = ""
	t.StatusNote = ""

	// 1. 内置现成工具：相对 exeDir
	if t.Bundled && strings.HasPrefix(t.RelDir, "builtin_tools/") {
		dir := filepath.Join(exeDir, filepath.FromSlash(t.RelDir))
		t.ResolvedDir = dir
		if t.Entry != "" {
			entry := filepath.Join(exeDir, filepath.FromSlash(t.Entry))
			t.ResolvedEntry = entry
			if fileExists(entry) {
				t.Available = true
				t.StatusNote = "内置开箱即用"
			} else {
				t.StatusNote = "内置入口缺失：" + t.Entry
			}
		} else if isDir(dir) {
			t.Available = true
			t.StatusNote = "内置目录可用"
		}
		return t
	}

	// 2. 挂载的完整资料库源码目录
	if cfg.LibraryRoot != "" && t.RelDir != "" {
		dir := filepath.Join(cfg.LibraryRoot, filepath.FromSlash(t.RelDir))
		if isDir(dir) {
			t.ResolvedDir = dir
			t.Available = true
			if t.Kind == "source" {
				t.StatusNote = "源码已挂载（未编译，需先构建或执行脚本）"
			} else {
				t.StatusNote = "已挂载"
			}
			return t
		}
	}

	t.Available = false
	switch t.Kind {
	case "ready":
		t.StatusNote = "内置工具路径缺失"
	case "source":
		t.StatusNote = "源码未挂载（在控制台设置源码库目录后即可调用）"
	case "link_only":
		t.StatusNote = "仅收录链接，未下载源码"
	case "commercial":
		t.StatusNote = "商业闭源软件，需购买官方授权后配置本机安装路径"
	}
	return t
}

func allToolsResolved() []Tool {
	loadSeed()
	out := make([]Tool, len(seedTools))
	for i, t := range seedTools {
		out[i] = resolveTool(t)
	}
	return out
}

func findTool(id string) (Tool, bool) {
	loadSeed()
	id = strings.TrimSpace(id)
	for _, t := range seedTools {
		if t.ID == id {
			return resolveTool(t), true
		}
	}
	// 支持按名称模糊唯一匹配（方便 AI 用名字调用）
	low := strings.ToLower(id)
	var matches []Tool
	for _, t := range seedTools {
		if strings.ToLower(t.Name) == low || strings.HasSuffix(strings.ToLower(t.ID), low) {
			matches = append(matches, t)
		}
	}
	if len(matches) == 1 {
		return resolveTool(matches[0]), true
	}
	return Tool{}, false
}

func listCategories() []CategoryInfo {
	all := allToolsResolved()
	m := map[string]*CategoryInfo{}
	order := []string{"READY", "A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K", "L", "M", "COMM"}
	names := map[string]string{
		"READY": "现成即用工具（预编译内置）", "A": "A·规范与Awesome索引", "B": "B·Native/LLVM混淆",
		"C": "C·.NET混淆保护", "D": "D·Android与Java加固", "E": "E·JS/Python混淆",
		"F": "F·加壳与虚拟化保护", "G": "G·反调试与反分析", "H": "H·反Hook与RASP",
		"I": "I·Root/模拟器检测", "J": "J·反篡改与完整性", "K": "K·白盒与软件多样性",
		"L": "L·抗AI逆向", "M": "M·自测对抗工具", "COMM": "商业闭源方案参考",
	}
	for _, code := range order {
		m[code] = &CategoryInfo{Code: code, Name: names[code]}
	}
	for _, t := range all {
		code := t.CategoryCode
		if t.Bundled && t.Kind == "ready" {
			code = "READY"
		}
		if m[code] == nil {
			m[code] = &CategoryInfo{Code: code, Name: t.Category}
			order = append(order, code)
		}
		m[code].Count++
		if t.Kind == "ready" && t.Available {
			m[code].Ready++
		}
	}
	out := make([]CategoryInfo, 0, len(order))
	for _, code := range order {
		out = append(out, *m[code])
	}
	return out
}

func queryTools(query, category, kind string, limit int) []Tool {
	all := allToolsResolved()
	q := strings.ToLower(strings.TrimSpace(query))
	terms := strings.Fields(q)
	var res []Tool
	for _, t := range all {
		if category != "" && category != "ALL" {
			if category == "READY" && !(t.Kind == "ready" && t.Bundled) {
				continue
			}
			if category != "READY" && t.CategoryCode != category {
				continue
			}
		}
		if kind != "" && kind != "all" && t.Kind != kind {
			continue
		}
		if len(terms) > 0 {
			hay := strings.ToLower(t.Name + " " + t.Description + " " + t.Category + " " + strings.Join(t.Platforms, " ") + " " + t.ID)
			ok := true
			for _, term := range terms {
				if !strings.Contains(hay, term) {
					ok = false
					break
				}
			}
			if !ok {
				continue
			}
		}
		res = append(res, t)
	}
	// 排序：可用现成工具优先，其次已挂载源码，其次 stars 多的
	sort.SliceStable(res, func(i, j int) bool {
		ri := rankTool(res[i])
		rj := rankTool(res[j])
		if ri != rj {
			return ri > rj
		}
		return res[i].ID < res[j].ID
	})
	if limit > 0 && len(res) > limit {
		res = res[:limit]
	}
	return res
}

func rankTool(t Tool) int {
	r := 0
	if t.Kind == "ready" && t.Available {
		r += 1000
	} else if t.Available {
		r += 500
	} else if t.Kind == "source" {
		r += 100
	}
	return r
}

// 检查工具依赖环境（java / node / python / git）
func checkDependencies(deps []string) []string {
	var missing []string
	for _, d := range deps {
		if lookPath(d) == "" {
			missing = append(missing, d)
		}
	}
	return missing
}

func envReport() map[string]string {
	res := map[string]string{}
	for _, cmd := range []string{"java", "python", "python3", "node", "npm", "git", "dotnet", "go"} {
		p := lookPath(cmd)
		if p != "" {
			res[cmd] = p
		} else {
			res[cmd] = ""
		}
	}
	return res
}

func readToolFile(t Tool, rel string, maxBytes int64) (string, error) {
	if !t.Available || t.ResolvedDir == "" {
		return "", &userError{"该工具目录尚未挂载到本机（可在控制台设置源码库目录）"}
	}
	if rel == "" {
		rel = "README.md"
	}
	cleanRel := filepath.Clean(filepath.FromSlash(rel))
	full := filepath.Join(t.ResolvedDir, cleanRel)
	// 防目录穿越：必须位于工具目录内
	relCheck, err := filepath.Rel(t.ResolvedDir, full)
	if err != nil || strings.HasPrefix(relCheck, "..") || strings.HasPrefix(rel, "..") {
		return "", &userError{"非法路径：不允许访问工具目录之外的文件"}
	}
	// 若默认 README.md 不存在，自动找 README* 文件
	if !fileExists(full) && strings.EqualFold(rel, "README.md") {
		if ents, err := os.ReadDir(t.ResolvedDir); err == nil {
			for _, e := range ents {
				if strings.HasPrefix(strings.ToLower(e.Name()), "readme") {
					full = filepath.Join(t.ResolvedDir, e.Name())
					break
				}
			}
		}
	}
	f, err := os.Open(full)
	if err != nil {
		return "", err
	}
	defer f.Close()
	if maxBytes <= 0 {
		maxBytes = 16384
	}
	buf := make([]byte, maxBytes)
	n, _ := f.Read(buf)
	return string(buf[:n]), nil
}

type userError struct{ msg string }

func (e *userError) Error() string { return e.msg }
