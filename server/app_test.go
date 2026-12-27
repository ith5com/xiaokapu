package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

type rig struct {
	t      *testing.T
	a      *app
	h      http.Handler
	cookie *http.Cookie
	ip     string
	clock  time.Time
}

func newRig(t *testing.T) *rig {
	t.Helper()
	t.Setenv("ADMIN_PASSWORD", "test-password")
	a, err := open(t.TempDir(), false)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { a.background.Wait(); a.db.Close() })
	r := &rig{t: t, a: a, h: a.routes(), ip: "192.0.2.1", clock: time.Unix(1800000000, 0)}
	a.now = func() time.Time { return r.clock }
	return r
}

func (r *rig) do(method, path string, body any, headers ...string) (int, map[string]any, []byte) {
	raw, _ := json.Marshal(body)
	req := httptest.NewRequest(method, "http://shop.test"+path, bytes.NewReader(raw))
	req.RemoteAddr = r.ip + ":1234"
	if r.cookie != nil {
		req.AddCookie(r.cookie)
	}
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	w := httptest.NewRecorder()
	r.h.ServeHTTP(w, req)
	for _, c := range w.Result().Cookies() {
		if c.Name == cookieName {
			r.cookie = c
		}
	}
	var out map[string]any
	json.Unmarshal(w.Body.Bytes(), &out)
	return w.Code, out, w.Body.Bytes()
}
func (r *rig) want(status int, method, path string, body any, headers ...string) map[string]any {
	r.t.Helper()
	code, out, raw := r.do(method, path, body, headers...)
	if code != status {
		r.t.Fatalf("%s %s = %d，期望 %d：%s", method, path, code, status, raw)
	}
	return out
}

// enter 完成首次登录并绑定验证器，返回验证器密钥。
func (r *rig) enter() []byte {
	r.t.Helper()
	if out := r.want(200, "POST", "/api/admin/login", M{"password": "test-password"}); out["needsBinding"] != true {
		r.t.Fatal(out)
	}
	out := r.want(200, "POST", "/api/admin/authenticator", M{})
	secret, err := base32Text.DecodeString(out["secret"].(string))
	if err != nil {
		r.t.Fatal(err)
	}
	r.want(200, "POST", "/api/admin/authenticator/bind", M{"code": totpCode(secret, r.clock.Unix()/30)})
	return secret
}

type M = map[string]any

// stock 建一个 12.50 元的商品并导入 n 条卡密。
func (r *rig) stock(n int) {
	r.t.Helper()
	r.enter()
	var b bytes.Buffer
	png.Encode(&b, image.NewGray(image.Rect(0, 0, 8, 8)))
	r.want(200, "POST", "/api/admin/images/alipay", M{"data": base64.StdEncoding.EncodeToString(b.Bytes())})
	r.want(200, "POST", "/api/admin/products", M{"name": "测试卡", "icon": "card", "price": 1250, "maxQuantity": 5, "enabled": true})
	lines := []string{}
	for i := range n {
		lines = append(lines, "SECRET-CARD-"+string(rune('A'+i)))
	}
	if n > 0 {
		r.want(200, "POST", "/api/admin/products/1/cards", M{"cards": strings.Join(lines, "\n")})
	}
}
func (r *rig) buy(quantity int) (id, key string) {
	r.t.Helper()
	out := r.want(200, "POST", "/api/orders", M{"product": 1, "quantity": quantity, "amount": 1250 * quantity, "contact": "a@example.com", "method": "alipay"})
	return out["order"].(M)["id"].(string), out["key"].(string)
}
func (r *rig) stockLeft() float64 {
	r.t.Helper()
	return r.want(200, "GET", "/api/shop", nil)["products"].([]any)[0].(M)["stock"].(float64)
}

