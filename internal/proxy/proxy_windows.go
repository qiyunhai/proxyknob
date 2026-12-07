//go:build windows

package proxy

import (
	"fmt"
	"strconv"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows/registry"
)

const internetSettingsPath = `Software\Microsoft\Windows\CurrentVersion\Internet Settings`

func backendName() string {
	return "Windows 注册表（Internet Settings + WinINet 刷新）"
}

func openKey() (registry.Key, error) {
	k, err := registry.OpenKey(registry.CURRENT_USER, internetSettingsPath, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return 0, fmt.Errorf("打开注册表 %s 失败: %w", internetSettingsPath, err)
	}
	return k, nil
}

func setSystemProxy(cfg Config) error {
	k, err := openKey()
	if err != nil {
		return err
	}
	defer k.Close()

	// 关掉 PAC 自动配置，否则它会覆盖手动代理
	if err := k.DeleteValue("AutoConfigURL"); err != nil && err != registry.ErrNotExist {
		return fmt.Errorf("清除 AutoConfigURL 失败: %w", err)
	}

	// 按协议拼 ProxyServer。mixed 端口（Clash 7897）同时支持 HTTP 与 SOCKS5，
	// 写成单地址让 WinINet 对所有协议统一走它，兼容性最好。
	var server string
	switch cfg.Protocol {
	case ProtocolHTTP:
		server = fmt.Sprintf("http=%s;https=%s", cfg.Addr(), cfg.Addr())
	case ProtocolSOCKS5:
		server = fmt.Sprintf("socks=%s", cfg.Addr())
	default:
		server = cfg.Addr()
	}

	if err := k.SetStringValue("ProxyServer", server); err != nil {
		return fmt.Errorf("写入 ProxyServer 失败: %w", err)
	}

	// ProxyOverride 用分号分隔，<local> 表示跳过所有不带点的主机名
	override := strings.Join(cfg.Bypass, ";") + ";<local>"
	if err := k.SetStringValue("ProxyOverride", override); err != nil {
		return fmt.Errorf("写入 ProxyOverride 失败: %w", err)
	}

	if err := k.SetDWordValue("ProxyEnable", 1); err != nil {
		return fmt.Errorf("写入 ProxyEnable 失败: %w", err)
	}

	return refreshWinINet()
}

func clearSystemProxy() error {
	k, err := openKey()
	if err != nil {
		return err
	}
	defer k.Close()

	if err := k.SetDWordValue("ProxyEnable", 0); err != nil {
		return fmt.Errorf("写入 ProxyEnable 失败: %w", err)
	}
	// 保留 ProxyServer / ProxyOverride 的值不动，只把开关关掉，
	// 这样别的代理软件再开启时还能沿用原来的配置。
	for _, name := range []string{"AutoConfigURL"} {
		if err := k.DeleteValue(name); err != nil && err != registry.ErrNotExist {
			return fmt.Errorf("清除 %s 失败: %w", name, err)
		}
	}

	return refreshWinINet()
}

func readSystemProxy() (State, error) {
	st := State{Backend: backendName()}

	k, err := openKey()
	if err != nil {
		return st, err
	}
	defer k.Close()

	if v, _, err := k.GetIntegerValue("ProxyEnable"); err == nil {
		st.Enabled = v != 0
	}
	if v, _, err := k.GetStringValue("ProxyServer"); err == nil {
		st.Server = v
	}
	if v, _, err := k.GetStringValue("ProxyOverride"); err == nil {
		st.Bypass = splitAndTrim(v, ";")
	}
	if v, _, err := k.GetStringValue("AutoConfigURL"); err == nil {
		st.PAC = v
		// 有 PAC 时系统实际走的是自动配置脚本
		if v != "" {
			st.Raw = "检测到 PAC 自动配置脚本: " + v
		}
	}

	host, port, proto := parseServerField(st.Server)
	st.Host, st.Port, st.Protocol = host, port, proto
	return st, nil
}

func splitAndTrim(s, sep string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, sep)
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// ---------------------------------------------------------------------------
// WinINet 刷新
// ---------------------------------------------------------------------------
//
// 只写注册表的话，已经在运行的浏览器 / 客户端不会立刻感知代理变化。
// 调用 InternetSetOption 广播设置变更并刷新连接，让改动即时生效。

var (
	modwininet             = syscall.NewLazyDLL("wininet.dll")
	procInternetSetOptionW = modwininet.NewProc("InternetSetOptionW")
)

const (
	internetOptionRefresh         = 37
	internetOptionSettingsChanged = 39
	internetOptionProxySettingChange = 95
)

func refreshWinINet() error {
	for _, opt := range []uintptr{
		internetOptionSettingsChanged,
		internetOptionRefresh,
		internetOptionProxySettingChange,
	} {
		ret, _, err := procInternetSetOptionW.Call(0, opt, 0, 0)
		if ret == 0 {
			return fmt.Errorf("InternetSetOption(%d) 刷新系统代理失败: %v", opt, err)
		}
	}
	return nil
}

// keep unsafe imported for future struct-based InternetSetOption usage
var _ = unsafe.Sizeof(0)

// portString 便于在错误信息里展示端口
func portString(p int) string { return strconv.Itoa(p) }
