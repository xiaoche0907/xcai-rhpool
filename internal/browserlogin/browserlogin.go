// Package browserlogin 用一个不可见的真实浏览器窗口跑 RunningHub 登录，把交互搬到控制台里：
//   - mode=sms    手机号 + 短信验证码（www.runninghub.ai，token 可直接用于提交任务）
//   - mode=wechat 微信扫码（www.runninghub.cn，二维码截图回传控制台）
//   - mode=window 兜底：弹一个可见窗口，人工随便登（老方案）
//
// 登录成功后从 localStorage 取 Rh-Accesstoken / Rh-Refreshtoken + 浏览器指纹，交给号池。
package browserlogin

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/chromedp/chromedp"
)

const (
	ModeWindow = "window"
	ModeSMS    = "sms"
	ModeWechat = "wechat"
)

const (
	StatusWaiting   = "waiting"
	StatusSuccess   = "success"
	StatusFailed    = "failed"
	StatusCancelled = "cancelled"
	StatusTimeout   = "timeout"
)

// 步骤用于前端提示
const (
	StepOpening    = "opening"     // 正在打开页面
	StepAwaitPhone = "await_phone" // 等填手机号
	StepCodeSent   = "code_sent"   // 验证码已发，等填码
	StepScanning   = "scanning"    // 等扫码
	StepVerifying  = "verifying"   // 已提交，等 token
	StepDone       = "done"
)

type Result struct {
	AccessToken     string
	RefreshToken    string
	Identify        string
	UserID          string
	UserName        string
	Email           string
	NickName        string
	AnonymousID     string
	FingerprintJSON string
	Site            string
}

type Session struct {
	ID        string    `json:"id"`
	Mode      string    `json:"mode"`
	Status    string    `json:"status"`
	Step      string    `json:"step"`
	Message   string    `json:"message"`
	Phone     string    `json:"phone,omitempty"`
	Email     string    `json:"email,omitempty"`
	NickName  string    `json:"nick_name,omitempty"`
	QRBase64  string    `json:"qr_base64,omitempty"`
	AccountID int64     `json:"account_id,omitempty"`
	StartedAt time.Time `json:"started_at"`
	UpdatedAt time.Time `json:"updated_at"`

	ready    chan struct{}
	task     context.Context
	cancel   context.CancelFunc
	cmd      *exec.Cmd
	profile  string
	result   *Result
}

type Manager struct {
	mu       sync.Mutex
	sessions map[string]*Session
	// 每个会话一把二维码操作锁（run() 与前端接口会同时取二维码）
	qrLocks  sync.Map
	execPath string
	timeout  time.Duration
}

func NewManager(execPath string, timeout time.Duration) *Manager {
	if timeout <= 0 {
		timeout = 6 * time.Minute
	}
	return &Manager{sessions: map[string]*Session{}, execPath: strings.TrimSpace(execPath), timeout: timeout}
}

func (m *Manager) browserPath() (string, error) {
	if m.execPath != "" {
		if _, err := os.Stat(m.execPath); err == nil {
			return m.execPath, nil
		}
		return "", fmt.Errorf("RH2API_BROWSER_PATH 不存在: %s", m.execPath)
	}
	for _, c := range []string{
		// Edge 优先（系统自带，用户机器上一定有）；没有 Edge 才退到 Chrome。
		`C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe`,
		`C:\Program Files\Microsoft\Edge\Application\msedge.exe`,
		`C:\Program Files\Google\Chrome\Application\chrome.exe`,
		`C:\Program Files (x86)\Google\Chrome\Application\chrome.exe`,
		"/usr/bin/google-chrome", "/usr/bin/chromium", "/usr/bin/chromium-browser",
		"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
	} {
		if _, err := os.Stat(c); err == nil {
			return c, nil
		}
	}
	return "", fmt.Errorf("未找到 Edge/Chrome，请设置 RH2API_BROWSER_PATH")
}

func normalizeMode(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case ModeSMS, "phone", "smscode":
		return ModeSMS
	case ModeWechat, "wx", "qr":
		return ModeWechat
	default:
		return ModeWindow
	}
}

