package main

import (
	"bytes"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"
)

var accentPattern = regexp.MustCompile("^#[0-9a-f]{6}$")
var imageNames = []string{"logo", "alipay", "wechat"}

type settings struct {
	Name    string `json:"name"`
	Slogan  string `json:"slogan"`
	Notice  string `json:"notice"`
	Support string `json:"support"`
	Accent  string `json:"accent"`
	// Images 记录已上传图片的版本号，换图后浏览器不会用旧缓存。
	Images map[string]string `json:"images"`
}

func getSetting(db queryer, key string) (value string, err error) {
	err = db.QueryRow("SELECT value FROM settings WHERE key=?", key).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		err = nil
	}
	return
}
func putSetting(tx *sql.Tx, key, value string) error {
	_, err := tx.Exec("INSERT INTO settings VALUES(?,?) ON CONFLICT(key) DO UPDATE SET value=excluded.value", key, value)
	return err
}

func (a *app) loadSettings(db queryer) (settings, error) {
	s := settings{Name: "我的小店", Slogan: "数字商品，付款确认后自动发货", Accent: "#2563eb"}
	raw, err := getSetting(db, "shop")
	if err == nil && raw != "" {
		err = json.Unmarshal([]byte(raw), &s)
	}
	s.Images = map[string]string{}
	for _, name := range imageNames {
		if err != nil {
			return s, err
		}
		if raw, err = getSetting(db, "image:"+name); raw != "" {
			s.Images[name] = digest(raw)[:12]
		}
	}
	return s, err
}

// methods 返回能用的付款方式。没有上传收款码的不显示，演示模式用占位图。
func (a *app) methods(db queryer) ([]string, error) {
	out := []string{}
	for _, name := range []string{"alipay", "wechat"} {
		raw, err := getSetting(db, "image:"+name)
		if err != nil {
			return nil, err
		}
		if raw != "" || a.demo {
			out = append(out, name)
		}
	}
	return out, nil
}

func (a *app) readSettings(http.ResponseWriter, *http.Request) (any, error) {
	var out struct {
		settings
		Demo     bool         `json:"demo"`
		Telegram telegramView `json:"telegram"`
	}
	out.Demo = a.demo
	err := a.tx(func(tx *sql.Tx) (err error) {
		if out.settings, err = a.loadSettings(tx); err != nil {
			return
		}
		out.Telegram, err = a.telegramView(tx)
		return
	})
	return out, err
}

func (a *app) saveSettings(w http.ResponseWriter, r *http.Request) (any, error) {
	if a.demo {
		return nil, invalid("演示模式不能修改店铺信息和收款码")
	}
	var in struct{ Name, Slogan, Notice, Support, Accent string }
	err := bind(w, r, &in, 16<<10)
	if err != nil {
		return nil, err
	}
	s := settings{Accent: strings.ToLower(in.Accent)}
	if s.Name, err = text("店铺名称", in.Name, 1, 20, false); err != nil {
		return nil, err
	}
	if s.Slogan, err = text("店铺简介", in.Slogan, 0, 60, false); err != nil {
		return nil, err
	}
	if s.Notice, err = text("公告", in.Notice, 0, 500, true); err != nil {
		return nil, err
	}
	if s.Support, err = text("客服联系方式", in.Support, 0, 120, false); err != nil {
		return nil, err
	}
	if !accentPattern.MatchString(s.Accent) {
		return nil, invalid("请选择主题色")
	}
	raw, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	return true, a.tx(func(tx *sql.Tx) error {
		if err := putSetting(tx, "shop", string(raw)); err != nil {
			return err
		}
		return a.record(tx, r, "修改店铺信息", s.Name)
	})
}

