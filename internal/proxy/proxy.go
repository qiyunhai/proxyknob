// Package proxy 提供跨平台的「系统代理」读写能力。
//
// 三个平台各自用系统原生机制落地：
//   - Windows: 写 HKCU\...\Internet Settings 注册表，并刷新 WinINet 让已运行的程序立即生效
//   - macOS:   调用 networksetup 为所有启用的网络服务设置 Web/SecureWeb/SOCKS 代理
//   - Linux:   GNOME 走 gsettings，KDE 走 kwriteconfig；同时产出终端环境变量脚本
package proxy

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/proxy"
)

// Protocol 代理协议类型。
type Protocol string

const (
	// ProtocolMixed 同一端口同时提供 HTTP 与 SOCKS5（Clash / Mihomo 的 mixed 端口）
	ProtocolMixed Protocol = "mixed"
	// ProtocolHTTP 仅 HTTP / HTTPS 代理
	ProtocolHTTP Protocol = "http"
	// ProtocolSOCKS5 仅 SOCKS5 代理
	ProtocolSOCKS5 Protocol = "socks5"
)

// Valid 判断协议是否受支持。
func (p Protocol) Valid() bool {
	switch p {
	case ProtocolMixed, ProtocolHTTP, ProtocolSOCKS5:
		return true
	}
	return false
}

// Label 返回给用户看的协议名称。
func (p Protocol) Label() string {
	switch p {
	case ProtocolHTTP:
		return "HTTP / HTTPS"
	case ProtocolSOCKS5:
		return "SOCKS5"
	default:
		return "HTTP + SOCKS5 混合"
	}
}

var (
	// ErrEmptyHost 主机名为空
	ErrEmptyHost = errors.New("代理 IP / 主机名不能为空")
	// ErrBadPort 端口非法
	ErrBadPort = errors.New("端口必须是 1 - 65535 之间的整数")
	// ErrBadHost 主机名格式非法
	ErrBadHost = errors.New("代理 IP / 主机名格式不合法")
)

// Config 代理配置。
type Config struct {
	Host     string   `json:"host"`
	Port     int      `json:"port"`
	Protocol Protocol `json:"protocol"`
	Bypass   []string `json:"bypass"`
}

// DefaultBypass 默认的「不走代理」列表：回环地址与局域网网段。
//
// 把局域网放进绕过列表有两个作用：一是访问内网设备不被代理劫持，
// 二是避免访问代理服务器自身（192.168.x.x）时形成回环。
func DefaultBypass() []string {
	return []string{
		"localhost", "127.0.0.1", "::1",
		"*.local",
		"192.168.*", "10.*", "172.16.*", "172.17.*", "172.18.*", "172.19.*",
		"172.20.*", "172.21.*", "172.22.*", "172.23.*", "172.24.*", "172.25.*",
		"172.26.*", "172.27.*", "172.28.*", "172.29.*", "172.30.*", "172.31.*",
		"169.254.*",
	}
}

// Normalize 清洗并校验用户输入，同时补全默认值。
//
// 容忍用户把「http://192.168.1.33:7897」或「192.168.1.33:7897」整段粘进 IP 框。
func (c *Config) Normalize() error {
	c.Host = strings.TrimSpace(c.Host)

	if i := strings.Index(c.Host, "://"); i >= 0 {
		c.Host = c.Host[i+3:]
	}
	c.Host = strings.TrimSuffix(c.Host, "/")
	if i := strings.Index(c.Host, "/"); i >= 0 {
		c.Host = c.Host[:i]
	}

	// 用户在 IP 框里写了 "host:port"
	if h, p, err := net.SplitHostPort(c.Host); err == nil {
		c.Host = h
		if c.Port == 0 {
			if n, e := strconv.Atoi(p); e == nil {
				c.Port = n
			}
		}
	}
	c.Host = strings.Trim(c.Host, "[]")

	if c.Host == "" {
		return ErrEmptyHost
	}
	if strings.ContainsAny(c.Host, " \t\r\n") {
		return ErrBadHost
	}
	if c.Port < 1 || c.Port > 65535 {
		return ErrBadPort
	}
	if !c.Protocol.Valid() {
		c.Protocol = ProtocolMixed
	}
	if len(c.Bypass) == 0 {
		c.Bypass = DefaultBypass()
	} else {
		cleaned := make([]string, 0, len(c.Bypass))
		for _, b := range c.Bypass {
			b = strings.TrimSpace(b)
			if b != "" {
				cleaned = append(cleaned, b)
			}
		}
		if len(cleaned) == 0 {
			c.Bypass = DefaultBypass()
		} else {
			c.Bypass = cleaned
		}
	}
	return nil
}