// Start 打开登录会话。mode 见包注释。
func (m *Manager) Start(mode string) (Session, error) {
	exec, err := m.browserPath()
	if err != nil {
		return Session{}, err
	}
	mode = normalizeMode(mode)
	s := &Session{
		ID:        newID(),
		Mode:      mode,
		Status:    StatusWaiting,
		Step:      StepOpening,
		Message:   "正在打开 RunningHub…",
		StartedAt: time.Now(),
		UpdatedAt: time.Now(),
		ready:     make(chan struct{}),
	}
	m.mu.Lock()
	m.sessions[s.ID] = s
	m.mu.Unlock()

	ctx, cancel := context.WithCancel(context.Background())
	go m.run(ctx, cancel, s, exec, mode)
	return m.snapshot(s), nil
}

func (m *Manager) snapshot(s *Session) Session {
	c := *s
	return c
}

func (m *Manager) Get(id string) (Session, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.sessions[id]
	if !ok {
		return Session{}, false
	}
	return m.snapshot(s), true
}

func (m *Manager) Result(id string) (*Result, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.sessions[id]
	if !ok || s.result == nil {
		return nil, false
	}
	return s.result, true
}

func (m *Manager) BindAccount(id string, accountID int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if s, ok := m.sessions[id]; ok {
		s.AccountID = accountID
	}
}

func (m *Manager) Cancel(id string) bool {
	m.mu.Lock()
	s, ok := m.sessions[id]
	if !ok {
		m.mu.Unlock()
		return false
	}
	if s.Status == StatusWaiting {
		s.Status = StatusCancelled
		s.Message = "已取消"
		s.UpdatedAt = time.Now()
	}
	cancel := s.cancel
	m.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	return true
}

func (m *Manager) update(id string, fn func(*Session)) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if s, ok := m.sessions[id]; ok {
		fn(s)
		s.UpdatedAt = time.Now()
	}
}

// waitReady 等浏览器上下文就绪（最多 40s）。
func (m *Manager) waitReady(id string) (context.Context, error) {
	m.mu.Lock()
	s, ok := m.sessions[id]
	m.mu.Unlock()
	if !ok {
		return nil, fmt.Errorf("登录会话不存在")
	}
	select {
	case <-s.ready:
		return s.task, nil
	case <-time.After(40 * time.Second):
		return nil, fmt.Errorf("浏览器启动超时")
	}
}

// SendSMS 把手机号填进 RunningHub 登录框并点「获取验证码」。
func (m *Manager) SendSMS(id, phone string) (Session, error) {
	phone = strings.TrimSpace(phone)
	if len(phone) < 6 {
		return Session{}, fmt.Errorf("手机号不合法")
	}
	task, err := m.waitReady(id)
	if err != nil {
		return Session{}, err
	}
	var r string
	if err := chromedp.Run(task, chromedp.Evaluate(fillIdentity(phone), &r)); err != nil {
		return Session{}, err
	}
	if r != "ok" {
		return Session{}, fmt.Errorf("没找到手机号输入框（%s），请重试", r)
	}
	if err := chromedp.Run(task, chromedp.Evaluate(clickSendBtn, &r)); err != nil {
		return Session{}, err
	}
	if r != "clicked" {
		if r == "disabled" {
			return Session{}, fmt.Errorf("RunningHub 认为手机号不合法（获取验证码按钮仍是禁用态），请检查号码")
		}
		return Session{}, fmt.Errorf("获取验证码按钮不可用：%s", r)
	}
	// 页面上可能弹 toast 报错（风控、频繁、号码已注册等），捞回来给控制台
	_ = chromedp.Run(task, chromedp.Sleep(1600*time.Millisecond))
	if errMsg := pageMessage(task); looksLikeError(errMsg) {
		return Session{}, fmt.Errorf("RunningHub 返回：%s", errMsg)
	}
	m.update(id, func(s *Session) {
		s.Phone = phone
		s.Step = StepCodeSent
		s.Message = "验证码已发送，请在控制台输入手机收到的 6 位验证码"
	})
	s, _ := m.Get(id)
	return s, nil
}

