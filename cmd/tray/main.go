//go:build windows

package main

// RH2API 托盘管理器
//
// 常驻系统托盘，替代原来的控制台启动器：
//   1. 首次运行生成 .env（自动选端口）并拉起服务
//   2. 托盘图标反映服务是否在跑，悬浮显示地址
//   3. 菜单提供打开控制台 / 启动 / 停止 / 看日志 / 开机自启 / 退出
//
// 参数：
//   -dir <path>   安装目录（默认 exe 所在目录）
//   -no-open      启动后不自动打开浏览器（静默场景）

import (
	"bytes"
	_ "embed"
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/getlantern/systray"
)

// 应用图标：正常态用于服务运行中，灰度态用于已停止。
//
//go:embed icon.ico
var iconOn []byte

//go:embed icon-off.ico
var iconOff []byte

const (
	appName    = "RunningHub 反代网关"
	serverExe  = "rh2api.exe"
	healthPoll = 3 * time.Second
)

type app struct {
	dir     string
	addr    string
	noOpen  bool
	openMu  sync.Mutex
	started bool
}

func main() {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	dir := flag.String("dir", filepath.Dir(exe), "安装目录")
	noOpen := flag.Bool("no-open", false, "启动后不打开浏览器")
	flag.Parse()

	a := &app{dir: filepath.Clean(*dir), noOpen: *noOpen}
	systray.Run(a.onReady, func() {})
}

func (a *app) onReady() {
	systray.SetIcon(iconOff)
	systray.SetTooltip(appName + " · 启动中")
	systray.SetTitle("")

	mStatus := systray.AddMenuItem("状态：启动中", "服务运行状态")
	mStatus.Disable()
	systray.AddSeparator()
	mOpen := systray.AddMenuItem("打开控制台", "在浏览器中打开控制台")
	mStart := systray.AddMenuItem("启动服务", "启动本地服务")
	mStop := systray.AddMenuItem("停止服务", "停止本地服务")
	systray.AddSeparator()
	mLog := systray.AddMenuItem("查看运行日志", "打开 logs\\start.err.log")
	mDir := systray.AddMenuItem("打开安装目录", "在资源管理器中打开")
	mAuto := systray.AddMenuItemCheckbox("开机自动启动", "登录 Windows 后自动运行管理器", autoStartEnabled())
	systray.AddSeparator()
	mQuit := systray.AddMenuItem("退出管理器", "只退出托盘，不停止服务")

	go a.guard(mStatus, mOpen, mStart, mStop)
	go a.watch()

	go func() {
		for {
			select {
			case <-mOpen.ClickedCh:
				a.openConsole(true)
			case <-mStart.ClickedCh:
				a.startService()
			case <-mStop.ClickedCh:
				a.stopService()
			case <-mLog.ClickedCh:
				openWith("notepad.exe", filepath.Join(a.dir, "logs", "start.err.log"))
			case <-mDir.ClickedCh:
				openWith("explorer.exe", a.dir)
			case <-mAuto.ClickedCh:
				if mAuto.Checked() {
					mAuto.Uncheck()
					setAutoStart(false)
				} else {
					mAuto.Check()
					setAutoStart(true)
				}
			case <-mQuit.ClickedCh:
				systray.Quit()
				return
			}
		}
	}()
}

// watch 首次初始化：没有 .env 就生成，服务没起来就拉起来。
func (a *app) watch() {
	a.ensureEnv()
	if !a.healthy() {
		a.startService()
	}
	if !a.noOpen {
		// 首次运行总是把浏览器带到登录页：没有管理员时那里就是「创建管理员」。
		a.openConsole(false)
	}
}

func (a *app) ensureEnv() {
	envPath := filepath.Join(a.dir, ".env")
	_ = os.MkdirAll(filepath.Join(a.dir, "logs"), 0o755)

	if _, err := os.Stat(envPath); err == nil {
		a.addr = parseAddr(readEnvValue(envPath, "RH2API_ADDR"))
		return
	}

	port := pickPort(8088)
	a.addr = fmt.Sprintf("127.0.0.1:%d", port)
	body := fmt.Sprintf(`# %s 配置（首次运行自动生成，可手工修改）
RH2API_ADDR=%s
RH2API_DATA_DIR=%s
RH2API_WEB_DIR=%s
RH2API_BASE_URL=https://www.runninghub.cn
RH2API_WEBAPP_ID=2099427470494662657
RH2API_WORKERS=2
RH2API_SUBMIT_GAP_SEC=3
RH2API_UPLOAD_KEEP_HOURS=24
RH2API_POLL_AUTH=apikey
RH2API_SUBMIT_MODE=webapp
# 管理员账号在控制台首次打开时创建，这里不再预设密码
RH2API_ADMIN_USER=admin
`, appName, a.addr, filepath.Join(a.dir, "data"), filepath.Join(a.dir, "web", "dist"))
	_ = os.WriteFile(envPath, []byte(body), 0o600)
}