func TestPurchaseFlow(t *testing.T) {
	r := newRig(t)
	r.stock(3)
	id, key := r.buy(2)
	if r.stockLeft() != 1 {
		t.Fatal("下单后应预留库存")
	}
	path := "/api/orders/" + id
	r.want(409, "GET", path+"/cards", nil, customerHeader, key)
	if o := r.want(200, "POST", path+"/paid", M{}, customerHeader, key); o["status"] != "claimed" {
		t.Fatal(o)
	}
	r.want(409, "GET", path+"/cards", nil, customerHeader, key)
	// 申报付款后不会过期
	r.clock = r.clock.Add(2 * time.Hour)
	if o := r.want(200, "GET", path, nil, customerHeader, key); o["status"] != "claimed" {
		t.Fatal(o)
	}
	r.want(200, "POST", "/api/admin/orders/"+id+"/confirm", M{"ref": "pay-1"})
	r.want(409, "POST", "/api/admin/orders/"+id+"/confirm", M{"ref": "pay-2"})
	_, _, raw := r.do("GET", path+"/cards", nil, customerHeader, key)
	if string(raw) != "[\"SECRET-CARD-A\",\"SECRET-CARD-B\"]\n" {
		t.Fatalf("卡密不对：%s", raw)
	}
	if o := r.want(200, "GET", path, nil, customerHeader, key); o["paymentRef"] != nil {
		t.Fatal("收款流水号不能给顾客看")
	}
	// 同一流水号不能确认两笔订单
	second, _ := r.buy(1)
	r.want(409, "POST", "/api/admin/orders/"+second+"/confirm", M{"ref": "pay-1"})
	r.want(200, "POST", "/api/admin/orders/"+second+"/confirm", M{})
	r.want(409, "POST", "/api/admin/orders/"+second+"/cancel", M{})
	r.want(400, "POST", "/api/admin/orders/"+second+"/refund", M{})
	r.want(200, "POST", "/api/admin/orders/"+second+"/refund", M{"note": "已原路退回"})
	if r.stockLeft() != 0 {
		t.Fatal("已发出的卡密退款后不能重新上架")
	}
}

func TestOrderPrivacy(t *testing.T) {
	r := newRig(t)
	r.stock(3)
	id, key := r.buy(1)
	_, other := r.buy(1)
	r.want(200, "POST", "/api/admin/orders/"+id+"/confirm", M{})
	for _, wrong := range []string{"", other, key + "a"} {
		for _, path := range []string{"", "/cards"} {
			r.want(404, "GET", "/api/orders/"+id+path, nil, customerHeader, wrong)
		}
		r.want(404, "POST", "/api/orders/"+id+"/paid", M{}, customerHeader, wrong)
	}
	// 数据库文件里不能出现卡密或查单凭证原文
	files, _ := filepath.Glob(filepath.Join(r.a.dir, "shop.db*"))
	for _, name := range files {
		raw, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Contains(raw, []byte("SECRET-CARD")) || bytes.Contains(raw, []byte(key)) {
			t.Fatal(name + " 含有明文")
		}
	}
}

func TestConcurrentBuyersNeverOversell(t *testing.T) {
	r := newRig(t)
	r.stock(5)
	var wg sync.WaitGroup
	var mu sync.Mutex
	won := []string{}
	for i := range 20 {
		wg.Go(func() {
			raw, _ := json.Marshal(M{"product": 1, "quantity": 1, "amount": 1250, "contact": "buyer", "method": "alipay"})
			req := httptest.NewRequest("POST", "http://shop.test/api/orders", bytes.NewReader(raw))
			req.RemoteAddr = "198.51.100." + string(rune('0'+i%10)) + string(rune('0'+i/10)) + ":1"
			w := httptest.NewRecorder()
			r.h.ServeHTTP(w, req)
			if w.Code == 200 {
				var out struct{ Order order }
				json.Unmarshal(w.Body.Bytes(), &out)
				mu.Lock()
				won = append(won, out.Order.ID)
				mu.Unlock()
			} else if w.Code != 409 {
				t.Errorf("意外状态 %d：%s", w.Code, w.Body)
			}
		})
	}
	wg.Wait()
	if len(won) != 5 {
		t.Fatalf("5 份库存成交了 %d 单", len(won))
	}
	// 同一订单并发确认只能成功一次
	ok := 0
	for range 10 {
		wg.Go(func() {
			req := httptest.NewRequest("POST", "http://shop.test/api/admin/orders/"+won[0]+"/confirm", strings.NewReader("{}"))
			req.AddCookie(r.cookie)
			w := httptest.NewRecorder()
			r.h.ServeHTTP(w, req)
			if w.Code == 200 {
				mu.Lock()
				ok++
				mu.Unlock()
			}
		})
	}
	wg.Wait()
	var sold int
	r.a.db.QueryRow("SELECT count(*) FROM cards WHERE status='sold'").Scan(&sold)
	if ok != 1 || sold != 1 {
		t.Fatalf("确认成功 %d 次，发出 %d 份", ok, sold)
	}
}