// SubmitSMS 填入验证码并提交登录。
func (m *Manager) SubmitSMS(id, code string) (Session, error) {
	code = strings.TrimSpace(code)
	if len(code) < 4 {
		return Session{}, fmt.Errorf("验证码不合法")
	}
	task, err := m.waitReady(id)
	if err != nil {
		return Session{}, err
	}
	var r string
	if err := chromedp.Run(task, chromedp.Evaluate(fillCode(code), &r)); err != nil {
		return Session{}, err
	}
	if r != "ok" {
		return Session{}, fmt.Errorf("没找到验证码输入框（%s）", r)
	}
	if err := chromedp.Run(task, chromedp.Sleep(300*time.Millisecond), chromedp.Evaluate(submitLogin, &r)); err != nil {
		return Session{}, err
	}
	// 验证码错误 / 过期时页面会报错，别让用户对着“等待中”干等
	_ = chromedp.Run(task, chromedp.Sleep(2500*time.Millisecond))
	var probeRaw string
	_ = chromedp.Run(task, chromedp.Evaluate(probeJS, &probeRaw))
	if parseProbe(probeRaw) == nil {
		if errMsg := pageMessage(task); looksLikeError(errMsg) {
			return Session{}, fmt.Errorf("登录失败：%s", errMsg)
		}
	}
	m.update(id, func(s *Session) {
		s.Step = StepVerifying
		s.Message = "已提交验证码，等待登录结果…"
	})
	s, _ := m.Get(id)
	return s, nil
}

// QRCode 返回微信登录二维码 PNG（base64），必要时刷新。
func (m *Manager) QRCode(id string) (string, error) {
	task, err := m.waitReady(id)
	if err != nil {
		return "", err
	}
	// 同一会话的截图串行执行：run() 和前端接口都会调到这里，
	// 并发抢同一个 context 容易在 chromedp 内部炸出 close of closed channel。
	lock := m.qrLock(id)
	lock.Lock()
	defer lock.Unlock()

	// 页面还在导航/切旧版时截图，只能截到未渲染的黑块。
	// 先等二维码图片真正下载完（自然宽度有值），再截。
	waitOK := false
	var lastState string
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		if task.Err() != nil {
			log.Printf("[browser] %s qrcode ctx done before shot: %v (last=%s)", id, task.Err(), lastState)
			return "", fmt.Errorf("浏览器已退出，请重试")
		}
		var st string
		if err := safeRun(task, chromedp.Evaluate(qrLoadedJS, &st)); err != nil {
			log.Printf("[browser] %s qrcode eval err: %v (last=%s)", id, err, lastState)
			return "", fmt.Errorf("读取二维码失败: %v", err)
		}
		lastState = st
		if st == "ok" {
			waitOK = true
			break
		}
		time.Sleep(500 * time.Millisecond)
	}
	var buf []byte
	if err := safeRun(task, chromedp.Screenshot(qrSelector, &buf, chromedp.ByQuery)); err != nil {
		log.Printf("[browser] %s qrcode shot err: %v (state=%s wait=%v)", id, err, lastState, waitOK)
		return "", fmt.Errorf("二维码未就绪：%v", err)
	}
	log.Printf("[browser] %s qrcode shot ok bytes=%d state=%s", id, len(buf), lastState)
	b64 := base64.StdEncoding.EncodeToString(buf)
	m.update(id, func(s *Session) { s.QRBase64 = b64 })
	return b64, nil
}

// qrLock 每个会话一把锁，避免 run() 与 HTTP 接口同时操作同一个浏览器 context。
func (m *Manager) qrLock(id string) *sync.Mutex {
	v, _ := m.qrLocks.LoadOrStore(id, &sync.Mutex{})
	return v.(*sync.Mutex)
}

// safeRun 包装 chromedp.Run：会话 context 已失效时 chromedp 内部会 panic，
// 这里收回成普通错误，避免拖垮 HTTP handler 让前端只剩一句 Failed to fetch。
func safeRun(ctx context.Context, actions ...chromedp.Action) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("浏览器会话已失效: %v", r)
		}
	}()
	return chromedp.Run(ctx, actions...)
}