func (a *app) url() string {
	return "http://" + a.addr
}

func (a *app) healthy() bool {
	if a.addr == "" {
		return false
	}
	c := &http.Client{Timeout: 1500 * time.Millisecond}
	res, err := c.Get(a.url() + "/health")
	if err != nil {
		return false
	}
	_ = res.Body.Close()
	return res.StatusCode == http.StatusOK
}

func (a *app) openConsole(ensure bool) {
	if ensure && !a.healthy() {
		a.startService()
		waitHealth(a.addr, 20*time.Second)
	}
	openWith("rundll32.exe", "url.dll,FileProtocolHandler", a.url())
}

func (a *app) startService() {
	a.openMu.Lock()
	defer a.openMu.Unlock()
	if a.healthy() {
		return
	}
	exePath := filepath.Join(a.dir, serverExe)
	logPath := filepath.Join(a.dir, "logs", "start.err.log")
	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		logFile = nil
	}
	cmd := exec.Command(exePath)
	cmd.Dir = a.dir
	if logFile != nil {
		cmd.Stdout = logFile
		cmd.Stderr = logFile
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	if err := cmd.Start(); err != nil {
		if logFile != nil {
			_ = logFile.Close()
		}
		return
	}
	a.started = true
	go func() {
		_ = cmd.Wait()
		if logFile != nil {
			_ = logFile.Close()
		}
	}()
}

// stopService 只结束本安装目录下的 rh2api.exe，避免误杀别的实例。
func (a *app) stopService() {
	script := "Get-Process rh2api -ErrorAction SilentlyContinue | " +
		"Where-Object { $_.Path -and $_.Path.StartsWith('" + psQuote(a.dir) + "\\',[System.StringComparison]::OrdinalIgnoreCase) } | " +
		"Stop-Process -Force"
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-WindowStyle", "Hidden", "-Command", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	_ = cmd.Run()
}

// guard 轮询健康状态并同步托盘图标、提示文字和菜单可用性。
func (a *app) guard(status, open, start, stop *systray.MenuItem) {
	known := -1
	for {
		up := a.healthy()
		cur := 0
		if up {
			cur = 1
		}
		if cur != known {
			known = cur
			if up {
				systray.SetIcon(iconOn)
				systray.SetTooltip(appName + "\n运行中 · " + a.addr)
				status.SetTitle("状态：运行中 · " + a.addr)
				open.Enable()
				start.Disable()
				stop.Enable()
			} else {
				systray.SetIcon(iconOff)
				systray.SetTooltip(appName + "\n已停止")
				status.SetTitle("状态：已停止")
				open.Disable()
				start.Enable()
				stop.Disable()
			}
		}
		time.Sleep(healthPoll)
	}
}

// ---------- 辅助 ----------

func parseAddr(v string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return "127.0.0.1:8088"
	}
	if strings.HasPrefix(v, ":") {
		return "127.0.0.1" + v
	}
	if !strings.Contains(v, ":") {
		return "127.0.0.1:" + v
	}
	return v
}

func pickPort(base int) int {
	for p := base; p < base+20; p++ {
		if portFree(p) {
			return p
		}
	}
	return base
}

// portFree 先拨号再绑定：Windows 上监听 [::]:8088 时仍能 bind 127.0.0.1:8088。
func portFree(port int) bool {
	if dialable(fmt.Sprintf("127.0.0.1:%d", port)) || dialable(fmt.Sprintf("[::1]:%d", port)) {
		return false
	}
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return false
	}
	_ = ln.Close()
	return true
}

func dialable(addr string) bool {
	c, err := net.DialTimeout("tcp", addr, 300*time.Millisecond)
	if err != nil {
		return false
	}
	_ = c.Close()
	return true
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

func waitHealth(addr string, timeout time.Duration) {
	deadline := time.Now().Add(timeout)
	c := &http.Client{Timeout: 2 * time.Second}
	for time.Now().Before(deadline) {
		res, err := c.Get("http://" + addr + "/health")
		if err == nil {
			_ = res.Body.Close()
			if res.StatusCode == http.StatusOK {
				return
			}
		}
		time.Sleep(500 * time.Millisecond)
	}
}

func openWith(exe string, args ...string) {
	cmd := exec.Command(exe, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	_ = cmd.Start()
}

func psQuote(p string) string {
	return strings.ReplaceAll(p, "'", "''")
}

func autoStartEnabled() bool {
	out, err := exec.Command("reg", "query", `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`, "/v", "RH2API").Output()
	return err == nil && bytes.Contains(out, []byte("RH2API"))
}

func setAutoStart(on bool) {
	if on {
		exe, err := os.Executable()
		if err != nil {
			return
		}
		_ = exec.Command("reg", "add", `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`,
			"/v", "RH2API", "/t", "REG_SZ", "/d", fmt.Sprintf("\"%s\" -no-open", exe), "/f").Run()
		return
	}
	_ = exec.Command("reg", "delete", `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`, "/v", "RH2API", "/f").Run()
}
