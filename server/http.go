package main

import (
	"crypto/cipher"
	"database/sql"
	"embed"
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"net"
	"net/http"
	"path"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"
)

//go:embed all:static
var static embed.FS

type app struct {
	db          *sql.DB
	dir         string
	demo        bool
	public      bool // 公开体验：任何人都能进后台，但只能处理订单
	promo       *promo
	trustProxy  bool
	now         func() time.Time
	box         cipher.AEAD
	indexKey    []byte
	limits      limiter
	background  sync.WaitGroup
	telegramAPI string
}

// promo 是体验页面上的推广链接。
type promo struct {
	URL  string `json:"url"`
	Text string `json:"text"`
}

// userError 是可以直接显示给用户的错误。其他错误只写日志。
type userError struct {
	status  int
	message string
}

func (p *userError) Error() string { return p.message }
func invalid(message string) error { return &userError{400, message} }

type handler func(http.ResponseWriter, *http.Request) (any, error)

func (a *app) routes() http.Handler {
	mux := http.NewServeMux()
	// 拦截其他网站发起的写操作
	crossSite := http.NewCrossOriginProtection()
	// perMinute 是每个 IP 每分钟的次数上限。
	open := func(pattern string, perMinute int, h handler) {
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			if !a.limits.allow(pattern+"|"+a.source(r), perMinute, a.now()) {
				respond(w, nil, &userError{429, "操作太频繁，请一分钟后再试"})
				return
			}
			if crossSite.Check(r) != nil {
				respond(w, nil, &userError{403, "请从本站页面操作"})
				return
			}
			data, err := h(w, r)
			respond(w, data, err)
		})
	}
	const orderActions = "POST /api/admin/orders/{id}/{action}"
	admin := func(pattern string, h handler) {
		open(pattern, 240, func(w http.ResponseWriter, r *http.Request) (any, error) {
			if err := a.requireAdmin(r); err != nil {
				return nil, err
			}
			// 访客共用一个后台，只放行查看和处理订单，防止有人留下广告或破坏数据。
			if a.public && r.Method != "GET" && r.Method != "HEAD" && pattern != orderActions {
				return nil, &userError{403, "体验页面只能处理订单，不能修改商品和设置。下载源码后可以完整使用"}
			}
			return h(w, r)
		})
	}

	open("GET /api/health", 600, func(http.ResponseWriter, *http.Request) (any, error) { return true, a.db.Ping() })
	open("GET /api/shop", 120, a.shop)
	open("POST /api/orders", 10, a.createOrder)
	open("GET /api/orders/{id}", 120, a.readOrder)
	open("GET /api/orders/{id}/cards", 30, a.orderCards)
	open("POST /api/orders/{id}/paid", 20, a.claimOrder)
	open("POST /api/orders/{id}/cancel", 20, a.cancelOwnOrder)
	if a.demo {
		open("POST /api/orders/{id}/simulate", 20, a.simulatePayment)
	}
	mux.HandleFunc("GET /api/images/{name}", a.image)

	open("POST /api/admin/login", 10, a.login)
	open("GET /api/admin/session", 60, a.sessionState)
	open("POST /api/admin/authenticator", 10, a.newAuthenticator)
	open("POST /api/admin/authenticator/bind", 10, a.bindAuthenticator)
	open("POST /api/admin/logout", 20, a.logout)
	admin("GET /api/admin/overview", a.overview)
	admin("GET /api/admin/products", a.adminProducts)
	admin("POST /api/admin/products", a.saveProduct)
	admin("DELETE /api/admin/products/{id}", a.deleteProduct)
	admin("GET /api/admin/products/{id}/cards", a.listCards)
	admin("POST /api/admin/products/{id}/cards", a.importCards)
	admin("DELETE /api/admin/cards/{id}", a.deleteCard)
	admin("GET /api/admin/orders", a.listOrders)
	admin("GET /api/admin/orders/{id}/cards", a.adminOrderCards)
	admin(orderActions, a.orderAction)
	admin("GET /api/admin/settings", a.readSettings)
	admin("POST /api/admin/settings", a.saveSettings)
	admin("POST /api/admin/images/{name}", a.saveImage)
	admin("POST /api/admin/telegram", a.saveTelegram)
	admin("POST /api/admin/telegram/test", a.testTelegram)
	admin("POST /api/admin/telegram/chats", a.findTelegramChats)
	admin("POST /api/admin/password", a.changePassword)
	admin("GET /api/admin/logs", a.listLogs)
	mux.HandleFunc("/api/", func(w http.ResponseWriter, _ *http.Request) { respond(w, nil, &userError{404, "接口不存在"}) })
	mux.HandleFunc("/", serveWeb)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'none'")
		h.Set("Cache-Control", "no-store")
		if a.public {
			h.Set("X-Robots-Tag", "noindex, nofollow")
		}
		mux.ServeHTTP(w, r)
	})
}