// RefreshQR 重新取二维码（扫码页过期时用）。
func (m *Manager) RefreshQR(id string) (string, error) {
	task, err := m.waitReady(id)
	if err != nil {
		return "", err
	}
	var r string
	_ = safeRun(task, chromedp.Evaluate(clickWechatTab, &r), chromedp.Sleep(1200*time.Millisecond))
	return m.QRCode(id)
}

const qrSelector = `img[src*="showqrcode"]`

// switchToLegacyHome 在官网上点「旧版首页」：新版主文档只有 srcdoc iframe，
// 登录按钮、扫码弹窗都在旧版页面里。
const switchToLegacyHome = `(function(){
  if(document.querySelector('.login-btn')) return 'already-legacy';
  var b=document.querySelector('.home-version-switch');
  if(!b) return 'no-switch';
  b.click();
  return 'switched';
})()`

// ensureLegacyHome 等新版空壳渲染完再切旧版，最多等 20 秒。
func ensureLegacyHome(ctx context.Context) {
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		var st string
		if err := chromedp.Run(ctx, chromedp.Evaluate(switchToLegacyHome, &st)); err != nil {
			return
		}
		if st == "already-legacy" {
			return
		}
		if st == "switched" {
			time.Sleep(1800 * time.Millisecond)
			return
		}
		time.Sleep(700 * time.Millisecond)
	}
}

// qrLoadedJS 判断二维码图片是否真的下载完成（节点存在 ≠ 图片可用）。
const qrLoadedJS = `(function(){
  var i=document.querySelector('img[src*="showqrcode"]');
  if(!i) return 'no-img';
  if(!i.complete) return 'loading';
  if(!i.naturalWidth) return 'broken';
  return 'ok';
})()`

// prepare 打开登录弹窗并切到目标登录方式（页面是异步渲染的，全程带重试）。
func (m *Manager) prepare(ctx context.Context, mode string) error {
	deadline := time.Now().Add(30 * time.Second)
	modalOpen := false
	for time.Now().Before(deadline) {
		var has string
		if err := chromedp.Run(ctx, chromedp.Evaluate(`(function(){return document.querySelector('.ant-modal-wrap')?'1':'0'})()`, &has)); err != nil {
			return fmt.Errorf("登录页不可用: %v", err)
		}
		if has == "1" {
			modalOpen = true
			break
		}
		var r string
		_ = chromedp.Run(ctx, chromedp.Evaluate(openLoginModal, &r))
		time.Sleep(900 * time.Millisecond)
	}
	if !modalOpen {
		return fmt.Errorf("登录弹窗没有打开：%s", pageHint(ctx))
	}
	if mode == ModeWindow {
		return nil
	}
	want := `(function(){return document.querySelector('.ant-modal input[type=tel]')?'1':'0'})()`
	clickJS := clickPhoneTab
	if mode == ModeWechat {
		want = `(function(){return document.querySelector('img[src*="showqrcode"]')?'1':'0'})()`
		clickJS = clickWechatTab
	}
	for time.Now().Before(deadline) {
		var ok string
		_ = chromedp.Run(ctx, chromedp.Evaluate(want, &ok))
		if ok == "1" {
			return nil
		}
		var r string
		_ = chromedp.Run(ctx, chromedp.Evaluate(clickJS, &r))
		time.Sleep(900 * time.Millisecond)
	}
	return fmt.Errorf("没有进入目标登录方式：%s", pageHint(ctx))
}

// freePort 找一个空闲的本地端口给 --remote-debugging-port 用。
func freePort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port, nil
}

// waitDevtools 轮询 /json/version 拿浏览器 websocket 地址。
func waitDevtools(port int, timeout time.Duration) (string, error) {
	deadline := time.Now().Add(timeout)
	url := fmt.Sprintf("http://127.0.0.1:%d/json/version", port)
	client := &http.Client{Timeout: 2 * time.Second}
	for time.Now().Before(deadline) {
		res, err := client.Get(url)
		if err == nil {
			body, _ := io.ReadAll(res.Body)
			_ = res.Body.Close()
			var v struct {
				WS string `json:"webSocketDebuggerUrl"`
			}
			if json.Unmarshal(body, &v) == nil && v.WS != "" {
				return v.WS, nil
			}
		}
		time.Sleep(400 * time.Millisecond)
	}
	return "", fmt.Errorf("调试端口 %d 在 %s 内没有响应", port, timeout)
}

