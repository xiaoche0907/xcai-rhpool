package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/trae/runninghub2api/internal/accounts"
	"github.com/trae/runninghub2api/internal/config"
	"github.com/trae/runninghub2api/internal/egress"
	"github.com/trae/runninghub2api/internal/httpapi"
	"github.com/trae/runninghub2api/internal/store"
	"github.com/trae/runninghub2api/internal/tasks"
	"github.com/trae/runninghub2api/internal/uploads"
)

func main() {
	config.LoadDotEnv(".env")
	cfg := config.Load()
	st, err := store.Open(cfg.DataDir)
	if err != nil {
		log.Fatalf("open store: %v", err)
	}
	defer st.Close()

	// 忘记密码时自救：rh2api.exe -reset-admin [用户名]
	// 只改密码、打印一次明文，然后退出，不启动服务。
	if len(os.Args) > 1 && (os.Args[1] == "-reset-admin" || os.Args[1] == "--reset-admin") {
		name := cfg.AdminUser
		if len(os.Args) > 2 {
			name = os.Args[2]
		}
		who, pw, rerr := st.ResetAdminPassword(name)
		if rerr != nil {
			fmt.Fprintf(os.Stderr, "重置失败：%v\n", rerr)
			os.Exit(1)
		}
		fmt.Printf("用户名：%s\n新密码：%s\n", who, pw)
		// 同时落一份文件，省得去翻终端输出。
		if wd, werr := os.Getwd(); werr == nil {
			note := fmt.Sprintf("用户名：%s\n新密码：%s\n\n登录控制台后请尽快改掉，然后删除本文件。\n", who, pw)
			_ = os.WriteFile(filepath.Join(wd, "管理员新密码.txt"), []byte(note), 0o600)
			fmt.Printf("已写入：%s\n", filepath.Join(wd, "管理员新密码.txt"))
		}
		return
	}

	admin, err := st.EnsureAdminUser(cfg.AdminUser, cfg.AdminPassword)
	if err != nil {
		log.Fatalf("ensure admin user: %v", err)
	}
	if admin.ID > 0 {
		if err := st.AssignOrphanRowsToUser(admin.ID); err != nil {
			log.Printf("assign orphan rows: %v", err)
		}
	} else {
		log.Printf("还没有管理员账号，请打开控制台完成初始化")
	}
	_ = st.SetRegistrationEnabled(st.RegistrationEnabled())

	pool := accounts.New(st, time.Duration(cfg.SubmitGapSec)*time.Second)
	worker := tasks.NewWorker(st, pool, cfg)
	worker.Start(cfg.Workers)
	defer worker.Stop()

	// 一天扫一两次即可；已领过的账号会按上海日期跳过，不会反复打 RH
	dailyClaimer := accounts.NewDailyLoginClaimer(st, cfg.BaseURL, 12*time.Hour)
	dailyClaimer.Start()
	defer dailyClaimer.Stop()

	subPoller := egress.NewSubscriptionPoller(st, time.Minute)
	subPoller.Start()
	defer subPoller.Stop()

	uploadCleaner := uploads.NewCleaner(st, cfg.DataDir, cfg.UploadKeepHours, 30*time.Minute)
	uploadCleaner.Start()
	defer uploadCleaner.Stop()

	srv := httpapi.New(cfg, st, pool, worker, dailyClaimer)
	httpServer := &http.Server{Addr: cfg.Addr, Handler: srv.Handler()}

	go func() {
		log.Printf("runninghub2api listening on %s", cfg.Addr)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http: %v", err)
		}
	}()

	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
	<-ch
	log.Printf("shutting down")
	_ = httpServer.Close()
}
