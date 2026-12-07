//go:build !linux

package proxy

// EnvScriptPath 在非 Linux 平台返回空字符串：
// 那里系统代理本身就能覆盖浏览器与多数应用，无需额外的环境变量脚本。
func EnvScriptPath() string { return "" }