func TestExpiryAndLatePayment(t *testing.T) {
	r := newRig(t)
	r.stock(1)
	id, key := r.buy(1)
	r.want(409, "POST", "/api/orders", M{"product": 1, "quantity": 1, "amount": 1250, "contact": "abc", "method": "alipay"})
	r.clock = r.clock.Add(payWindow)
	if r.stockLeft() != 1 {
		t.Fatal("过期订单应释放库存")
	}
	second, _ := r.buy(1)
	// 过期后才付款也能申报，但库存已被别人占用时不能发货
	r.want(200, "POST", "/api/orders/"+id+"/paid", M{}, customerHeader, key)
	r.want(409, "POST", "/api/admin/orders/"+id+"/confirm", M{})
	r.want(200, "POST", "/api/admin/orders/"+second+"/cancel", M{})
	r.want(200, "POST", "/api/admin/orders/"+id+"/confirm", M{})
}

func TestOrderValidation(t *testing.T) {
	r := newRig(t)
	r.stock(9)
	good := func() M {
		return M{"product": 1, "quantity": 1, "amount": 1250, "contact": "abc", "method": "alipay"}
	}
	for name, c := range map[string]struct {
		key    string
		value  any
		status int
	}{
		"低价": {"amount", 1, 409}, "零份": {"quantity", 0, 400}, "负数": {"quantity", -1, 400}, "超限购": {"quantity", 6, 400},
		"无收款码": {"method", "wechat", 400}, "空联系方式": {"contact", " ", 400}, "不存在": {"product", 99, 409}, "多余字段": {"status", "delivered", 400},
	} {
		body := good()
		body[c.key] = c.value
		r.ip = "203.0.113." + string(rune('1'+len(name)%9))
		if code, _, raw := r.do("POST", "/api/orders", body); code != c.status {
			t.Errorf("%s：%d %s", name, code, raw)
		}
	}
	r.ip = "192.0.2.50"
	for i := range maxOpenOrders {
		if i == 5 {
			r.clock = r.clock.Add(time.Minute)
		}
		r.want(200, "POST", "/api/orders", good())
	}
	r.want(429, "POST", "/api/orders", good())
}

func TestAdminAccess(t *testing.T) {
	r := newRig(t)
	for _, path := range []string{"overview", "products", "orders", "settings", "logs", "products/1/cards", "orders/x/cards"} {
		r.want(401, "GET", "/api/admin/"+path, nil)
	}
	for _, path := range []string{"products", "settings", "telegram", "password", "images/logo", "orders/x/confirm"} {
		r.want(401, "POST", "/api/admin/"+path, M{})
	}
	r.want(404, "POST", "/api/orders/x/simulate", M{}) // 正式模式没有模拟收款
	secret := r.enter()
	if !r.cookie.HttpOnly || r.cookie.SameSite != http.SameSiteStrictMode {
		t.Fatal("登录凭证属性不对")
	}
	r.want(200, "GET", "/api/admin/overview", nil)
	r.want(403, "POST", "/api/admin/products", M{}, "Origin", "https://evil.test")
	r.want(403, "POST", "/api/admin/products", M{}, "Sec-Fetch-Site", "same-site")
	r.want(403, "POST", "/api/admin/products", M{}, "Sec-Fetch-Site", "cross-site")

	login := func(status int, password, code string) {
		t.Helper()
		r.want(status, "POST", "/api/admin/login", M{"password": password, "code": code})
	}
	now := func() string { return totpCode(secret, r.clock.Unix()/30) }
	login(400, "test-password", now()) // 绑定时用过
	r.clock = r.clock.Add(time.Minute)
	login(400, "wrong-password", now())
	login(400, "test-password", "")
	login(200, "test-password", now())
	login(400, "test-password", now())

	r.clock = r.clock.Add(time.Minute)
	old := r.cookie
	r.want(400, "POST", "/api/admin/password", M{"current": "test-password", "password": "too-short", "code": now()})
	r.want(200, "POST", "/api/admin/password", M{"current": "test-password", "password": "a-new-password", "code": now()})
	r.want(200, "GET", "/api/admin/overview", nil)
	r.cookie = old
	r.want(401, "GET", "/api/admin/overview", nil)
	r.clock = r.clock.Add(time.Minute)
	login(400, "test-password", now())
	login(200, "a-new-password", now())

	// 知道密码的人连续猜动态码会被暂停，正确的动态码也要等
	r.clock = r.clock.Add(time.Minute)
	bad := "000000"
	if now() == bad {
		bad = "000001"
	}
	for i := range guessLimit {
		r.ip = "203.0.113." + string(rune('1'+i))
		login(400, "a-new-password", bad)
	}
	login(429, "a-new-password", now())
	login(400, "wrong-password", now())
	r.clock = r.clock.Add(guessPause)
	login(200, "a-new-password", now())

	// 换密码或解除验证器后要重新绑定
	if err := r.a.resetAuthenticator(); err != nil {
		t.Fatal(err)
	}
	r.want(401, "GET", "/api/admin/overview", nil)
	password, err := r.a.resetPassword()
	if err != nil {
		t.Fatal(err)
	}
	if out := r.want(200, "POST", "/api/admin/login", M{"password": password}); out["needsBinding"] != true {
		t.Fatal(out)
	}
}

