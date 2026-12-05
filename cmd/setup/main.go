package main

// RunningHub 反代网关 安装器
//
// 目标：双击即装即用，不依赖 Go / Node / PowerShell 脚本。
// 安装器把 payload 里的 rh2api.exe 和 web/dist 释放到安装目录，
// 首次安装生成 .env（随机管理员密码），启动服务并打开控制台。
//
// 用法：
//   RH2API-Setup.exe              交互安装
//   RH2API-Setup.exe -silent      静默安装（全默认值）
//   RH2API-Setup.exe -uninstall   卸载（停进程、删目录、清自启与快捷方式）
//   -dir <path>                   指定安装目录
//   -no-launch                    装完不启动

import (
	"bufio"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

//go:embed all:payload
var payload embed.FS

const (
	appName  = "RH2API"
	appTitle = "RunningHub 反代网关"
	envFile  = ".env"
	exeName  = "rh2api.exe"
)

var (
	kernel32           = syscall.NewLazyDLL("kernel32.dll")
	setConsoleOutputCP = kernel32.NewProc("SetConsoleOutputCP")
)

func main() {
	_, _, _ = setConsoleOutputCP.Call(65001) // 让中文在 cmd 里不乱码

	dir := flag.String("dir", "", "安装目录")
	silent := flag.Bool("silent", false, "静默安装，全部使用默认值")
	uninstall := flag.Bool("uninstall", false, "卸载")
	noLaunch := flag.Bool("no-launch", false, "安装后不启动服务")
	flag.Parse()

	if *uninstall {
		target := *dir
		if target == "" {
			target = defaultDir()
		}
		doUninstall(target, *silent)
		return
	}

	banner()
	target := *dir
	if target == "" {
		target = defaultDir()
	}
	if !*silent {
		target = prompt("安装目录", target)
	}
	target = filepath.Clean(strings.Trim(target, `" `))

	if err := install(target, *silent, *noLaunch); err != nil {
		fmt.Printf("\n安装失败：%v\n", err)
		if !*silent {
			pause()
		}
		os.Exit(1)
	}
	if !*silent {
		pause()
	}
}

func banner() {
	fmt.Printf("==============================================\n")
	fmt.Printf("  %s 安装程序\n", appTitle)
	fmt.Printf("  装完自动启动，控制台在浏览器里打开\n")
	fmt.Printf("==============================================\n\n")
}

func defaultDir() string {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		base, _ = os.UserHomeDir()
	}
	return filepath.Join(base, "Programs", appName)
}

func prompt(label, def string) string {
	fmt.Printf("%s [%s]: ", label, def)
	r := bufio.NewReader(os.Stdin)
	line, err := r.ReadString('\n')
	if err != nil {
		return def
	}
	line = strings.TrimSpace(line)
	if line == "" {
		return def
	}
	return line
}