// Addr 返回 host:port 形式。
func (c Config) Addr() string {
	return net.JoinHostPort(c.Host, strconv.Itoa(c.Port))
}

// State 系统当前代理状态。
type State struct {
	// Backend 实际使用的后端机制描述
	Backend string `json:"backend"`
	// Enabled 系统代理是否处于开启状态
	Enabled bool `json:"enabled"`
	// Host / Port / Protocol 从系统读回的代理服务器信息（可能为空）
	Host     string   `json:"host"`
	Port     int      `json:"port"`
	Protocol Protocol `json:"protocol"`
	// Server 系统里记录的原始代理服务器字段
	Server string `json:"server"`
	// Bypass 绕过列表
	Bypass []string `json:"bypass"`
	// PAC 自动配置脚本地址（Windows 独有）
	PAC string `json:"pac"`
	// Managed 是否由本应用写入
	Managed bool `json:"managed"`
	// Raw 后端返回的原始信息，便于排查
	Raw string `json:"raw"`
}

// Set 把系统代理设置为 cfg。
func Set(cfg Config) error {
	if err := cfg.Normalize(); err != nil {
		return err
	}
	return setSystemProxy(cfg)
}

// Clear 关闭系统代理，恢复直连。
func Clear() error {
	return clearSystemProxy()
}

// Current 读取系统当前代理状态。
func Current() (State, error) {
	st, err := readSystemProxy()
	if err != nil {
		return st, err
	}
	if st.Backend == "" {
		st.Backend = Backend()
	}
	return st, nil
}

// Backend 返回当前平台使用的后端机制名称。
func Backend() string {
	return backendName()
}

// EnvScript 生成终端环境变量脚本（主要给 Linux 用户用，Windows/macOS 的终端同样可用）。
func EnvScript(cfg Config) string {
	noProxy := strings.Join(cfg.Bypass, ",")
	var b strings.Builder
	b.WriteString("# ProxyKnob 生成的终端环境变量\n")
	b.WriteString("# 用法：source 这个文件，或把内容追加到 ~/.bashrc / ~/.zshrc\n")
	b.WriteString("# 恢复直连：unset http_proxy https_proxy all_proxy no_proxy HTTP_PROXY HTTPS_PROXY ALL_PROXY NO_PROXY\n")

	if cfg.Protocol != ProtocolSOCKS5 {
		httpURL := "http://" + cfg.Addr()
		fmt.Fprintf(&b, "export http_proxy=%q\n", httpURL)
		fmt.Fprintf(&b, "export https_proxy=%q\n", httpURL)
		fmt.Fprintf(&b, "export HTTP_PROXY=%q\n", httpURL)
		fmt.Fprintf(&b, "export HTTPS_PROXY=%q\n", httpURL)
	}
	if cfg.Protocol != ProtocolHTTP {
		socksURL := "socks5://" + cfg.Addr()
		fmt.Fprintf(&b, "export all_proxy=%q\n", socksURL)
		fmt.Fprintf(&b, "export ALL_PROXY=%q\n", socksURL)
	}
	fmt.Fprintf(&b, "export no_proxy=%q\n", noProxy)
	fmt.Fprintf(&b, "export NO_PROXY=%q\n", noProxy)
	return b.String()
}

// ---------------------------------------------------------------------------
// 连通性测试
// ---------------------------------------------------------------------------