func TestFirstLoginCanOnlyBind(t *testing.T) {
	r := newRig(t)
	r.want(401, "POST", "/api/admin/authenticator", M{})
	r.want(200, "POST", "/api/admin/login", M{"password": "test-password"})
	first := r.cookie
	r.want(401, "GET", "/api/admin/overview", nil)
	r.want(401, "POST", "/api/admin/settings", M{})
	r.want(409, "POST", "/api/admin/authenticator/bind", M{"code": "123456"})
	r.cookie = nil
	r.enter()
	r.want(409, "POST", "/api/admin/authenticator", M{}) // 已绑定后不能换掉
	owner := r.cookie
	r.cookie = first
	r.want(401, "POST", "/api/admin/authenticator", M{}) // 另一个首次登录已失效
	r.cookie = owner
	r.want(200, "GET", "/api/admin/overview", nil)
}

func TestSessionLifetime(t *testing.T) {
	r := newRig(t)
	r.enter()
	start := r.clock
	for r.clock.Sub(start) < sessionMax-2*time.Hour {
		r.clock = r.clock.Add(2 * time.Hour)
		if r.clock.Sub(start) < sessionMax {
			r.want(200, "GET", "/api/admin/overview", nil)
		}
	}
	r.clock = start.Add(sessionMax)
	r.want(401, "GET", "/api/admin/overview", nil)

	r = newRig(t)
	r.enter()
	r.clock = r.clock.Add(sessionIdle)
	r.want(401, "GET", "/api/admin/overview", nil)
}

func TestEncryptionIsBoundToPlace(t *testing.T) {
	r := newRig(t)
	sealed := r.a.encrypt("a", "secret")
	if v, err := r.a.decrypt("a", sealed); err != nil || v != "secret" {
		t.Fatal(v, err)
	}
	for _, c := range [][2]string{{"b", sealed}, {"a", "AAAA"}, {"a", "!"}} {
		if _, err := r.a.decrypt(c[0], c[1]); err == nil {
			t.Fatal("应当解密失败", c)
		}
	}
}

func TestLimiter(t *testing.T) {
	var l limiter
	now := time.Unix(0, 0)
	for i := range 11 {
		if l.allow("k", 10, now) != (i < 10) {
			t.Fatal(i)
		}
	}
	if !l.allow("other", 10, now) || !l.allow("k", 10, now.Add(6*time.Second)) || l.allow("k", 10, now.Add(6*time.Second)) {
		t.Fatal("令牌应匀速补回")
	}
	r := newRig(t)
	req := httptest.NewRequest("GET", "/", nil)
	req.RemoteAddr = "[2001:db8:1:2:3::9]:80"
	if got := r.a.source(req); got != "2001:db8:1:2::/64" {
		t.Fatal(got)
	}
}