func install(dir string, silent, noLaunch bool) error {
	fmt.Printf("\n[1/6] 准备目录 %s\n", dir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("创建目录失败: %w", err)
	}
	_ = os.MkdirAll(filepath.Join(dir, "data"), 0o755)
	_ = os.MkdirAll(filepath.Join(dir, "logs"), 0o755)

	fmt.Printf("[2/6] 停止正在运行的旧版本\n")
	stopRunning()
	time.Sleep(500 * time.Millisecond)

	fmt.Printf("[3/6] 释放程序文件\n")
	if err := releasePayload(dir); err != nil {
		return fmt.Errorf("释放文件失败: %w", err)
	}

	envPath := filepath.Join(dir, envFile)
	fresh := false
	port := "8088"
	var adminUser, adminPass string
	if _, err := os.Stat(envPath); err != nil {
		fresh = true
		adminUser = "admin"
		adminPass = randomPassword()
		if !silent {
			adminUser = prompt("管理员账号", adminUser)
			entered := prompt("管理员密码（回车 = 自动生成）", "")
			if entered != "" {
				adminPass = entered
			}
		}
		port = pickPort("8088")
		fmt.Printf("[4/6] 生成配置（端口 %s）\n", port)
		if err := writeEnv(envPath, dir, port, adminUser, adminPass); err != nil {
			return fmt.Errorf("写配置失败: %w", err)
		}
	} else {
		fmt.Printf("[4/6] 检测到已有配置，保留数据与账号（升级模式）\n")
		port = parsePort(readEnvValue(envPath, "RH2API_ADDR"))
		adminUser = readEnvValue(envPath, "RH2API_ADMIN_USER")
		if adminUser == "" {
			adminUser = "admin"
		}
	}

	fmt.Printf("[5/6] 创建快捷方式\n")
	exePath := filepath.Join(dir, exeName)
	createShortcut(filepath.Join(desktopDir(), appTitle+".lnk"), exePath, dir)
	createShortcut(filepath.Join(startMenuDir(), appTitle+".lnk"), exePath, dir)
	writeUninstaller(dir)

	autoStart := false
	if !silent {
		autoStart = strings.EqualFold(prompt("开机自动启动？(y/N)", "N"), "y")
	}
	if autoStart {
		if err := setAutoStart(exePath); err == nil {
			fmt.Println("       已添加到开机启动")
		}
	}

	if noLaunch {
		fmt.Printf("\n安装完成（已跳过启动）。\n程序：%s\n", exePath)
		return nil
	}

	fmt.Printf("[6/6] 启动服务并等待就绪\n")
	if err := startServer(exePath, dir); err != nil {
		return fmt.Errorf("启动失败: %w", err)
	}
	url := "http://127.0.0.1:" + port
	if err := waitHealth(port, 30*time.Second); err != nil {
		return fmt.Errorf("服务未在 30 秒内就绪，请看 %s", filepath.Join(dir, "logs", "start.err.log"))
	}

	fmt.Printf("\n==============================================\n")
	fmt.Printf("  安装完成，服务已启动\n\n")
	fmt.Printf("  控制台：%s\n", url)
	if fresh {
		fmt.Printf("  账号：%s\n", adminUser)
		fmt.Printf("  密码：%s\n", adminPass)
		fmt.Printf("  （密码已写入 %s，请自行保存）\n", envPath)
	} else {
		fmt.Printf("  账号密码沿用原 .env\n")
	}
	fmt.Printf("\n  PS 插件渠道地址填：%s\n", url)
	fmt.Printf("  只填到这个，不要加 /v1\n")
	fmt.Printf("==============================================\n")
	openBrowser(url)
	return nil
}

// releasePayload 把内嵌的 payload 树写到安装目录。
func releasePayload(dir string) error {
	return fs.WalkDir(payload, "payload", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel := strings.TrimPrefix(path, "payload")
		rel = strings.TrimPrefix(rel, "/")
		if rel == "" {
			return nil
		}
		dest := filepath.Join(dir, filepath.FromSlash(rel))
		if d.IsDir() {
			return os.MkdirAll(dest, 0o755)
		}
		if strings.HasSuffix(rel, "README.txt") {
			return nil
		}
		src, err := payload.Open(path)
		if err != nil {
			return err
		}
		defer src.Close()
		out, err := os.Create(dest)
		if err != nil {
			return fmt.Errorf("写 %s 失败（是否被占用？）: %w", rel, err)
		}
		defer out.Close()
		_, err = io.Copy(out, src)
		return err
	})
}

