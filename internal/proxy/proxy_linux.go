//go:build linux

package proxy

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// desktopEnv 描述当前桌面环境用哪种机制落地系统代理。
type desktopEnv struct {
	// Kind: gnome / kde / none
	Kind string
	// Tool 实际使用的命令行工具
	Tool string
}

func backendName() string {
	de := detectDesktop()
	switch de.Kind {
	case "gnome":
		return "Linux gsettings（GNOME / 兼容 gsettings 的桌面）"
	case "kde":
		return "Linux kwriteconfig（KDE Plasma）"
	default:
		return "Linux（未检测到桌面环境，仅生成终端环境变量）"
	}
}

func detectDesktop() desktopEnv {
	// KDE 优先判断：Plasma 的 kioslaverc 是 KDE 系应用的权威配置
	if tool := firstExisting("kwriteconfig6", "kwriteconfig5"); tool != "" {
		if strings.Contains(strings.ToLower(os.Getenv("XDG_CURRENT_DESKTOP")), "kde") ||
			strings.Contains(strings.ToLower(os.Getenv("DESKTOP_SESSION")), "plasma") {
			return desktopEnv{Kind: "kde", Tool: tool}
		}
	}
	if _, err := exec.LookPath("gsettings"); err == nil {
		return desktopEnv{Kind: "gnome", Tool: "gsettings"}
	}
	if tool := firstExisting("kwriteconfig6", "kwriteconfig5"); tool != "" {
		return desktopEnv{Kind: "kde", Tool: tool}
	}
	return desktopEnv{Kind: "none"}
}

func firstExisting(names ...string) string {
	for _, n := range names {
		if _, err := exec.LookPath(n); err == nil {
			return n
		}
	}
	return ""
}

func gsettingsSet(schema, key, value string) error {
	cmd := exec.Command("gsettings", "set", schema, key, value)
	out, err := cmd.CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			return fmt.Errorf("gsettings set %s %s 失败: %w", schema, key, err)
		}
		return fmt.Errorf("gsettings set %s %s 失败: %s", schema, key, msg)
	}
	return nil
}

func gsettingsGet(schema, key string) (string, error) {
	out, err := exec.Command("gsettings", "get", schema, key).Output()
	if err != nil {
		return "", fmt.Errorf("gsettings get %s %s 失败: %w", schema, key, err)
	}
	return strings.TrimSpace(string(out)), nil
}

// unquote 去掉 gsettings 输出里的引号：'manual' -> manual
func unquote(s string) string {
	s = strings.TrimSpace(s)
	if len(s) >= 2 {
		if (s[0] == '\'' && s[len(s)-1] == '\'') || (s[0] == '"' && s[len(s)-1] == '"') {
			return s[1 : len(s)-1]
		}
	}
	return s
}

// gsettingsListToGo 把 "['a', 'b']" 解析成 []string
func gsettingsListToGo(s string) []string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "[")
	s = strings.TrimSuffix(s, "]")
	var out []string
	for _, p := range strings.Split(s, ",") {
		if v := unquote(p); v != "" {
			out = append(out, v)
		}
	}
	return out
}

// goToGsettingsList 把 []string 转成 gsettings 需要的 "['a', 'b']"
func goToGsettingsList(items []string) string {
	quoted := make([]string, 0, len(items))
	for _, it := range items {
		quoted = append(quoted, "'"+strings.ReplaceAll(it, "'", "")+"'")
	}
	return "[" + strings.Join(quoted, ", ") + "]"
}

func setSystemProxy(cfg Config) error {
	de := detectDesktop()
	switch de.Kind {
	case "gnome":
		if err := setGnomeProxy(cfg); err != nil {
			return err
		}
	case "kde":
		if err := setKdeProxy(de.Tool, cfg); err != nil {
			return err
		}
	default:
		return fmt.Errorf("未检测到 GNOME / KDE 桌面环境，无法设置系统代理；请使用下方「终端环境变量」方式")
	}
	// 无论哪种桌面，都写一份环境变量脚本供终端使用
	writeEnvScript(cfg)
	return nil
}