// TestResult 一次连通性测试的结果。
type TestResult struct {
	// Target 测试对象描述，例如 "代理 192.168.1.33:7897" / "直连"
	Target string `json:"target"`
	// Reachable 目标是否可达
	Reachable bool `json:"reachable"`
	// LatencyMs 延迟（毫秒），仅在成功时有值
	LatencyMs int64 `json:"latencyMs"`
	// ExitIP 通过该链路访问外网时看到的出口 IP
	ExitIP string `json:"exitIP"`
	// Location 出口 IP 的归属地
	Location string `json:"location"`
	// Stage 失败发生在哪个阶段：tcp / latency / ip
	Stage string `json:"stage"`
	// Error 失败原因，成功时为空
	Error string `json:"error"`
}

var latencyEndpoints = []string{
	"https://www.gstatic.com/generate_204",
	"https://cp.cloudflare.com/generate_204",
	"http://www.msftconnecttest.com/connecttest.txt",
}

var ipEndpoints = []string{
	"https://ipinfo.io/json",
	"https://api.ipify.org?format=json",
	"http://ip-api.com/json/?fields=query,country,region,city",
}

type ipPayload struct {
	IP      string `json:"ip"`
	Query   string `json:"query"`
	Country string `json:"country"`
	Region  string `json:"region"`
	City    string `json:"city"`
}

const testTimeout = 8 * time.Second

func newHTTPClient(cfg Config) (*http.Client, error) {
	base := &http.Transport{
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          4,
		IdleConnTimeout:       15 * time.Second,
		TLSHandshakeTimeout:   testTimeout,
		ExpectContinueTimeout: 2 * time.Second,
	}

	switch cfg.Protocol {
	case ProtocolSOCKS5:
		dialer, err := proxy.SOCKS5("tcp", cfg.Addr(), nil, proxy.Direct)
		if err != nil {
			return nil, fmt.Errorf("创建 SOCKS5 拨号器失败: %w", err)
		}
		base.DialContext = nil
		base.Dial = func(_, addr string) (net.Conn, error) {
			return dialer.Dial("tcp", addr)
		}
	default:
		// mixed 端口同时支持 HTTP 代理，优先按 HTTP 代理用
		u, err := url.Parse("http://" + cfg.Addr())
		if err != nil {
			return nil, fmt.Errorf("代理地址格式错误: %w", err)
		}
		base.Proxy = http.ProxyURL(u)
	}

	return &http.Client{Transport: base, Timeout: testTimeout}, nil
}

// Test 测试经由 cfg 代理能否访问外网，并返回出口 IP。
func Test(cfg Config) TestResult {
	res := TestResult{Target: "代理 " + cfg.Addr()}
	if err := cfg.Normalize(); err != nil {
		res.Stage, res.Error = "config", err.Error()
		return res
	}

	// 阶段一：代理端口 TCP 是否可达
	conn, err := net.DialTimeout("tcp", cfg.Addr(), 4*time.Second)
	if err != nil {
		res.Stage = "tcp"
		res.Error = fmt.Sprintf("无法连接代理端口: %v", err)
		return res
	}
	conn.Close()
	res.Reachable = true

	client, err := newHTTPClient(cfg)
	if err != nil {
		res.Stage, res.Error = "config", err.Error()
		return res
	}

	// 阶段二：经代理访问探测地址，测延迟
	if ms, err := probeLatency(client); err == nil {
		res.LatencyMs = ms
	} else {
		res.Stage = "latency"
		res.Error = err.Error()
		// 延迟探测失败就直接判定失败，不再往下走
		return res
	}

	// 阶段三：查询出口 IP
	ip, loc, err := probeIP(client)
	if err != nil {
		res.Stage = "ip"
		res.Error = fmt.Sprintf("连通正常，但查询出口 IP 失败: %v", err)
		return res
	}
	res.ExitIP, res.Location = ip, loc
	res.Stage = "ok"
	return res
}