func TestTOTPReference(t *testing.T) { // RFC 6238 附录 B
	for at, want := range map[int64]string{59: "287082", 1111111109: "081804", 2000000000: "279037"} {
		if got := totpCode([]byte("12345678901234567890"), at/30); got != want {
			t.Fatalf("%d：%s，期望 %s", at, got, want)
		}
	}
}

func TestCardsAndProducts(t *testing.T) {
	r := newRig(t)
	r.stock(2)
	out := r.want(200, "POST", "/api/admin/products/1/cards", M{"cards": "SECRET-CARD-A\r\n\nNEW-CARD\nNEW-CARD"})
	if out["added"] != 1.0 || out["skipped"] != 2.0 {
		t.Fatal(out)
	}
	r.want(404, "POST", "/api/admin/products/9/cards", M{"cards": "x"})
	r.buy(1)
	r.want(409, "DELETE", "/api/admin/cards/1", nil)
	r.want(200, "DELETE", "/api/admin/cards/2", nil)
	r.want(409, "DELETE", "/api/admin/products/1", nil)
	r.want(400, "POST", "/api/admin/images/logo", M{"data": base64.StdEncoding.EncodeToString([]byte("<svg onload=alert(1)>"))})
	r.want(400, "POST", "/api/admin/settings", M{"name": "店", "accent": "red;}"})
}

func TestKeyMismatchStopsStartup(t *testing.T) {
	dir := t.TempDir()
	a, err := open(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	a.db.Close()
	path := filepath.Join(dir, "secret.key")
	os.WriteFile(path, []byte(base64.StdEncoding.EncodeToString(randomBytes(32))), 0o600)
	if _, err = open(dir, false); err == nil {
		t.Fatal("换了密钥应拒绝启动")
	}
	os.Remove(path)
	if _, err = open(dir, false); err == nil {
		t.Fatal("丢了密钥不能自动生成新的")
	}
}

func TestTelegram(t *testing.T) {
	r := newRig(t)
	r.stock(2)
	got := make(chan string, 4)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, q *http.Request) {
		raw, _ := io.ReadAll(q.Body)
		got <- q.URL.Path + string(raw)
		w.Write([]byte(`{"ok":true,"result":[]}`))
	}))
	r.a.telegramAPI = server.URL
	token := "123456:" + strings.Repeat("a", 35)
	r.want(200, "POST", "/api/admin/telegram", M{"token": token, "chat": "42", "onCreated": true, "onClaimed": true})
	if _, _, raw := r.do("GET", "/api/admin/settings", nil); bytes.Contains(raw, []byte(token)) {
		t.Fatal("接口不能返回 Token")
	}
	id, key := r.buy(1)
	r.a.background.Wait()
	if m := <-got; !strings.Contains(m, id) || strings.Contains(m, key) || strings.Contains(m, "SECRET") || strings.Contains(m, "a@example.com") {
		t.Fatal(m)
	}
	server.Close()
	_, _, raw := r.do("POST", "/api/admin/telegram/test", M{})
	if bytes.Contains(raw, []byte(token)) {
		t.Fatal("报错泄露了 Token")
	}
}

