package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"

	"github.com/YOUR_GITHUB_USERNAME/proxyknob/internal/proxy"
)

// Settings 持久化到磁盘的用户配置。
type Settings struct {
	Host     string          `json:"host"`
	Port     int             `json:"port"`
	Protocol proxy.Protocol  `json:"protocol"`
	Bypass   []string        `json:"bypass"`
	// AutoTest 开启代理后是否自动跑一次连通性测试
	AutoTest bool `json:"autoTest"`
}

// App 是暴露给前端的方法集合。
type App struct {
	ctx context.Context

	mu       sync.Mutex
	settings Settings
	// lastAction 记录最近一次操作，供前端展示日志
	lastAction string
}

// NewApp 创建 App 实例并加载已保存的配置。
func NewApp() *App {
	a := &App{}
	a.settings = a.loadSettings()
	return a
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// ---------------------------------------------------------------------------
// 设置持久化
// ---------------------------------------------------------------------------

func settingsPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		home, herr := os.UserHomeDir()
		if herr != nil {
			return "", err
		}
		dir = filepath.Join(home, ".config")
	}
	return filepath.Join(dir, "proxyknob", "settings.json"), nil
}

func (a *App) loadSettings() Settings {
	s := Settings{
		Host:     "192.168.1.33",
		Port:     7897,
		Protocol: proxy.ProtocolMixed,
		Bypass:   proxy.DefaultBypass(),
		AutoTest: true,
	}
	path, err := settingsPath()
	if err != nil {
		return s
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return s
	}
	var saved Settings
	if err := json.Unmarshal(data, &saved); err != nil {
		return s
	}
	if saved.Host != "" {
		s.Host = saved.Host
	}
	if saved.Port > 0 {
		s.Port = saved.Port
	}
	if saved.Protocol.Valid() {
		s.Protocol = saved.Protocol
	}
	if len(saved.Bypass) > 0 {
		s.Bypass = saved.Bypass
	}
	s.AutoTest = saved.AutoTest
	return s
}

func (a *App) saveSettingsLocked() error {
	path, err := settingsPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(a.settings, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o600)
}

// ---------------------------------------------------------------------------
// 暴露给前端的方法
// ---------------------------------------------------------------------------

// Info 描述运行环境，前端据此调整文案。
type Info struct {
	OS           string `json:"os"`
	Arch         string `json:"arch"`
	Backend      string `json:"backend"`
	EnvScript    string `json:"envScript"`
	ConfigPath   string `json:"configPath"`
}

// GetInfo 返回运行环境信息。
func (a *App) GetInfo() Info {
	cfgPath, _ := settingsPath()
	return Info{
		OS:         runtime.GOOS,
		Arch:       runtime.GOARCH,
		Backend:    proxy.Backend(),
		EnvScript:  proxy.EnvScriptPath(),
		ConfigPath: cfgPath,
	}
}

// GetSettings 返回已保存的配置。
func (a *App) GetSettings() Settings {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.settings
}

// SaveSettings 仅保存配置，不改动系统代理。
func (a *App) SaveSettings(s Settings) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.settings = s
	return a.saveSettingsLocked()
}

// ActionResult 是一次代理切换操作的结果。
type ActionResult struct {
	OK      bool         `json:"ok"`
	Message string       `json:"message"`
	State   proxy.State  `json:"state"`
	Test    *proxy.TestResult `json:"test,omitempty"`
}

// EnableProxy 把系统代理指向 s 指定的地址。
func (a *App) EnableProxy(s Settings) ActionResult {
	cfg := proxy.Config{
		Host:     s.Host,
		Port:     s.Port,
		Protocol: s.Protocol,
		Bypass:   s.Bypass,
	}
	if err := cfg.Normalize(); err != nil {
		return ActionResult{OK: false, Message: err.Error()}
	}

	if err := proxy.Set(cfg); err != nil {
		return ActionResult{OK: false, Message: err.Error()}
	}

	// 落地成功后把规范化后的值写回并持久化
	a.mu.Lock()
	a.settings.Host = cfg.Host
	a.settings.Port = cfg.Port
	a.settings.Protocol = cfg.Protocol
	a.settings.Bypass = cfg.Bypass
	a.settings.AutoTest = s.AutoTest
	saveErr := a.saveSettingsLocked()
	a.lastAction = "enable"
	a.mu.Unlock()

	st, _ := proxy.Current()

	msg := fmt.Sprintf("已开启系统代理 → %s（%s）", cfg.Addr(), cfg.Protocol.Label())
	if saveErr != nil {
		msg += "；配置保存失败：" + saveErr.Error()
	}

	res := ActionResult{OK: true, Message: msg, State: st}
	if s.AutoTest {
		t := proxy.Test(cfg)
		res.Test = &t
	}
	return res
}

// DisableProxy 关闭系统代理，恢复直连。
func (a *App) DisableProxy() ActionResult {
	if err := proxy.Clear(); err != nil {
		return ActionResult{OK: false, Message: err.Error()}
	}
	a.mu.Lock()
	a.lastAction = "disable"
	a.mu.Unlock()

	st, _ := proxy.Current()
	return ActionResult{
		OK:      true,
		Message: "已切换为直连，系统代理已关闭",
		State:   st,
	}
}

// GetStatus 读取系统当前代理状态。
func (a *App) GetStatus() proxy.State {
	st, err := proxy.Current()
	if err != nil {
		st.Backend = proxy.Backend()
		st.Raw = "读取失败: " + err.Error()
	}
	return st
}

// TestProxy 用给定配置测试代理连通性（不改动系统设置）。
func (a *App) TestProxy(s Settings) proxy.TestResult {
	cfg := proxy.Config{
		Host:     s.Host,
		Port:     s.Port,
		Protocol: s.Protocol,
		Bypass:   s.Bypass,
	}
	return proxy.Test(cfg)
}

// TestDirect 测试直连出口，用于和代理结果对比。
func (a *App) TestDirect() proxy.TestResult {
	return proxy.TestDirect()
}

// GetEnvScript 返回终端环境变量脚本内容。
func (a *App) GetEnvScript(s Settings) string {
	cfg := proxy.Config{
		Host:     s.Host,
		Port:     s.Port,
		Protocol: s.Protocol,
		Bypass:   s.Bypass,
	}
	if err := cfg.Normalize(); err != nil {
		return "# 配置不合法：" + err.Error()
	}
	return proxy.EnvScript(cfg)
}
