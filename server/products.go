package main

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

const maxImport = 5000

// 图标名称和前端 web/src/art.tsx 保持一致。
var productIcons = []string{"spark", "bolt", "gem", "crown", "gift", "key", "music", "game", "book", "cloud", "card"}

type product struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
	Price       int64  `json:"price"`
	MaxQuantity int    `json:"maxQuantity"`
	Sort        int    `json:"sort"`
	Enabled     bool   `json:"enabled"`
	Stock       int    `json:"stock"`
	Reserved    int    `json:"reserved"`
	Sold        int    `json:"sold"`
}

func listProducts(db queryer, onlyEnabled bool) ([]product, error) {
	rows, err := db.Query(`SELECT id,name,description,icon,price,max_quantity,sort,enabled,
		(SELECT count(*) FROM cards WHERE product_id=p.id AND status='available'),
		(SELECT count(*) FROM cards WHERE product_id=p.id AND status='reserved'),
		(SELECT count(*) FROM cards WHERE product_id=p.id AND status='sold')
		FROM products p WHERE enabled OR NOT ? ORDER BY sort,id`, onlyEnabled)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []product{}
	for rows.Next() {
		var p product
		if err = rows.Scan(&p.ID, &p.Name, &p.Description, &p.Icon, &p.Price, &p.MaxQuantity, &p.Sort, &p.Enabled, &p.Stock, &p.Reserved, &p.Sold); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// shop 是顾客端首页数据，只列出公开字段。
func (a *app) shop(http.ResponseWriter, *http.Request) (any, error) {
	type item struct {
		ID          int64  `json:"id"`
		Name        string `json:"name"`
		Description string `json:"description"`
		Icon        string `json:"icon"`
		Price       int64  `json:"price"`
		MaxQuantity int    `json:"maxQuantity"`
		Stock       int    `json:"stock"`
	}
	out := struct {
		settings
		Demo     bool     `json:"demo"`
		Public   bool     `json:"public"`
		Promo    *promo   `json:"promo,omitempty"`
		Methods  []string `json:"methods"`
		Products []item   `json:"products"`
	}{Demo: a.demo, Public: a.public, Promo: a.promo, Products: []item{}}
	err := a.tx(func(tx *sql.Tx) (err error) {
		if err = a.expireOrders(tx); err != nil {
			return
		}
		if out.settings, err = a.loadSettings(tx); err != nil {
			return
		}
		if out.Methods, err = a.methods(tx); err != nil {
			return
		}
		products, err := listProducts(tx, true)
		for _, p := range products {
			out.Products = append(out.Products, item{p.ID, p.Name, p.Description, p.Icon, p.Price, p.MaxQuantity, p.Stock})
		}
		return err
	})
	return out, err
}

func (a *app) adminProducts(http.ResponseWriter, *http.Request) (any, error) {
	return listProducts(a.db, false)
}

func (a *app) saveProduct(w http.ResponseWriter, r *http.Request) (any, error) {
	var in struct {
		ID          int64
		Name        string
		Description string
		Icon        string
		Price       int64
		MaxQuantity int
		Sort        int
		Enabled     bool
	}
	err := bind(w, r, &in, 16<<10)
	if err != nil {
		return nil, err
	}
	if in.Name, err = text("商品名称", in.Name, 1, 40, false); err != nil {
		return nil, err
	}
	if in.Description, err = text("商品说明", in.Description, 0, 500, true); err != nil {
		return nil, err
	}
	switch {
	case !slices.Contains(productIcons, in.Icon):
		return nil, invalid("请选择图标")
	case in.Price < 1 || in.Price > 10_000_000:
		return nil, invalid("价格需在 0.01 至 100000 元之间")
	case in.MaxQuantity < 1 || in.MaxQuantity > 50:
		return nil, invalid("每单限购需在 1 至 50 之间")
	case in.Sort < -9999 || in.Sort > 9999:
		return nil, invalid("排序需在 -9999 至 9999 之间")
	}
	err = a.tx(func(tx *sql.Tx) error {
		if in.ID == 0 {
			res, err := tx.Exec("INSERT INTO products(name,description,icon,price,max_quantity,sort,enabled) VALUES(?,?,?,?,?,?,?)",
				in.Name, in.Description, in.Icon, in.Price, in.MaxQuantity, in.Sort, in.Enabled)
			if err != nil {
				return err
			}
			in.ID, _ = res.LastInsertId()
		} else {
			res, err := tx.Exec("UPDATE products SET name=?,description=?,icon=?,price=?,max_quantity=?,sort=?,enabled=? WHERE id=?",
				in.Name, in.Description, in.Icon, in.Price, in.MaxQuantity, in.Sort, in.Enabled, in.ID)
			if err != nil {
				return err
			}
			if n, _ := res.RowsAffected(); n == 0 {
				return &userError{404, "商品不存在"}
			}
		}
		return a.record(tx, r, "保存商品", fmt.Sprintf("%s · %s 元", in.Name, yuan(in.Price)))
	})
	return map[string]int64{"id": in.ID}, err
}

func pathID(r *http.Request) int64 {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return id
}

func productName(tx *sql.Tx, id int64) (name string, err error) {
	err = tx.QueryRow("SELECT name FROM products WHERE id=?", id).Scan(&name)
	if errors.Is(err, sql.ErrNoRows) {
		err = &userError{404, "商品不存在"}
	}
	return
}

func (a *app) deleteProduct(_ http.ResponseWriter, r *http.Request) (any, error) {
	id := pathID(r)
	return true, a.tx(func(tx *sql.Tx) error {
		name, err := productName(tx, id)
		if err != nil {
			return err
		}
		var used bool
		if err = tx.QueryRow("SELECT EXISTS(SELECT 1 FROM orders WHERE product_id=?) OR EXISTS(SELECT 1 FROM cards WHERE product_id=?)", id, id).Scan(&used); err != nil {
			return err
		}
		if used {
			return &userError{409, "商品已有卡密或订单，不能删除，可以改为下架"}
		}
		if _, err = tx.Exec("DELETE FROM products WHERE id=?", id); err != nil {
			return err
		}
		return a.record(tx, r, "删除商品", name)
	})
}

func cardScope(product int64, fingerprint string) string {
	return fmt.Sprintf("card:%d:%s", product, fingerprint)
}

// importCards 按行导入卡密。同一商品里重复的（包括已售出的）自动跳过。
func (a *app) importCards(w http.ResponseWriter, r *http.Request) (any, error) {
	var in struct{ Cards string }
	if err := bind(w, r, &in, 2<<20); err != nil {
		return nil, err
	}
	lines := []string{}
	for i, line := range strings.Split(in.Cards, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		line, err := text(fmt.Sprintf("第 %d 行", i+1), line, 1, 1000, false)
		if err != nil {
			return nil, err
		}
		lines = append(lines, line)
	}
	if len(lines) == 0 {
		return nil, invalid("请粘贴卡密，每行一条")
	}
	if len(lines) > maxImport {
		return nil, invalid(fmt.Sprintf("每次最多导入 %d 条", maxImport))
	}
	id := pathID(r)
	added := 0
	err := a.tx(func(tx *sql.Tx) error {
		name, err := productName(tx, id)
		if err != nil {
			return err
		}
		for _, line := range lines {
			mark := a.fingerprint("card", line)
			res, err := tx.Exec("INSERT INTO cards(product_id,sealed,fingerprint,tail,created_at) VALUES(?,?,?,?,?) ON CONFLICT(product_id,fingerprint) DO NOTHING",
				id, a.encrypt(cardScope(id, mark), line), mark, cardTail(line), a.now().UnixMilli())
			if err != nil {
				return err
			}
			n, _ := res.RowsAffected()
			added += int(n)
		}
		return a.record(tx, r, "导入卡密", fmt.Sprintf("%s · %d 条", name, added))
	})
	return map[string]int{"added": added, "skipped": len(lines) - added}, err
}

// cardTail 只给足够长的卡密留末 4 位，方便店主辨认。
func cardTail(v string) string {
	if utf8.RuneCountInString(v) < 12 {
		return ""
	}
	runes := []rune(v)
	return string(runes[len(runes)-4:])
}

func (a *app) listCards(_ http.ResponseWriter, r *http.Request) (any, error) {
	type card struct {
		ID        int64  `json:"id"`
		Tail      string `json:"tail"`
		Status    string `json:"status"`
		Order     string `json:"order"`
		CreatedAt int64  `json:"createdAt"`
	}
	rows, err := a.db.Query(`SELECT id,tail,status,coalesce(order_id,''),created_at FROM cards WHERE product_id=?
		ORDER BY status='sold',id DESC LIMIT 200`, pathID(r))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []card{}
	for rows.Next() {
		var c card
		if err = rows.Scan(&c.ID, &c.Tail, &c.Status, &c.Order, &c.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (a *app) deleteCard(_ http.ResponseWriter, r *http.Request) (any, error) {
	return true, a.tx(func(tx *sql.Tx) error {
		res, err := tx.Exec("DELETE FROM cards WHERE id=? AND status='available'", pathID(r))
		if err != nil {
			return err
		}
		if n, _ := res.RowsAffected(); n == 0 {
			return &userError{409, "只能删除未售出且未被订单占用的卡密"}
		}
		return a.record(tx, r, "删除卡密", "编号 "+r.PathValue("id"))
	})
}