func clearSystemProxy() error {
	de := detectDesktop()
	switch de.Kind {
	case "gnome":
		// 恢复为 none 即直连
		if err := gsettingsSet("org.gnome.system.proxy", "mode", "'none'"); err != nil {
			return err
		}
	case "kde":
		if err := setKdeProxyType(de.Tool, 0); err != nil {
			return err
		}
	default:
		return fmt.Errorf("未检测到 GNOME / KDE 桌面环境，无需关闭系统代理")
	}
	writeEnvScript(Config{}) // 写出「清空环境变量」的脚本
	return nil
}

func readSystemProxy() (State, error) {
	st := State{Backend: backendName()}
	de := detectDesktop()

	switch de.Kind {
	case "gnome":
		mode, err := gsettingsGet("org.gnome.system.proxy", "mode")
		if err != nil {
			return st, err
		}
		mode = unquote(mode)
		st.Raw = "mode=" + mode
		if mode != "manual" {
			return st, nil
		}
		st.Enabled = true

		host, _ := gsettingsGet("org.gnome.system.proxy.http", "host")
		portStr, _ := gsettingsGet("org.gnome.system.proxy.http", "port")
		socksHost, _ := gsettingsGet("org.gnome.system.proxy.socks", "host")
		socksPort, _ := gsettingsGet("org.gnome.system.proxy.socks", "port")

		host, socksHost = unquote(host), unquote(socksHost)
		port, _ := strconv.Atoi(unquote(portStr))
		sPort, _ := strconv.Atoi(unquote(socksPort))

		switch {
		case socksHost != "" && host != "":
			st.Protocol = ProtocolMixed
		case socksHost != "":
			st.Protocol = ProtocolSOCKS5
			host, port = socksHost, sPort
		default:
			st.Protocol = ProtocolHTTP
		}
		st.Host, st.Port = host, port
		st.Server = fmt.Sprintf("%s:%d", host, port)

		if list, err := gsettingsGet("org.gnome.system.proxy", "ignore-hosts"); err == nil {
			st.Bypass = gsettingsListToGo(list)
		}
		return st, nil

	case "kde":
		typ, err := kdeReadKey(de.Tool, "ProxyType")
		if err != nil {
			return st, err
		}
		st.Raw = "ProxyType=" + typ
		// KDE ProxyType: 0=直连 1=手动 2=PAC 3=环境变量 4=系统
		if typ != "1" {
			return st, nil
		}
		st.Enabled = true
		httpProxy, _ := kdeReadKey(de.Tool, "httpProxy")
		socksProxy, _ := kdeReadKey(de.Tool, "socksProxy")
		st.Host, st.Port, st.Protocol = parseKdeProxyValue(httpProxy)
		if st.Host == "" && socksProxy != "" {
			st.Host, st.Port, st.Protocol = parseKdeProxyValue(socksProxy)
			st.Protocol = ProtocolSOCKS5
		}
		st.Server = fmt.Sprintf("%s:%d", st.Host, st.Port)
		if np, err := kdeReadKey(de.Tool, "NoProxyFor"); err == nil && np != "" {
			st.Bypass = strings.Split(np, ",")
		}
		return st, nil
	}
	return st, nil
}

// ---------------------------------------------------------------------------
// GNOME
// ---------------------------------------------------------------------------

func setGnomeProxy(cfg Config) error {
	port := strconv.Itoa(cfg.Port)

	if cfg.Protocol != ProtocolSOCKS5 {
		if err := gsettingsSet("org.gnome.system.proxy.http", "host", "'"+cfg.Host+"'"); err != nil {
			return err
		}
		if err := gsettingsSet("org.gnome.system.proxy.http", "port", port); err != nil {
			return err
		}
		if err := gsettingsSet("org.gnome.system.proxy.https", "host", "'"+cfg.Host+"'"); err != nil {
			return err
		}
		if err := gsettingsSet("org.gnome.system.proxy.https", "port", port); err != nil {
			return err
		}
	}
	if cfg.Protocol != ProtocolHTTP {
		if err := gsettingsSet("org.gnome.system.proxy.socks", "host", "'"+cfg.Host+"'"); err != nil {
			return err
		}
		if err := gsettingsSet("org.gnome.system.proxy.socks", "port", port); err != nil {
			return err
		}
	}
	if err := gsettingsSet("org.gnome.system.proxy", "ignore-hosts", goToGsettingsList(cfg.Bypass)); err != nil {
		return err
	}
	// mode 必须最后设置：先设好各协议地址，再切到 manual，避免中间态
	return gsettingsSet("org.gnome.system.proxy", "mode", "'manual'")
}

