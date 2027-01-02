package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
)

// version 由构建脚本通过 -ldflags "-X main.version=..." 注入。
var version = "1.0.0"

func main() {
	// 子命令
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "version", "--version", "-v":
			fmt.Println("ccw", version)
			return
		}
	}

	addr := flag.String("addr", "127.0.0.1:18600", "监听地址")
	configDir := flag.String("config", DefaultDataDir(), "数据目录（SQLite、附件、插件、上传目录）")
	claudeBin := flag.String("bin", "claude", "claude 可执行文件（Windows 上可以是 claude.cmd，程序会自动经 cmd.exe 包装）")
	claudeHome := flag.String("home", "", "传给 claude 的 HOME / 配置目录（默认 <数据目录>/claude）")
	tlsCert := flag.String("tls-cert", "", "HTTPS 证书文件（PEM，需与 -tls-key 同时指定）")
	tlsKey := flag.String("tls-key", "", "HTTPS 私钥文件（PEM，需与 -tls-cert 同时指定）")
	showVersion := flag.Bool("version", false, "打印版本")
	flag.Parse()
	if *showVersion {
		fmt.Println("ccw", version)
		return
	}
	cfg := LoadConfig(version, Options{
		Addr:       *addr,
		DataDir:    *configDir,
		ClaudeBin:  *claudeBin,
		ClaudeHome: *claudeHome,
		TLSCert:    *tlsCert,
		TLSKey:     *tlsKey,
	})
	if (cfg.TLSCert == "") != (cfg.TLSKey == "") {
		log.Fatalf("-tls-cert 与 -tls-key 必须同时指定")
	}
	useTLS := cfg.TLSCert != ""
	scheme := "http"
	if useTLS {
		scheme = "https"
	}

	store, err := OpenStore(cfg.DBPath)
	if err != nil {
		log.Fatalf("打开数据库失败: %v", err)
	}
	defer store.Close()

	authSvc := NewAuth(store)
	seedDefaults(store)

	h := NewHub()
	mgr := NewManager(store, h, cfg.DataDir, cfg.ClaudeHome, cfg.ClaudeBin)

	webFS, err := webDistFS()
	if err != nil {
		log.Fatalf("加载内嵌前端失败: %v", err)
	}
	srv := NewServer(cfg, store, authSvc, h, mgr, webFS)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	httpSrv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = httpSrv.Shutdown(shutdownCtx)
	}()

	fmt.Printf("ccw %s 已启动：%s://%s\n", version, scheme, cfg.Addr)
	fmt.Printf("数据目录：%s\n", cfg.DataDir)
	if authSvc.NeedsSetup() {
		fmt.Printf("首次使用：请在浏览器中打开 %s://%s ，按页面提示设置管理员账号与密码\n", scheme, cfg.Addr)
	}
	if _, lookErr := exec.LookPath(cfg.ClaudeBin); lookErr != nil {
		fmt.Printf("提示：未找到 claude 可执行文件（%s），请安装 Claude Code CLI 或用 -bin 指定\n", cfg.ClaudeBin)
	}

	var serveErr error
	if useTLS {
		serveErr = httpSrv.ListenAndServeTLS(cfg.TLSCert, cfg.TLSKey)
	} else {
		serveErr = httpSrv.ListenAndServe()
	}
	if serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
		log.Fatalf("服务退出: %v", serveErr)
	}
	mgr.Shutdown()
	fmt.Println("已停止")
}

// seedDefaults 首次运行时写入默认工作区（用户主目录）与内置插件列表。
func seedDefaults(store *Store) {
	if len(store.ListWorkspaces()) == 0 {
		if home, err := os.UserHomeDir(); err == nil {
			_ = store.AddWorkspace(home, filepath.Base(home))
		}
	}
	if plugins, _ := store.ListPlugins(); len(plugins) == 0 {
		seeds := []Plugin{
			{Name: "anthropic-skills", Repo: "https://github.com/anthropics/skills", Description: "Anthropic 官方技能集合（文档处理等 SKILL.md 示例）"},
			{Name: "mcp-servers", Repo: "https://github.com/modelcontextprotocol/servers", Description: "MCP 官方参考服务器集合（文件系统、Git、抓取等）"},
			{Name: "superpowers", Repo: "https://github.com/obra/superpowers", Description: "社区热门技能包：规划、调试、TDD 等工作流技能"},
			{Name: "context7", Repo: "https://github.com/upstash/context7", Description: "Context7：为模型提供最新库文档的 MCP 服务"},
		}
		for _, p := range seeds {
			_ = store.UpsertPlugin(p)
		}
	}
}
