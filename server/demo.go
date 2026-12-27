package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
)

// seedDemo 写入虚构的商品和卡密。
func (a *app) seedDemo() error {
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
	return a.tx(func(tx *sql.Tx) error {
		raw, _ := json.Marshal(settings{Name: "小卡铺", Slogan: "数字商品，付款确认后自动发货",
			Notice: "这是演示店铺，商品和卡密都是虚构的，不会真实收款。", Support: "演示客服 demo@example.com", Accent: "#2563eb"})
		if err := putSetting(tx, "shop", string(raw)); err != nil {
			return err
		}
		for i, p := range products {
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
		return nil
	})
}