func TestDemoIsSeparate(t *testing.T) {
	dir := t.TempDir()
	a, err := open(dir, true)
	if err != nil {
		t.Fatal(err)
	}
	r := &rig{t: t, a: a, h: a.routes(), ip: "192.0.2.1"}
	shop := r.want(200, "GET", "/api/shop", nil)
	p := shop["products"].([]any)[0].(M)
	out := r.want(200, "POST", "/api/orders", M{"product": p["id"], "quantity": 1, "amount": p["price"], "contact": "demo", "method": "wechat"})
	path := "/api/orders/" + out["order"].(M)["id"].(string)
	if o := r.want(200, "POST", path+"/simulate", M{}, customerHeader, out["key"].(string)); o["status"] != "delivered" {
		t.Fatal(o)
	}
	r.want(200, "POST", "/api/admin/login", M{"password": demoPassword})
	for _, path := range []string{"password", "settings", "images/alipay", "telegram"} {
		r.want(400, "POST", "/api/admin/"+path, M{})
	}
	a.db.Close()
	t.Setenv("ADMIN_PASSWORD", "live-password")
	live, err := open(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	defer live.db.Close()
	r = &rig{t: t, a: live, h: live.routes(), ip: "192.0.2.1"}
	r.want(400, "POST", "/api/admin/login", M{"password": demoPassword})
	if n := len(r.want(200, "GET", "/api/shop", nil)["products"].([]any)); n != 0 {
		t.Fatal("正式店铺出现了演示商品")
	}
}

func TestClientIP(t *testing.T) {
	r := newRig(t)
	req := httptest.NewRequest("GET", "/", nil)
	req.RemoteAddr = "192.0.2.9:80"
	req.Header.Set("X-Forwarded-For", "1.1.1.1, 2.2.2.2")
	if got := r.a.clientIP(req); got != "192.0.2.9" {
		t.Fatal(got)
	}
	r.a.trustProxy = true
	if got := r.a.clientIP(req); got != "2.2.2.2" {
		t.Fatal(got)
	}
}

func TestPublicDemo(t *testing.T) {
	a, err := open(t.TempDir(), true)
	if err != nil {
		t.Fatal(err)
	}
	defer a.db.Close()
	if a.openToPublic("javascript:alert(1)", "x") == nil {
		t.Fatal("推广链接必须是 https")
	}
	if err = a.openToPublic("https://example.com/", "看看"); err != nil {
		t.Fatal(err)
	}
	r := &rig{t: t, a: a, ip: "203.0.113.77", clock: time.Now()}
	a.now = func() time.Time { return r.clock }
	r.h = a.routes()
	shop := r.want(200, "GET", "/api/shop", nil)
	if shop["public"] != true || shop["promo"].(M)["url"] != "https://example.com/" {
		t.Fatal(shop)
	}
	r.want(401, "GET", "/api/admin/orders", nil)
	r.want(200, "POST", "/api/admin/login", M{})
	for _, path := range []string{"products", "products/1/cards", "settings", "images/alipay", "telegram", "telegram/test", "telegram/chats", "password"} {
		r.want(403, "POST", "/api/admin/"+path, M{})
	}
	r.want(403, "DELETE", "/api/admin/products/1", nil)
	r.want(403, "DELETE", "/api/admin/cards/1", nil)

	// 访客写的文字和 IP 不能出现在共用后台里
	body := M{"product": 1, "quantity": 1, "amount": 1800, "contact": "13800000000", "method": "alipay"}
	out := r.want(200, "POST", "/api/orders", body)
	id := out["order"].(M)["id"].(string)
	r.want(200, "POST", "/api/admin/orders/"+id+"/confirm", M{"ref": "my-advert", "note": "my-advert"})
	r.want(200, "POST", "/api/admin/orders/"+id+"/refund", M{"ref": "my-advert", "note": "my-advert"})
	for _, path := range []string{"orders", "logs", "overview"} {
		_, _, raw := r.do("GET", "/api/admin/"+path, nil)
		for _, leak := range []string{"13800000000", "my-advert", r.ip} {
			if bytes.Contains(raw, []byte(leak)) {
				t.Fatalf("%s 泄露了 %s", path, leak)
			}
		}
	}
	// 下单次数有上限，重置后恢复，已登录的访客不会被踢出
	for i := 1; i < publicOrders; i++ {
		r.clock = r.clock.Add(10 * time.Second)
		o := r.want(200, "POST", "/api/orders", body)
		r.want(200, "POST", "/api/orders/"+o["order"].(M)["id"].(string)+"/simulate", M{}, customerHeader, o["key"].(string))
	}
	r.clock = r.clock.Add(time.Minute)
	r.want(429, "POST", "/api/orders", body)
	if err = a.resetDemo(); err != nil {
		t.Fatal(err)
	}
	r.want(200, "POST", "/api/orders", body)
	r.want(200, "GET", "/api/admin/overview", nil)
	if p := r.want(200, "GET", "/api/shop", nil)["products"].([]any)[0].(M); p["id"] != 1.0 {
		t.Fatal("重置后商品编号变了", p)
	}
}

func TestResetOnlyInDemo(t *testing.T) {
	r := newRig(t)
	r.stock(1)
	if r.a.resetDemo() == nil || r.stockLeft() != 1 {
		t.Fatal("正式店铺不能被重置")
	}
}
