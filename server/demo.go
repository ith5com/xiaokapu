package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	demoContact  = "visitor@example.com"
	publicOrders = 30 // 公开体验时，每个来源每小时最多下单次数
)

// openToPublic 切换到公开体验模式。
func (a *app) openToPublic(link, label string) error {
	if link != "" {
		if !strings.HasPrefix(link, "https://") {
			return errors.New("PROMO_URL 需要以 https:// 开头")
		}
		a.promo = &promo{link, label}
	}
	a.public = true
	return a.resetDemo()
}

// resetDemo 把演示数据恢复原样，已登录的访客不受影响。
func (a *app) resetDemo() error {
	return a.tx(func(tx *sql.Tx) error {
		if !a.demo {
			return errors.New("只有演示模式可以重置数据")
		}
		_, err := tx.Exec(`DELETE FROM cards; DELETE FROM orders; DELETE FROM products; DELETE FROM logs;
			DELETE FROM sqlite_sequence WHERE name IN ('cards','products','logs');`)
		if err != nil {
			return err
		}
		return a.seedDemo(tx)
	})
}

// seedDemo 写入虚构的商品、卡密和订单。
func (a *app) seedDemo(tx *sql.Tx) error {
	products := []struct {
		name, description, icon string
		price                   int64
		stock                   int
	}{
		{"AI 会员 · 月卡", "演示商品。付款确认后发放兑换码，30 天内有效。", "spark", 1800, 24},
		{"AI 会员 · 年卡", "演示商品。一次开通 12 个月，比月卡省 40%。", "crown", 12800, 12},
		{"礼品卡 50 元", "演示商品。面值 50 元，兑换后存入账户余额。", "gift", 4850, 2},
		{"游戏激活码", "演示商品。每个激活码限用一次。", "game", 3600, 18},
		{"AI 绘图点数包", "演示商品。付款确认后发放点数兑换码。", "gem", 990, 0},
		{"软件授权密钥", "演示商品。单设备永久授权。", "key", 8800, 9},
	}
	notice := "这是演示店铺，商品和卡密都是虚构的，不会真实收款。"
	if a.public {
		notice = "" // 页面顶部已经有体验说明
	}
	raw, _ := json.Marshal(settings{Name: "小卡铺", Slogan: "数字商品，付款确认后自动发货",
		Notice: notice, Support: "演示客服 demo@example.com", Accent: "#2563eb"})
	if err := putSetting(tx, "shop", string(raw)); err != nil {
		return err
	}
	for i, p := range products {
		if a.public && p.stock > 2 {
			p.stock *= 20 // 体验的人多，避免很快卖空
		}
		res, err := tx.Exec("INSERT INTO products(name,description,icon,price,max_quantity,sort) VALUES(?,?,?,?,5,?)",
			p.name, p.description, p.icon, p.price, i)
		if err != nil {
			return err
		}
		id, _ := res.LastInsertId()
		for n := range p.stock {
			line := fmt.Sprintf("DEMO-%d-%04d-%s", id, n+1, base32Text.EncodeToString(randomBytes(5)))
			mark := a.fingerprint("card", line)
			if _, err = tx.Exec("INSERT INTO cards(product_id,sealed,fingerprint,tail,created_at) VALUES(?,?,?,?,?)",
				id, a.encrypt(cardScope(id, mark), line), mark, cardTail(line), a.now().UnixMilli()); err != nil {
				return err
			}
		}
	}
	// 几笔过去的订单，让后台的趋势和列表有内容可看
	for _, s := range []struct{ product, quantity, daysAgo int }{
		{1, 2, 6}, {4, 1, 5}, {6, 1, 4}, {1, 3, 4}, {4, 2, 3}, {2, 1, 2}, {1, 1, 1}, {6, 1, 1}, {4, 1, 0}, {1, 1, 0},
	} {
		p, at := products[s.product-1], a.now().AddDate(0, 0, -s.daysAgo).Add(-20*time.Minute)
		o := order{ID: newOrderID(at), ProductID: int64(s.product), Quantity: s.quantity}
		if _, err := tx.Exec(`INSERT INTO orders(id,key_hash,product_id,product_name,icon,quantity,amount,contact,method,status,ip_tag,created_at,expires_at,claimed_at)
			VALUES(?,'',?,?,?,?,?,?,'alipay','claimed','',?,?,?)`, o.ID, o.ProductID, p.name, p.icon, o.Quantity, p.price*int64(o.Quantity),
			demoContact, at.UnixMilli(), at.Add(payWindow).UnixMilli(), at.UnixMilli()); err != nil {
			return err
		}
		if s.product == 1 && s.daysAgo == 0 { // 留一笔待核款，可以试着确认收款
			if err := reserve(tx, o); err != nil {
				return err
			}
			continue
		}
		if _, err := a.deliver(tx, o.ID, ""); err != nil {
			return err
		}
		if _, err := tx.Exec("UPDATE orders SET delivered_at=? WHERE id=?", at.Add(5*time.Minute).UnixMilli(), o.ID); err != nil {
			return err
		}
	}
	return nil
}