// ---------------------------------------------------------------------------
// KDE
// ---------------------------------------------------------------------------

const kdeGroup = "Proxy Settings"

func kdeWriteKey(tool, key, value string) error {
	cmd := exec.Command(tool, "--file", "kioslaverc", "--group", kdeGroup, "--key", key, value)
	out, err := cmd.CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			return fmt.Errorf("%s 写 %s 失败: %w", tool, key, err)
		}
		return fmt.Errorf("%s 写 %s 失败: %s", tool, key, msg)
	}
	return nil
}

func kdeReadKey(tool, key string) (string, error) {
	out, err := exec.Command(tool, "--file", "kioslaverc", "--group", kdeGroup, "--key", key).Output()
	if err != nil {
		return "", nil // 键不存在时 kwriteconfig 返回空
	}
	return strings.TrimSpace(string(out)), nil
}

func setKdeProxyType(tool string, t int) error {
	if err := kdeWriteKey(tool, "ProxyType", strconv.Itoa(t)); err != nil {
		return err
	}
	// 通知 KIO 重新加载配置
	if dbus, err := exec.LookPath("dbus-send"); err == nil {
		_ = exec.Command(dbus,
			"--type=signal", "--dest=org.kde.KWin", "/KWin",
			"org.kde.KWin.reloadConfig",
		).Run()
	}
	return nil
}

func setKdeProxy(tool string, cfg Config) error {
	if cfg.Protocol != ProtocolSOCKS5 {
		v := fmt.Sprintf("%s %d", cfg.Host, cfg.Port)
		if err := kdeWriteKey(tool, "httpProxy", v); err != nil {
			return err
		}
		if err := kdeWriteKey(tool, "httpsProxy", v); err != nil {
			return err
		}
		if err := kdeWriteKey(tool, "ftpProxy", v); err != nil {
			return err
		}
	}
	if cfg.Protocol != ProtocolHTTP {
		if err := kdeWriteKey(tool, "socksProxy", fmt.Sprintf("%s %d", cfg.Host, cfg.Port)); err != nil {
			return err
		}
	}
	if err := kdeWriteKey(tool, "NoProxyFor", strings.Join(cfg.Bypass, ",")); err != nil {
		return err
	}
	return setKdeProxyType(tool, 1)
}

// parseKdeProxyValue 解析 KDE 的 "host port" 格式
func parseKdeProxyValue(v string) (host string, port int, proto Protocol) {
	fields := strings.Fields(strings.TrimSpace(v))
	if len(fields) == 0 {
		return "", 0, ""
	}
	host = fields[0]
	if len(fields) > 1 {
		port, _ = strconv.Atoi(fields[1])
	}
	return host, port, ProtocolHTTP
}

// ---------------------------------------------------------------------------
// 终端环境变量脚本
// ---------------------------------------------------------------------------

// envScriptPath 返回终端环境变量脚本的存放路径。
func envScriptPath() string {
	dir, err := os.UserConfigDir()
	if err != nil {
		home, _ := os.UserHomeDir()
		dir = filepath.Join(home, ".config")
	}
	return filepath.Join(dir, "proxyknob", "proxy-env.sh")
}

// writeEnvScript 写出终端环境变量脚本。cfg 为空值时写出「清空」版本。
func writeEnvScript(cfg Config) {
	path := envScriptPath()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return
	}

	var content string
	if cfg.Host == "" || cfg.Port == 0 {
		content = "# ProxyKnob：直连模式（无代理）\n" +
			"# 用法：source 这个文件，或把内容追加到 ~/.bashrc / ~/.zshrc\n" +
			"unset http_proxy https_proxy all_proxy ftp_proxy no_proxy\n" +
			"unset HTTP_PROXY HTTPS_PROXY ALL_PROXY FTP_PROXY NO_PROXY\n"
	} else {
		content = EnvScript(cfg)
	}
	_ = os.WriteFile(path, []byte(content), 0o644)
}

// EnvScriptPath 供前端展示脚本位置。
func EnvScriptPath() string { return envScriptPath() }