func writeEnv(path, dir, port, user, pass string) error {
	webDir := filepath.Join(dir, "web", "dist")
	dataDir := filepath.Join(dir, "data")
	body := fmt.Sprintf(`# %s 配置（安装器生成，可手工修改）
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
`, appTitle, port, dataDir, webDir, user, pass)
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

func randomPassword() string {
	b := make([]byte, 9)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// parsePort 从 "127.0.0.1:8088" / ":8088" / "8088" 里取出端口。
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

// pickPort 优先用请求的端口，被占用就往后找。
func pickPort(preferred string) string {
	base := 8088
	fmt.Sscanf(preferred, "%d", &base)
	for p := base; p < base+20; p++ {
		addr := fmt.Sprintf("127.0.0.1:%d", p)
		ln, err := net.Listen("tcp", addr)
		if err == nil {
			ln.Close()
			return fmt.Sprintf("%d", p)
		}
	}
	return preferred
}

func stopRunning() {
	_ = exec.Command("taskkill", "/IM", exeName, "/F").Run()
}

func startServer(exePath, dir string) error {
	logPath := filepath.Join(dir, "logs", "start.err.log")
	logFile, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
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
	time.Sleep(800 * time.Millisecond)
	return nil
}

func waitHealth(port string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	url := fmt.Sprintf("http://127.0.0.1:%s/health", port)
	client := &http.Client{Timeout: 2 * time.Second}
	for time.Now().Before(deadline) {
		res, err := client.Get(url)
		if err == nil {
			_ = res.Body.Close()
			if res.StatusCode == http.StatusOK {
				return nil
			}
		}
		time.Sleep(600 * time.Millisecond)
	}
	return fmt.Errorf("health 超时")
}

func openBrowser(url string) {
	_ = exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
}

func desktopDir() string {
	if p := os.Getenv("USERPROFILE"); p != "" {
		return filepath.Join(p, "Desktop")
	}
	return "."
}

func startMenuDir() string {
	if p := os.Getenv("APPDATA"); p != "" {
		return filepath.Join(p, "Microsoft", "Windows", "Start Menu", "Programs")
	}
	return "."
}

func createShortcut(lnk, target, workDir string) {
	ps := fmt.Sprintf(
		`$s=(New-Object -ComObject WScript.Shell).CreateShortcut('%s');`+
			`$s.TargetPath='%s';$s.WorkingDirectory='%s';$s.IconLocation='%s,0';$s.Save()`,
		escapePS(lnk), escapePS(target), escapePS(workDir), escapePS(target))
	_ = exec.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", ps).Run()
}

func escapePS(s string) string {
	return strings.ReplaceAll(s, "'", "''")
}

func setAutoStart(exePath string) error {
	key := `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`
	return exec.Command("reg", "add", key, "/v", appName, "/t", "REG_SZ",
		"/d", `"`+exePath+`"`, "/f").Run()
}

func clearAutoStart() {
	key := `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`
	_ = exec.Command("reg", "delete", key, "/v", appName, "/f").Run()
}

// writeUninstaller 在安装目录放一个卸载快捷入口（删自己需要等本进程退出）。
func writeUninstaller(dir string) {
	body := fmt.Sprintf(`@echo off
chcp 65001 >nul
echo 正在卸载 %s ...
taskkill /IM %s /F >nul 2>&1
reg delete "HKCU\Software\Microsoft\Windows\CurrentVersion\Run" /v %s /f >nul 2>&1
del "%s" >nul 2>&1
del "%s" >nul 2>&1
echo 正在删除程序目录...
start "" /b cmd /c "timeout /t 2 >nul & rmdir /s /q ""%s"""
echo 完成。
`, appTitle, exeName, appName,
		filepath.Join(desktopDir(), appTitle+".lnk"),
		filepath.Join(startMenuDir(), appTitle+".lnk"),
		dir)
	_ = os.WriteFile(filepath.Join(dir, "卸载.bat"), []byte(body), 0o644)
}

func doUninstall(dir string, silent bool) {
	fmt.Printf("卸载 %s\n目录：%s\n", appTitle, dir)
	if !silent {
		if strings.EqualFold(prompt("确认卸载？数据会一起删除 (y/N)", "N"), "n") {
			fmt.Println("已取消")
			return
		}
	}
	stopRunning()
	clearAutoStart()
	_ = os.Remove(filepath.Join(desktopDir(), appTitle+".lnk"))
	_ = os.Remove(filepath.Join(startMenuDir(), appTitle+".lnk"))
	if err := os.RemoveAll(dir); err != nil {
		fmt.Printf("删除目录失败（可能仍在占用）：%v\n", err)
		fmt.Println("请手动删除该目录，或使用目录内的 卸载.bat")
		return
	}
	fmt.Println("已卸载")
}

func pause() {
	fmt.Print("\n按回车退出…")
	_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
}