// killTree 结束浏览器整棵进程树（Windows 上必须 /T，否则渲染子进程会残留）。
func killTree(cmd *exec.Cmd) {
	if cmd == nil || cmd.Process == nil {
		return
	}
	if runtime.GOOS == "windows" {
		_ = exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(cmd.Process.Pid)).Run()
	} else {
		_ = cmd.Process.Kill()
	}
	_ = cmd.Wait()
}

// pageMessage 取页面上的 toast / 表单错误文案。
func pageMessage(ctx context.Context) string {
	var msg string
	_ = chromedp.Run(ctx, chromedp.Evaluate(`(function(){
	  var sel=['.ant-message-notice-content','.ant-notification-notice-message','.ant-form-item-explain-error','.ant-modal .tip','.ant-modal .error'];
	  for(var i=0;i<sel.length;i++){
	    var el=document.querySelector(sel[i]);
	    if(el){ var t=(el.innerText||'').trim(); if(t) return t.slice(0,120); }
	  }
	  return '';
	})()`, &msg))
	return msg
}

func looksLikeError(s string) bool {
	if s == "" {
		return false
	}
	for _, k := range []string{"失败", "错误", "频繁", "上限", "异常", "非法", "无效", "error", "invalid", "too many"} {
		if strings.Contains(strings.ToLower(s), strings.ToLower(k)) {
			return true
		}
	}
	return false
}

// pageHint 抓一段页面线索，便于定位卡在哪一步。
func pageHint(ctx context.Context) string {
	var hint string
	_ = chromedp.Run(ctx, chromedp.Evaluate(`(function(){
	  var t=(document.body.innerText||'').replace(/\s+/g,' ').trim();
	  var hasModal=document.querySelector('.ant-modal-wrap')?'modal=yes':'modal=no';
	  var hasBtn=document.querySelector('.login-btn')?'loginBtn=yes':'loginBtn=no';
	  return hasModal+' '+hasBtn+' url='+location.href+' text='+t.slice(0,140);
	})()`, &hint))
	return hint
}