func (a *app) saveImage(w http.ResponseWriter, r *http.Request) (any, error) {
	if a.demo {
		return nil, invalid("演示模式不能修改店铺信息和收款码")
	}
	name := r.PathValue("name")
	if !slices.Contains(imageNames, name) {
		return nil, &userError{404, "图片不存在"}
	}
	var in struct{ Data string } // base64，空表示删除
	if err := bind(w, r, &in, 2<<20); err != nil {
		return nil, err
	}
	label := map[string]string{"logo": "店标", "alipay": "支付宝收款码", "wechat": "微信收款码"}[name]
	if in.Data != "" {
		raw, err := base64.StdEncoding.DecodeString(in.Data)
		if err != nil {
			return nil, invalid("图片格式不正确")
		}
		if len(raw) > 1<<20 {
			return nil, invalid("图片不能超过 1 MB")
		}
		config, _, err := image.DecodeConfig(bytes.NewReader(raw))
		if err != nil {
			return nil, invalid("请上传 PNG 或 JPG 图片")
		}
		if config.Width > 4096 || config.Height > 4096 {
			return nil, invalid("图片边长不能超过 4096 像素")
		}
	}
	return true, a.tx(func(tx *sql.Tx) error {
		if err := putSetting(tx, "image:"+name, in.Data); err != nil {
			return err
		}
		action := "上传"
		if in.Data == "" {
			action = "删除"
		}
		return a.record(tx, r, action+label, "")
	})
}

func (a *app) image(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if !slices.Contains(imageNames, name) {
		http.NotFound(w, r)
		return
	}
	data, err := getSetting(a.db, "image:"+name)
	if err != nil || data == "" {
		http.NotFound(w, r)
		return
	}
	raw, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", http.DetectContentType(raw))
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("ETag", `"`+digest(data)[:12]+`"`)
	http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(raw))
}

func (a *app) overview(http.ResponseWriter, *http.Request) (any, error) {
	type day struct {
		Date   string `json:"date"`
		Amount int64  `json:"amount"`
	}
	var out struct {
		Days        []day     `json:"days"`
		TodayCount  int       `json:"todayCount"`
		TodayAmount int64     `json:"todayAmount"`
		MonthCount  int       `json:"monthCount"`
		MonthAmount int64     `json:"monthAmount"`
		Claimed     int       `json:"claimed"`
		Low         []product `json:"low"`
		HasPayment  bool      `json:"hasPayment"`
		HasProduct  bool      `json:"hasProduct"`
		Demo        bool      `json:"demo"`
	}
	out.Low, out.Demo = []product{}, a.demo
	now := a.now().In(time.Local)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local).UnixMilli()
	month := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local).UnixMilli()
	err := a.tx(func(tx *sql.Tx) error {
		const sales = "SELECT count(*),coalesce(sum(amount),0) FROM orders WHERE status='delivered' AND delivered_at>=?"
		if err := tx.QueryRow(sales, today).Scan(&out.TodayCount, &out.TodayAmount); err != nil {
			return err
		}
		if err := tx.QueryRow(sales, month).Scan(&out.MonthCount, &out.MonthAmount); err != nil {
			return err
		}
		for i := -6; i <= 0; i++ {
			from := time.Date(now.Year(), now.Month(), now.Day()+i, 0, 0, 0, 0, time.Local)
			d := day{Date: from.Format("01/02")}
			if err := tx.QueryRow("SELECT coalesce(sum(amount),0) FROM orders WHERE status='delivered' AND delivered_at>=? AND delivered_at<?",
				from.UnixMilli(), from.AddDate(0, 0, 1).UnixMilli()).Scan(&d.Amount); err != nil {
				return err
			}
			out.Days = append(out.Days, d)
		}
		if err := tx.QueryRow("SELECT count(*) FROM orders WHERE status='claimed'").Scan(&out.Claimed); err != nil {
			return err
		}
		methods, err := a.methods(tx)
		if err != nil {
			return err
		}
		out.HasPayment = len(methods) > 0
		products, err := listProducts(tx, true)
		out.HasProduct = len(products) > 0
		for _, p := range products {
			if p.Stock <= 3 {
				out.Low = append(out.Low, p)
			}
		}
		return err
	})
	return out, err
}

func (a *app) listLogs(http.ResponseWriter, *http.Request) (any, error) {
	type entry struct {
		Time   int64  `json:"time"`
		Action string `json:"action"`
		Detail string `json:"detail"`
		IP     string `json:"ip"`
	}
	rows, err := a.db.Query("SELECT time,action,detail,ip FROM logs ORDER BY id DESC LIMIT 200")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []entry{}
	for rows.Next() {
		var e entry
		if err = rows.Scan(&e.Time, &e.Action, &e.Detail, &e.IP); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
