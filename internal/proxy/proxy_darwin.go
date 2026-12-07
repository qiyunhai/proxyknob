//go:build darwin

package proxy

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

func backendName() string {
	return "macOS networksetup（所有已启用网络服务）"
}

// listNetworkServices 返回所有已启用的网络服务名。
//
// networksetup -listallnetworkservices 的输出格式：
//
//	An asterisk (*) denotes that a network service is disabled.
//	Wi-Fi
//	*Bluetooth PAN
//	Ethernet
//
// 第一行是说明文字，以 * 开头的表示该服务被禁用，两类都要跳过。
func listNetworkServices() ([]string, error) {
	out, err := exec.Command("networksetup", "-listallnetworkservices").Output()
	if err != nil {
		return nil, fmt.Errorf("执行 networksetup -listallnetworkservices 失败: %w", err)
	}

	var services []string
	lines := strings.Split(string(out), "\n")
	for i, line := range lines {
		line = strings.TrimSpace(line)
		if i == 0 || line == "" {
			continue
		}
		if strings.HasPrefix(line, "*") {
			continue
		}
		services = append(services, line)
	}
	if len(services) == 0 {
		return nil, fmt.Errorf("未找到任何已启用的网络服务")
	}
	return services, nil
}

func run(args ...string) error {
	cmd := exec.Command(args[0], args[1:]...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			return fmt.Errorf("%s %s 失败: %w", args[0], strings.Join(args[1:], " "), err)
		}
		return fmt.Errorf("%s %s 失败: %s", args[0], strings.Join(args[1:], " "), msg)
	}
	return nil
}

func setSystemProxy(cfg Config) error {
	services, err := listNetworkServices()
	if err != nil {
		return err
	}

	port := strconv.Itoa(cfg.Port)
	var errs []string

	for _, svc := range services {
		// 各协议分别设置
		if cfg.Protocol != ProtocolSOCKS5 {
			if err := run("networksetup", "-setwebproxy", svc, cfg.Host, port); err != nil {
				errs = append(errs, err.Error())
				continue
			}
			if err := run("networksetup", "-setsecurewebproxy", svc, cfg.Host, port); err != nil {
				errs = append(errs, err.Error())
				continue
			}
		}
		if cfg.Protocol != ProtocolHTTP {
			if err := run("networksetup", "-setsocksfirewallproxy", svc, cfg.Host, port); err != nil {
				errs = append(errs, err.Error())
				continue
			}
		}

		// 绕过列表
		if len(cfg.Bypass) > 0 {
			args := append([]string{"-setproxybypassdomains", svc}, cfg.Bypass...)
			if err := run(append([]string{"networksetup"}, args...)...); err != nil {
				errs = append(errs, err.Error())
			}
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("部分网络服务设置失败: %s", strings.Join(errs, "; "))
	}
	return nil
}

func clearSystemProxy() error {
	services, err := listNetworkServices()
	if err != nil {
		return err
	}

	var errs []string
	for _, svc := range services {
		for _, flag := range []string{
			"-setwebproxystate", "-setsecurewebproxystate", "-setsocksfirewallproxystate",
		} {
			if err := run("networksetup", flag, svc, "off"); err != nil {
				errs = append(errs, err.Error())
			}
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("部分网络服务关闭代理失败: %s", strings.Join(errs, "; "))
	}
	return nil
}

func readSystemProxy() (State, error) {
	st := State{Backend: backendName()}

	// scutil --proxy 输出的是当前生效的系统代理配置，比逐个服务查询更直接。
	out, err := exec.Command("scutil", "--proxy").Output()
	if err != nil {
		return st, fmt.Errorf("执行 scutil --proxy 失败: %w", err)
	}
	raw := string(out)
	st.Raw = strings.TrimSpace(raw)

	kv := map[string]string{}
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		idx := strings.Index(line, ":")
		if idx < 0 {
			continue
		}
		kv[strings.TrimSpace(line[:idx])] = strings.TrimSpace(line[idx+1:])
	}

	httpEnable := kv["HTTPEnable"] == "1"
	httpsEnable := kv["HTTPSEnable"] == "1"
	socksEnable := kv["SOCKSEnable"] == "1"

	st.Enabled = httpEnable || httpsEnable || socksEnable
	if !st.Enabled {
		return st, nil
	}

	switch {
	case socksEnable && (httpEnable || httpsEnable):
		st.Protocol = ProtocolMixed
		st.Host, st.Port = kv["SOCKSProxy"], atoiSafe(kv["SOCKSPort"])
	case socksEnable:
		st.Protocol = ProtocolSOCKS5
		st.Host, st.Port = kv["SOCKSProxy"], atoiSafe(kv["SOCKSPort"])
	default:
		st.Protocol = ProtocolHTTP
		st.Host, st.Port = kv["HTTPProxy"], atoiSafe(kv["HTTPPort"])
	}
	st.Server = fmt.Sprintf("%s:%d", st.Host, st.Port)

	if v, ok := kv["ExceptionsList"]; ok {
		st.Bypass = parseExceptionsList(v, raw)
	}
	return st, nil
}

// parseExceptionsList 从 scutil 输出里提取 ExceptionsList 数组元素。
//
// scutil 的数组是如下多行格式：
//
//	ExceptionsList : <array> {
//	  0 : localhost
//	  1 : 127.0.0.1
//	}
func parseExceptionsList(_, raw string) []string {
	var out []string
	inArray := false
	for _, line := range strings.Split(raw, "\n") {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "ExceptionsList") {
			inArray = true
			continue
		}
		if inArray {
			if t == "}" {
				break
			}
			idx := strings.Index(t, ":")
			if idx < 0 {
				continue
			}
			if v := strings.TrimSpace(t[idx+1:]); v != "" {
				out = append(out, v)
			}
		}
	}
	return out
}

func atoiSafe(s string) int {
	n, _ := strconv.Atoi(strings.TrimSpace(s))
	return n
}