func respond(w http.ResponseWriter, data any, err error) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err != nil {
		var p *userError
		if !errors.As(err, &p) {
			log.Print("内部错误：", err)
			p = &userError{500, "系统出错，请稍后重试"}
		}
		w.WriteHeader(p.status)
		data = map[string]string{"error": p.message}
	}
	json.NewEncoder(w).Encode(data)
}

func bind(w http.ResponseWriter, r *http.Request, out any, limit int64) error {
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, limit))
	d.DisallowUnknownFields()
	if err := d.Decode(out); err != nil {
		var large *http.MaxBytesError
		if errors.As(err, &large) {
			return &userError{413, "提交的内容太大"}
		}
		return invalid("提交的内容格式不正确")
	}
	return nil
}

// clientIP 只在 TRUST_PROXY=true 时读取代理头，并且只信最后一跳写入的值。
func (a *app) clientIP(r *http.Request) string {
	if a.trustProxy {
		hops := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
		if ip := net.ParseIP(strings.TrimSpace(hops[len(hops)-1])); ip != nil {
			return ip.String()
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
func (a *app) https(r *http.Request) bool {
	return r.TLS != nil || (a.trustProxy && r.Header.Get("X-Forwarded-Proto") == "https")
}

func (a *app) tx(f func(*sql.Tx) error) error {
	tx, err := a.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = f(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// record 写操作日志。不要把卡密、密钥或令牌写进 detail。
func (a *app) record(tx *sql.Tx, r *http.Request, action, detail string) error {
	ip := a.clientIP(r)
	if a.public {
		ip = "" // 其他访客也能看到日志
	}
	_, err := tx.Exec("INSERT INTO logs(time,action,detail,ip) VALUES(?,?,?,?)", a.now().UnixMilli(), action, detail, ip)
	return err
}

// text 校验单行或多行文本，返回去掉首尾空白的内容。
func text(label, v string, min, max int, multiline bool) (string, error) {
	v = strings.TrimSpace(v)
	n := utf8.RuneCountInString(v)
	if n < min {
		return "", invalid("请填写" + label)
	}
	control := strings.IndexFunc(v, func(c rune) bool { return unicode.IsControl(c) && !(multiline && (c == '\n' || c == '\t')) })
	if n > max || control >= 0 || !utf8.ValidString(v) {
		return "", invalid(label + "太长或含有无效字符")
	}
	return v, nil
}

func serveWeb(w http.ResponseWriter, r *http.Request) {
	files, err := fs.Sub(static, "static")
	if err != nil {
		http.Error(w, "页面不可用", 500)
		return
	}
	name := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
	if info, err := fs.Stat(files, name); name != "" && err == nil && !info.IsDir() {
		if strings.HasPrefix(name, "assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		http.ServeFileFS(w, r, files, name)
		return
	}
	if strings.HasPrefix(name, "assets/") {
		http.NotFound(w, r)
		return
	}
	index, err := fs.ReadFile(files, "index.html")
	if err != nil {
		http.Error(w, "前端尚未构建，请先运行 make build", 503)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(index)
}