func (m *Manager) run(ctx context.Context, cancel context.CancelFunc, s *Session, execPath, mode string) {
	defer cancel()
	// chromedp 内部偶发 panic 不能拖垮整个服务
	defer func() {
		if r := recover(); r != nil {
			m.update(s.ID, func(x *Session) {
				x.Status = StatusFailed
				x.Message = fmt.Sprintf("浏览器异常: %v", r)
			})
		}
	}()

	profileDir, err := os.MkdirTemp("", "rh2api-browser-"+s.ID)
	if err != nil {
		m.update(s.ID, func(x *Session) { x.Status = StatusFailed; x.Message = "创建浏览器配置目录失败: " + err.Error() })
		close(s.ready)
		return
	}
	m.update(s.ID, func(x *Session) { x.profile = profileDir })
	var cmdPtr *exec.Cmd
	// 进程与目录都由我们自己兜底回收：chromedp 自带的进程管理在取消时会 double close panic。
	defer func() {
		killTree(cmdPtr)
		_ = os.RemoveAll(profileDir)
	}()

	port, err := freePort()
	if err != nil {
		m.update(s.ID, func(x *Session) { x.Status = StatusFailed; x.Message = "找可用端口失败: " + err.Error() })
		close(s.ready)
		return
	}

	args := []string{
		fmt.Sprintf("--remote-debugging-port=%d", port),
		"--user-data-dir=" + profileDir,
		"--no-first-run",
		"--no-default-browser-check",
		"--disable-blink-features=AutomationControlled",
		"--window-size=1280,900",
		"--disable-features=Translate",
		"about:blank",
	}
	if mode != ModeWindow {
		// 真实浏览器，只把窗口挪到屏幕外：headless 更容易被风控拦验证码
		args = append(args, "--window-position=-32000,-32000")
	}
	cmd := exec.Command(execPath, args...)
	if err := cmd.Start(); err != nil {
		m.update(s.ID, func(x *Session) { x.Status = StatusFailed; x.Message = "启动浏览器失败: " + err.Error() })
		close(s.ready)
		return
	}
	cmdPtr = cmd
	m.update(s.ID, func(x *Session) { x.cmd = cmd })

	wsURL, err := waitDevtools(port, 25*time.Second)
	if err != nil {
		m.update(s.ID, func(x *Session) { x.Status = StatusFailed; x.Message = "浏览器调试端口未就绪: " + err.Error() })
		close(s.ready)
		return
	}

	allocCtx, _ := chromedp.NewRemoteAllocator(context.Background(), wsURL)
	taskCtx, cancelTask := chromedp.NewContext(allocCtx)
	defer cancelTask()
	m.update(s.ID, func(x *Session) { x.task = taskCtx; x.cancel = cancel })
	close(s.ready)

	// 两种登录方式都走国内站：账号体系在 www.runninghub.cn，.ai 是旧站且账号不互通。
	site := "https://www.runninghub.cn"
	log.Printf("[browser] %s launching %s mode=%s", s.ID, execPath, mode)
	// 站点改版后 /zh-cn 语言前缀会返回 401，只有站点根路径可用。
	if err := chromedp.Run(taskCtx, chromedp.Navigate(site)); err != nil {
		log.Printf("[browser] %s navigate err: %v", s.ID, err)
		m.update(s.ID, func(x *Session) {
			x.Status = StatusFailed
			x.Message = "打开 RunningHub 失败: " + err.Error()
		})
		return
	}
	log.Printf("[browser] %s navigated", s.ID)
	_ = chromedp.Run(taskCtx, chromedp.Sleep(2500*time.Millisecond))
	// 新首页把游客页塞进 srcdoc iframe，主文档里没有登录按钮，
	// 要先点「旧版首页」切回 antd 版页面，登录入口才会出现。
	ensureLegacyHome(taskCtx)
	log.Printf("[browser] %s legacy home ensured", s.ID)

	if err := m.prepare(taskCtx, mode); err != nil {
		log.Printf("[browser] %s prepare err: %v", s.ID, err)
		m.update(s.ID, func(x *Session) {
			x.Status = StatusFailed
			x.Message = err.Error()
		})
		return
	}
	log.Printf("[browser] %s prepared mode=%s", s.ID, mode)
	switch mode {
	case ModeSMS:
		m.update(s.ID, func(x *Session) {
			x.Step = StepAwaitPhone
			x.Message = "请输入手机号，点「发送验证码」"
		})
	case ModeWechat:
		// 二维码由前端点开弹窗后主动来取：这里不再自己截一张，
		// 否则两条路径同时操作浏览器会互相打断。
		m.update(s.ID, func(x *Session) { x.Step = StepScanning; x.Message = "请用微信扫码登录" })
	default:
		m.update(s.ID, func(x *Session) {
			x.Step = StepAwaitPhone
			x.Message = "登录窗口已打开：请用微信扫码或切换手机号验证码登录"
		})
	}

	deadline := time.Now().Add(m.timeout)
	for time.Now().Before(deadline) {
		select {
		case <-ctx.Done():
			m.update(s.ID, func(x *Session) {
				if x.Status == StatusWaiting {
					x.Status = StatusCancelled
					x.Message = "已取消"
				}
			})
			return
		default:
		}
		var raw string
		if err := safeRun(taskCtx, chromedp.Evaluate(probeJS, &raw)); err != nil {
			log.Printf("[browser] %s probe err: %v", s.ID, err)
			m.update(s.ID, func(x *Session) {
				if x.Status == StatusWaiting {
					x.Status = StatusFailed
					x.Message = "浏览器已关闭（未取到登录态）"
				}
			})
			return
		}
		if res := parseProbe(raw); res != nil {
			res.Site = strings.TrimPrefix(strings.TrimPrefix(site, "https://"), "www.")
			_ = chromedp.Run(taskCtx, chromedp.Sleep(1500*time.Millisecond))
			m.update(s.ID, func(x *Session) {
				x.result = res
				x.Status = StatusSuccess
				x.Step = StepDone
				x.Message = "登录成功，已获取 token"
				x.Email = res.Email
				x.NickName = res.NickName
			})
			return
		}
		time.Sleep(1200 * time.Millisecond)
	}
	m.update(s.ID, func(x *Session) {
		if x.Status == StatusWaiting {
			x.Status = StatusTimeout
			x.Message = "等待登录超时，请重试"
		}
	})
}