// TestDirect 测试不经过任何代理直接访问外网的结果，用于与代理结果对比。
func TestDirect() TestResult {
	res := TestResult{Target: "直连", Reachable: true}
	client := &http.Client{
		Transport: &http.Transport{
			ForceAttemptHTTP2:   true,
			TLSHandshakeTimeout: testTimeout,
			// Proxy 留空 = 不使用任何代理
		},
		Timeout: testTimeout,
	}

	ip, loc, err := probeIP(client)
	if err != nil {
		res.Stage = "ip"
		res.Error = fmt.Sprintf("直连查询出口 IP 失败: %v", err)
		return res
	}
	res.ExitIP, res.Location = ip, loc

	if ms, err := probeLatency(client); err == nil {
		res.LatencyMs = ms
	}
	res.Stage = "ok"
	return res
}

func probeLatency(client *http.Client) (int64, error) {
	var lastErr error
	for _, ep := range latencyEndpoints {
		start := time.Now()
		resp, err := client.Get(ep)
		if err != nil {
			lastErr = err
			continue
		}
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		if resp.StatusCode >= 400 {
			lastErr = fmt.Errorf("%s 返回 HTTP %d", ep, resp.StatusCode)
			continue
		}
		return time.Since(start).Milliseconds(), nil
	}
	if lastErr == nil {
		lastErr = errors.New("所有探测地址均不可用")
	}
	return 0, lastErr
}

func probeIP(client *http.Client) (ip string, location string, err error) {
	var lastErr error
	for _, ep := range ipEndpoints {
		resp, e := client.Get(ep)
		if e != nil {
			lastErr = e
			continue
		}
		body, e := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
		resp.Body.Close()
		if e != nil {
			lastErr = e
			continue
		}
		if resp.StatusCode >= 400 {
			lastErr = fmt.Errorf("%s 返回 HTTP %d", ep, resp.StatusCode)
			continue
		}

		var p ipPayload
		if e := json.Unmarshal(body, &p); e != nil {
			lastErr = fmt.Errorf("%s 返回内容无法解析: %w", ep, e)
			continue
		}
		ip = p.IP
		if ip == "" {
			ip = p.Query
		}
		if ip == "" {
			lastErr = fmt.Errorf("%s 未返回 IP 字段", ep)
			continue
		}
		parts := make([]string, 0, 3)
		for _, s := range []string{p.Country, p.Region, p.City} {
			if s != "" {
				parts = append(parts, s)
			}
		}
		return ip, strings.Join(parts, " "), nil
	}
	if lastErr == nil {
		lastErr = errors.New("所有 IP 查询地址均不可用")
	}
	return "", "", lastErr
}

// parseServerField 解析系统里记录的代理服务器字段。
//
// 兼容两种格式：
//   - "192.168.1.33:7897"（Windows 单地址 / macOS 分字段）
//   - "http=1.2.3.4:80;https=1.2.3.4:80;socks=1.2.3.4:1080"（Windows 多协议）
func parseServerField(server string) (host string, port int, proto Protocol) {
	server = strings.TrimSpace(server)
	if server == "" {
		return "", 0, ""
	}

	if strings.Contains(server, "=") {
		var schemes []string
		for _, seg := range strings.Split(server, ";") {
			seg = strings.TrimSpace(seg)
			if seg == "" {
				continue
			}
			kv := strings.SplitN(seg, "=", 2)
			if len(kv) != 2 {
				continue
			}
			schemes = append(schemes, strings.ToLower(strings.TrimSpace(kv[0])))
			if host == "" {
				if h, p, err := net.SplitHostPort(strings.TrimSpace(kv[1])); err == nil {
					host = h
					port, _ = strconv.Atoi(p)
				}
			}
		}
		hasHTTP := containsAny(schemes, "http", "https")
		hasSocks := containsAny(schemes, "socks", "socks5")
		switch {
		case hasHTTP && hasSocks:
			proto = ProtocolMixed
		case hasSocks:
			proto = ProtocolSOCKS5
		case hasHTTP:
			proto = ProtocolHTTP
		}
		return host, port, proto
	}

	if h, p, err := net.SplitHostPort(server); err == nil {
		n, _ := strconv.Atoi(p)
		return h, n, ProtocolMixed
	}
	return server, 0, ProtocolMixed
}

func containsAny(list []string, targets ...string) bool {
	for _, s := range list {
		for _, t := range targets {
			if s == t {
				return true
			}
		}
	}
	return false
}
