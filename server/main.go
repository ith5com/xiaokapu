// 小卡铺：单店数字商品发卡系统。
package main

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
	_ "time/tzdata"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schema string

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "用法：xiaokapu [serve | reset-password | reset-2fa | healthcheck]")
	}
	flag.Parse()
	addr := env("ADDR", "127.0.0.1:8080")
	command := flag.Arg(0)
	if command == "healthcheck" {
		os.Exit(healthcheck(addr))
	}
	public := os.Getenv("DEMO") == "public"
	demo := public || os.Getenv("DEMO") == "true"
	if demo && command != "" && command != "serve" {
		// 打开演示数据会重置数据库，不能在店铺运行时执行。
		log.Fatal("演示模式不支持这个命令")
	}
	a, err := open(env("DATA_DIR", "data"), demo)
	if err != nil {
		log.Fatal(err)
	}
	defer a.db.Close()
	a.trustProxy = os.Getenv("TRUST_PROXY") == "true"
	if public {
		if err = a.openToPublic(os.Getenv("PROMO_URL"), env("PROMO_TEXT", "了解更多")); err != nil {
			log.Fatal(err)
		}
	}

	switch command {
	case "", "serve":
		err = a.serve(addr)
	case "reset-password":
		var password string
		if password, err = a.resetPassword(); err == nil {
			fmt.Println("新密码：" + password + "\n所有登录已退出，登录后请尽快修改。")
		}
	case "reset-2fa":
		if err = a.resetAuthenticator(); err == nil {
			fmt.Println("已解除验证器，所有登录已退出。请马上登录并重新绑定。")
		}
	default:
		flag.Usage()
		os.Exit(2)
	}
	if err != nil {
		log.Fatal(err)
	}
}

func healthcheck(addr string) int {
	port := addr
	for i := len(addr) - 1; i >= 0; i-- {
		if addr[i] == ':' {
			port = addr[i+1:]
			break
		}
	}
	client := http.Client{Timeout: 3 * time.Second}
	res, err := client.Get("http://127.0.0.1:" + port + "/api/health")
	if err != nil {
		return 1
	}
	res.Body.Close()
	if res.StatusCode != 200 {
		return 1
	}
	return 0
}

// open 打开数据目录。演示和正式数据分开存放，避免演示账号出现在正式店铺。
func open(dir string, demo bool) (*app, error) {
	if demo {
		dir = filepath.Join(dir, "demo")
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	if demo {
		// 演示数据每次启动都重置。
		for _, name := range []string{"shop.db", "shop.db-wal", "shop.db-shm", "secret.key"} {
			if err := os.Remove(filepath.Join(dir, name)); err != nil && !errors.Is(err, os.ErrNotExist) {
				return nil, err
			}
		}
	}
	db, err := sql.Open("sqlite", "file:"+filepath.Join(dir, "shop.db")+
		"?_txlock=immediate&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=synchronous(FULL)")
	if err != nil {
		return nil, err
	}
	// 单连接让所有写入排队，库存不会被两个订单同时占用。
	// 因此事务里只能用 tx，不能再用 db，也不要发网络请求。
	db.SetMaxOpenConns(1)
	a := &app{db: db, dir: dir, demo: demo, now: time.Now, telegramAPI: "https://api.telegram.org"}
	if _, err = db.Exec(schema); err == nil {
		err = a.loadKeys()
	}
	if err == nil {
		err = a.createOwner()
	}
	if err == nil && demo {
		err = a.resetDemo()
	}
	if err != nil {
		db.Close()
		return nil, err
	}
	return a, nil
}

func (a *app) serve(addr string) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	server := &http.Server{
		Addr: addr, Handler: a.routes(),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second,
		WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second,
	}
	go func() {
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		hour := a.now().Unix() / 3600
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if now := a.now().Unix() / 3600; a.public && now != hour {
					hour = now
					if err := a.resetDemo(); err != nil {
						log.Print("重置体验数据失败：", err)
					}
				}
				if err := a.tx(a.expireOrders); err != nil {
					log.Print("释放过期订单失败：", err)
				}
			}
		}
	}()
	done := make(chan struct{})
	go func() {
		defer close(done)
		<-ctx.Done()
		limit, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		server.Shutdown(limit)
		a.background.Wait()
	}()
	log.Print("已启动，监听 ", addr)
	if a.public {
		log.Print("公开体验模式，任何人都能进入后台，数据每小时重置")
	} else if a.demo {
		log.Print("演示模式，不会真实收款。后台密码 ", demoPassword)
	}
	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	<-done
	return nil
}