// ---------- 页面脚本 ----------

const probeJS = `(function(){
  var g=function(k){try{return localStorage.getItem(k)||''}catch(e){return ''}};
  var d=navigator.userAgentData, brands='';
  try{ if(d&&d.brands&&d.brands.length){ brands=d.brands.map(function(b){return '"'+b.brand+'";v="'+b.version+'"'}).join(', '); } }catch(e){}
  return JSON.stringify({
    at:g('Rh-Accesstoken')||g('access_token')||g('token'),
    rt:g('Rh-Refreshtoken')||g('refresh_token'),
    identify:g('Rh-Identify'),
    user:g('userInfo'),
    uid:g('userId'),
    ua:navigator.userAgent||'',
    lang:navigator.language||'',
    langs:(navigator.languages||[]).join(','),
    brands:brands,
    platform:(d&&d.platform)||'',
    mobile:!!(d&&d.mobile)
  });
})()`

const openLoginModal = `(function(){
  var el=document.querySelector('.login-btn');
  if(el){ el.click(); return 'clicked'; }
  var els=document.querySelectorAll('button,a');
  for(var i=0;i<els.length;i++){
    var t=(els[i].innerText||'').trim();
    if(t==='登录'||t==='登 录'||t.indexOf('登录')===0||t==='Log in'||t==='Sign in'){ els[i].click(); return 'clicked'; }
  }
  return 'none';
})()`

const clickPhoneTab = `(function(){
  var modal=document.querySelector('.ant-modal');
  if(!modal) return 'no-modal';
  if(modal.querySelector('input[type=tel]')) return 'already-phone';
  var b=modal.querySelector('button.ai-site-extra')||document.querySelector('button.ai-site-extra');
  if(b){ b.click(); return 'ok-class'; }
  var els=modal.querySelectorAll('button,[role=tab],div,span');
  for(var i=0;i<els.length;i++){
    var t=(els[i].innerText||'').trim();
    if(t==='手机号验证码'||t==='手机号登录'||t==='手机号'){ els[i].click(); return 'ok-text:'+t; }
  }
  return 'no-phone-tab';
})()`

const clickWechatTab = `(function(){
  var bs=document.querySelectorAll('.ant-modal button, .ant-modal [role=tab], .ant-modal div');
  for(var i=0;i<bs.length;i++){
    var t=(bs[i].innerText||'').trim();
    if(t==='微信登录'||t==='微信扫码登录'){ bs[i].click(); return 'ok'; }
  }
  return 'no-wechat-tab';
})()`

const clickSendBtn = `(function(){
  var b=document.querySelector('.ant-modal button.ref-aiSendButton');
  if(!b) return 'no-send-btn';
  if(b.disabled) return 'disabled';
  b.click(); return 'clicked';
})()`

const submitLogin = `(function(){
  var modal=document.querySelector('.ant-modal');
  if(!modal) return 'no-modal';
  var btn=modal.querySelector('button.primary[type=submit]')||modal.querySelector('button.primary');
  if(btn){ btn.click(); return 'submitted'; }
  var form=modal.querySelector('form');
  if(form&&form.requestSubmit){ form.requestSubmit(); return 'submitted'; }
  return 'no-submit';
})()`

// fillIdentity 用原生 setter 赋值，保证 Vue/Ant 的 input 事件能收到。
func fillIdentity(v string) string {
	return `(function(){
  var el=document.querySelector('.ant-modal input.ref-aiIdentity')||document.querySelector('input[type=tel], input[type=email]');
  if(!el) return 'no-input';
  el.focus();
  var setter=Object.getOwnPropertyDescriptor(window.HTMLInputElement.prototype,'value').set;
  setter.call(el,` + jsQuote(v) + `);
  el.dispatchEvent(new Event('input',{bubbles:true}));
  el.dispatchEvent(new Event('change',{bubbles:true}));
  return 'ok';
})()`
}

