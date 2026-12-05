package main

// RH2API 启动器
//
// 由 Inno Setup 安装包调用，也作为桌面快捷方式的目标：
//   1. 首次运行生成 .env（自动选端口、随机管理员密码）并落一份「首次登录.txt」
//   2. 检查服务是否已在运行，没运行就拉起来并等 /health 就绪
//   3. 首次安装时弹窗告知账号密码，然后打开控制台
//
// 参数：
//   -dir <path>   安装目录（默认 exe 所在目录）
//   -silent       不弹提示框（静默安装 / 开机自启用）

import (
	"crypto/rand"
	"encoding/hex"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const (
	appName   = "RunningHub 反代网关"
	serverExe = "rh2api.exe"
)

var (
	user32      = syscall.NewLazyDLL("user32.dll")
	messageBoxW = user32.NewProc("MessageBoxW")
)

const (
	mbOK        = 0x00000000
	mbIconInfo  = 0x00000040
	mbIconError = 0x00000010
)

func msgBox(text string, flags uintptr) {
	t, _ := syscall.UTF16PtrFromString(text)
	c, _ := syscall.UTF16PtrFromString(appName)
	_, _, _ = messageBoxW.Call(0, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(c)), flags|mbOK)
}

func main() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	dir := flag.String("dir", filepath.Dir(exe), "安装目录")
	silent := flag.Bool("silent", false, "不弹提示框")
	flag.Parse()
	*dir = filepath.Clean(*dir)

	_ = os.MkdirAll(filepath.Join(*dir, "logs"), 0o755)

	envPath := filepath.Join(*dir, ".env")
	fresh := false
	port := "8088"
	user := "admin"
	pass := ""

	if _, err := os.Stat(envPath); err != nil {
		fresh = true
		port = pickPort("8088")
		pass = randomPassword()
		if werr := writeEnv(envPath, *dir, port, user, pass); werr != nil {
			msgBox("写入配置失败：\n"+werr.Error(), mbIconError)
			return
		}
		note := fmt.Sprintf("控制台：http://127.0.0.1:%s\r\n账号：%s\r\n密码：%s\r\n", port, user, pass)
		_ = os.WriteFile(filepath.Join(*dir, "首次登录.txt"), []byte(note), 0o644)
	} else {
		port = parsePort(readEnvValue(envPath, "RH2API_ADDR"))
		if u := readEnvValue(envPath, "RH2API_ADMIN_USER"); u != "" {
			user = u
		}
	}

	url := "http://127.0.0.1:" + port
	if !healthy(port) {
		if serr := startServer(filepath.Join(*dir, serverExe), *dir); serr != nil {
			msgBox("启动服务失败：\n"+serr.Error(), mbIconError)
			return
		}
		if werr := waitHealth(port, 40*time.Second); werr != nil {
			msgBox("服务未在 40 秒内就绪。\n请查看 logs\\start.err.log 排查。", mbIconError)
			return
		}
	}

	if fresh && !*silent {
		msgBox(fmt.Sprintf("安装完成，服务已启动。\n\n控制台：%s\n账号：%s\n密码：%s\n\n密码同时保存在安装目录的「首次登录.txt」。", url, user, pass), mbIconInfo)
	}
	openBrowser(url)
}

func pickPort(preferred string) string {
	base := 8088
	_, _ = fmt.Sscanf(preferred, "%d", &base)
	for p := base; p < base+20; p++ {
		if portFree(p) {
			return fmt.Sprintf("%d", p)
		}
	}
	return preferred
}

// portFree 判断端口是否可用。
// Windows 上一个进程监听 [::]:8088（IPv6 双栈）时，仍然可以成功 bind 127.0.0.1:8088，
// 只靠 bind 会把已占用的端口误判为空闲，所以必须先拨号确认没有服务应答。
func portFree(port int) bool {
	if dialable("tcp", fmt.Sprintf("127.0.0.1:%d", port)) {
		return false
	}
	if dialable("tcp", fmt.Sprintf("[::1]:%d", port)) {
		return false
	}
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return false
	}
	_ = ln.Close()
	return true
}

func dialable(network, addr string) bool {
	c, err := net.DialTimeout(network, addr, 300*time.Millisecond)
	if err != nil {
		return false
	}
	_ = c.Close()
	return true
}

func parsePort(addr string) string {
	addr = strings.TrimSpace(addr)
	if i := strings.LastIndex(addr, ":"); i >= 0 {
		if p := addr[i+1:]; p != "" {
			return p
		}
	}
	if isDigits(addr) {
		return addr
	}
	return "8088"
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func randomPassword() string {
	b := make([]byte, 9)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func writeEnv(path, dir, port, user, pass string) error {
	body := fmt.Sprintf(`# %s 配置（可由安装程序生成，也可手工修改）
RH2API_ADDR=127.0.0.1:%s
RH2API_DATA_DIR=%s
RH2API_WEB_DIR=%s
RH2API_BASE_URL=https://www.runninghub.cn
RH2API_WEBAPP_ID=2099427470494662657
RH2API_WORKERS=2
RH2API_SUBMIT_GAP_SEC=3
RH2API_UPLOAD_KEEP_HOURS=24
RH2API_POLL_AUTH=apikey
RH2API_SUBMIT_MODE=webapp
RH2API_ADMIN_USER=%s
RH2API_ADMIN_PASSWORD=%s
`, appName, port, filepath.Join(dir, "data"), filepath.Join(dir, "web", "dist"), user, pass)
	return os.WriteFile(path, []byte(body), 0o600)
}

func readEnvValue(path, key string) string {
	raw, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, key+"=") {
			return strings.TrimSpace(strings.TrimPrefix(line, key+"="))
		}
	}
	return ""
}

func healthy(port string) bool {
	client := &http.Client{Timeout: 1500 * time.Millisecond}
	res, err := client.Get(fmt.Sprintf("http://127.0.0.1:%s/health", port))
	if err != nil {
		return false
	}
	_ = res.Body.Close()
	return res.StatusCode == http.StatusOK
}

func startServer(exePath, dir string) error {
	logPath := filepath.Join(dir, "logs", "start.err.log")
	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		logFile = nil
	}
	cmd := exec.Command(exePath)
	cmd.Dir = dir
	if logFile != nil {
		cmd.Stdout = logFile
		cmd.Stderr = logFile
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: 0x08000000, // CREATE_NO_WINDOW
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() {
		_ = cmd.Wait()
		if logFile != nil {
			_ = logFile.Close()
		}
	}()
	return nil
}

func waitHealth(port string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	client := &http.Client{Timeout: 2 * time.Second}
	for time.Now().Before(deadline) {
		res, err := client.Get(fmt.Sprintf("http://127.0.0.1:%s/health", port))
		if err == nil {
			_ = res.Body.Close()
			if res.StatusCode == http.StatusOK {
				return nil
			}
		}
		time.Sleep(600 * time.Millisecond)
	}
	return fmt.Errorf("health timeout")
}

func openBrowser(url string) {
	_ = exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
}