func fillCode(v string) string {
	return `(function(){
  var el=document.querySelector('.ant-modal input.ref-aiCode')||document.querySelector('input[placeholder*="验证码"]');
  if(!el) return 'no-input';
  el.focus();
  var setter=Object.getOwnPropertyDescriptor(window.HTMLInputElement.prototype,'value').set;
  setter.call(el,` + jsQuote(v) + `);
  el.dispatchEvent(new Event('input',{bubbles:true}));
  el.dispatchEvent(new Event('change',{bubbles:true}));
  return 'ok';
})()`
}

func jsQuote(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

// ---------- 解析 ----------

type probePayload struct {
	AT       string `json:"at"`
	RT       string `json:"rt"`
	Identify string `json:"identify"`
	User     string `json:"user"`
	UID      string `json:"uid"`
	UA       string `json:"ua"`
	Lang     string `json:"lang"`
	Langs    string `json:"langs"`
	Brands   string `json:"brands"`
	Platform string `json:"platform"`
	Mobile   bool   `json:"mobile"`
}

func parseProbe(raw string) *Result {
	var p probePayload
	if err := json.Unmarshal([]byte(strings.TrimSpace(raw)), &p); err != nil {
		return nil
	}
	if strings.TrimSpace(p.AT) == "" {
		return nil
	}
	res := &Result{
		AccessToken:  strings.TrimSpace(p.AT),
		RefreshToken: strings.TrimSpace(p.RT),
		Identify:     strings.TrimSpace(p.Identify),
		UserID:       strings.TrimSpace(p.UID),
		AnonymousID:  randomUUID(),
	}
	if u := parseUserInfo(p.User); u != nil {
		if res.UserID == "" {
			res.UserID = u.ID
		}
		res.Email = u.Email
		res.NickName = firstNonEmpty(u.NickName, u.UserName, u.Email)
	}
	res.FingerprintJSON = fingerprintJSON(p)
	return res
}

type userInfo struct {
	ID       string `json:"id"`
	Email    string `json:"email"`
	NickName string `json:"nickName"`
	UserName string `json:"userName"`
}

func parseUserInfo(raw string) *userInfo {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	var u userInfo
	if err := json.Unmarshal([]byte(raw), &u); err != nil {
		return nil
	}
	if u.ID == "" {
		var m map[string]any
		if json.Unmarshal([]byte(raw), &m) == nil {
			if v, ok := m["id"]; ok && v != nil {
				u.ID = strings.TrimSpace(fmt.Sprint(v))
			}
		}
	}
	return &u
}

func fingerprintJSON(p probePayload) string {
	lang := firstNonEmpty(p.Lang, "zh-CN")
	full := firstNonEmpty(p.Langs, lang)
	platform := firstNonEmpty(p.Platform, "Windows")
	mobile := "?0"
	if p.Mobile {
		mobile = "?1"
	}
	fp := map[string]any{
		"profile_id":         "browser-login",
		"user_agent":         firstNonEmpty(p.UA, "Mozilla/5.0"),
		"sec_ch_ua":          p.Brands,
		"sec_ch_ua_mobile":   mobile,
		"sec_ch_ua_platform": `"` + platform + `"`,
		"lang":               lang,
		"lang_full":          full,
		"accept":             "application/json, text/plain, */*",
		"sec_fetch_site":     "same-origin",
		"sec_fetch_mode":     "cors",
		"sec_fetch_dest":     "empty",
		"source":             "browser-login",
	}
	b, err := json.Marshal(fp)
	if err != nil {
		return ""
	}
	return string(b)
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if s := strings.TrimSpace(v); s != "" {
			return s
		}
	}
	return ""
}

func newID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func randomUUID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	h := hex.EncodeToString(b)
	return fmt.Sprintf("%s-%s-%s-%s-%s", h[0:8], h[8:12], h[12:16], h[16:20], h[20:32])
}