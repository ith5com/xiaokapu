package main

import (
	"crypto/subtle"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	payWindow      = 30 * time.Minute
	maxOpenOrders  = 8 // 同一 IP 未完成订单的上限，防止恶意占库存
	ordersPerPage  = 20
	orderAlphabet  = "23456789ABCDEFGHJKLMNPQRSTUVWXYZ"
	orderColumns   = "id,product_id,product_name,icon,quantity,amount,contact,method,status,coalesce(payment_ref,''),note,created_at,expires_at,claimed_at,delivered_at"
	customerHeader = "X-Order-Key"
)

type order struct {
	ID          string `json:"id"`
	ProductID   int64  `json:"productId"`
	Product     string `json:"product"`
	Icon        string `json:"icon"`
	Quantity    int    `json:"quantity"`
	Amount      int64  `json:"amount"`
	Contact     string `json:"contact"`
	Method      string `json:"method"`
	Status      string `json:"status"`
	PaymentRef  string `json:"paymentRef,omitempty"`
	Note        string `json:"note,omitempty"`
	CreatedAt   int64  `json:"createdAt"`
	ExpiresAt   int64  `json:"expiresAt"`
	ClaimedAt   int64  `json:"claimedAt"`
	DeliveredAt int64  `json:"deliveredAt"`
}

type scanner interface{ Scan(...any) error }
type queryer interface {
	Query(string, ...any) (*sql.Rows, error)
	QueryRow(string, ...any) *sql.Row
}

func scanOrder(row scanner) (o order, err error) {
	err = row.Scan(&o.ID, &o.ProductID, &o.Product, &o.Icon, &o.Quantity, &o.Amount, &o.Contact, &o.Method, &o.Status,
		&o.PaymentRef, &o.Note, &o.CreatedAt, &o.ExpiresAt, &o.ClaimedAt, &o.DeliveredAt)
	if errors.Is(err, sql.ErrNoRows) {
		err = &userError{404, "没有找到这笔订单"}
	}
	return
}
func loadOrder(db queryer, id string) (order, error) {
	return scanOrder(db.QueryRow("SELECT "+orderColumns+" FROM orders WHERE id=?", id))
}

// ownOrder 校验查单凭证。订单不存在和凭证错误返回同一个提示。
func (a *app) ownOrder(db queryer, r *http.Request) (order, error) {
	var want string
	err := db.QueryRow("SELECT key_hash FROM orders WHERE id=?", r.PathValue("id")).Scan(&want)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return order{}, err
	}
	if subtle.ConstantTimeCompare([]byte(want), []byte(a.fingerprint("order", r.Header.Get(customerHeader)))) != 1 {
		return order{}, &userError{404, "没有找到订单，请检查查单凭证"}
	}
	o, err := loadOrder(db, r.PathValue("id"))
	o.Note, o.PaymentRef = "", "" // 店主的内部记录
	return o, err
}

func newOrderID(now time.Time) string {
	id := []byte("K" + now.Format("060102"))
	for _, b := range randomBytes(8) {
		id = append(id, orderAlphabet[int(b)%len(orderAlphabet)])
	}
	return string(id)
}

// reserve 为订单补足预留的卡密，已预留的不会重复占用。
func reserve(tx *sql.Tx, o order) error {
	var held int
	if err := tx.QueryRow("SELECT count(*) FROM cards WHERE order_id=?", o.ID).Scan(&held); err != nil {
		return err
	}
	need := o.Quantity - held
	if need <= 0 {
		return nil
	}
	res, err := tx.Exec(`UPDATE cards SET status='reserved',order_id=? WHERE id IN
		(SELECT id FROM cards WHERE product_id=? AND status='available' ORDER BY id LIMIT ?)`, o.ID, o.ProductID, need)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); int(n) < need {
		return &userError{409, fmt.Sprintf("库存不足，还差 %d 份", need-int(n))}
	}
	return nil
}
func release(tx *sql.Tx, id string) error {
	_, err := tx.Exec("UPDATE cards SET status='available',order_id=NULL WHERE order_id=? AND status='reserved'", id)
	return err
}

// expireOrders 只关闭顾客没有申报付款的订单。
func (a *app) expireOrders(tx *sql.Tx) error {
	now := a.now().UnixMilli()
	if _, err := tx.Exec(`UPDATE cards SET status='available',order_id=NULL WHERE status='reserved' AND order_id IN
		(SELECT id FROM orders WHERE status='pending' AND expires_at<=?)`, now); err != nil {
		return err
	}
	_, err := tx.Exec("UPDATE orders SET status='expired' WHERE status='pending' AND expires_at<=?", now)
	return err
}

func (a *app) createOrder(w http.ResponseWriter, r *http.Request) (any, error) {
	var in struct {
		Product  int64
		Quantity int
		Amount   int64 // 顾客看到的总价，用来发现改价
		Contact  string
		Method   string
	}
	if err := bind(w, r, &in, 8<<10); err != nil {
		return nil, err
	}
	if a.public {
		in.Contact = demoContact // 不收集访客资料，其他访客也看得到订单
	}
	contact, err := text("联系方式", in.Contact, 3, 80, false)
	if err != nil {
		return nil, err
	}
	key := strings.ToLower(base32Text.EncodeToString(randomBytes(16)))
	tag := a.fingerprint("ip", a.source(r))
	now := a.now()
	o := order{ID: newOrderID(now), ProductID: in.Product, Quantity: in.Quantity, Contact: contact, Method: in.Method,
		Status: "pending", CreatedAt: now.UnixMilli(), ExpiresAt: now.Add(payWindow).UnixMilli()}
	err = a.tx(func(tx *sql.Tx) error {
		if err := a.expireOrders(tx); err != nil {
			return err
		}
		methods, err := a.methods(tx)
		if err != nil {
			return err
		}
		if !slices.Contains(methods, in.Method) {
			return invalid("请选择可用的付款方式")
		}
		var price int64
		var limit int
		err = tx.QueryRow("SELECT name,icon,price,max_quantity FROM products WHERE id=? AND enabled=1", in.Product).
			Scan(&o.Product, &o.Icon, &price, &limit)
		if errors.Is(err, sql.ErrNoRows) {
			return &userError{409, "商品已下架，请刷新页面"}
		}
		if err != nil {
			return err
		}
		if in.Quantity < 1 || in.Quantity > limit {
			return invalid(fmt.Sprintf("每单可以买 1 至 %d 份", limit))
		}
		o.Amount = price * int64(in.Quantity)
		if in.Amount != o.Amount {
			return &userError{409, "价格已更新，请刷新页面后重新确认"}
		}
		var active int
		if err = tx.QueryRow("SELECT count(*) FROM orders WHERE ip_tag=? AND status IN ('pending','claimed')", tag).Scan(&active); err != nil {
			return err
		}
		if active >= maxOpenOrders {
			return &userError{429, "未完成的订单太多，请先付款或取消"}
		}
		if a.public {
			var total int
			if err = tx.QueryRow("SELECT count(*) FROM orders WHERE ip_tag=?", tag).Scan(&total); err != nil {
				return err
			}
			if total >= publicOrders {
				return &userError{429, "你已经体验了很多次，数据每小时重置，请稍后再来"}
			}
		}
		if _, err = tx.Exec(`INSERT INTO orders(id,key_hash,product_id,product_name,icon,quantity,amount,contact,method,status,ip_tag,created_at,expires_at)
			VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?)`, o.ID, a.fingerprint("order", key), o.ProductID, o.Product, o.Icon, o.Quantity, o.Amount,
			o.Contact, o.Method, o.Status, tag, o.CreatedAt, o.ExpiresAt); err != nil {
			return err
		}
		return reserve(tx, o)
	})
	if err != nil {
		return nil, err
	}
	a.notify("created", o)
	return map[string]any{"order": o, "key": key}, nil
}

func (a *app) readOrder(_ http.ResponseWriter, r *http.Request) (any, error) {
	var o order
	err := a.tx(func(tx *sql.Tx) (err error) {
		if err = a.expireOrders(tx); err == nil {
			o, err = a.ownOrder(tx, r)
		}
		return
	})
	return o, err
}

// claimOrder 处理“我已付款”。这只是顾客申报，不会发货。
// 已过期的订单也能申报，避免顾客付了款却找不到人处理。
func (a *app) claimOrder(_ http.ResponseWriter, r *http.Request) (any, error) {
	var o order
	changed := false
	err := a.tx(func(tx *sql.Tx) (err error) {
		if err = a.expireOrders(tx); err != nil {
			return
		}
		if o, err = a.ownOrder(tx, r); err != nil || o.Status == "claimed" || o.Status == "delivered" {
			return
		}
		if o.Status != "pending" && o.Status != "expired" {
			return &userError{409, "订单已关闭，如已付款请联系店主"}
		}
		if o.Status == "expired" {
			// 尽量重新占库存。不够也接受申报，由店主补货或退款。
			var stock int
			if err = tx.QueryRow("SELECT count(*) FROM cards WHERE product_id=? AND status='available'", o.ProductID).Scan(&stock); err != nil {
				return
			}
			if stock >= o.Quantity {
				if err = reserve(tx, o); err != nil {
					return
				}
			}
		}
		o.Status, o.ClaimedAt, changed = "claimed", a.now().UnixMilli(), true
		_, err = tx.Exec("UPDATE orders SET status='claimed',claimed_at=? WHERE id=?", o.ClaimedAt, o.ID)
		return
	})
	if err == nil && changed {
		a.notify("claimed", o)
	}
	return o, err
}

func (a *app) cancelOwnOrder(_ http.ResponseWriter, r *http.Request) (any, error) {
	var o order
	err := a.tx(func(tx *sql.Tx) (err error) {
		if o, err = a.ownOrder(tx, r); err != nil {
			return
		}
		if o.Status != "pending" {
			return &userError{409, "订单状态已变化，请刷新"}
		}
		o.Status = "cancelled"
		if _, err = tx.Exec("UPDATE orders SET status='cancelled' WHERE id=?", o.ID); err != nil {
			return
		}
		return release(tx, o.ID)
	})
	return o, err
}

// soldCards 解密已发出的卡密。未发货时一律不返回。
func (a *app) soldCards(db queryer, o order) ([]string, error) {
	if o.Status != "delivered" {
		return nil, &userError{409, "订单还没有发货"}
	}
	rows, err := db.Query("SELECT product_id,fingerprint,sealed FROM cards WHERE order_id=? AND status='sold' ORDER BY id", o.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var product int64
		var fingerprint, sealed string
		if err = rows.Scan(&product, &fingerprint, &sealed); err != nil {
			return nil, err
		}
		plain, err := a.decrypt(cardScope(product, fingerprint), sealed)
		if err != nil {
			return nil, err
		}
		out = append(out, plain)
	}
	return out, rows.Err()
}
func (a *app) orderCards(_ http.ResponseWriter, r *http.Request) (any, error) {
	o, err := a.ownOrder(a.db, r)
	if err != nil {
		return nil, err
	}
	return a.soldCards(a.db, o)
}
func (a *app) adminOrderCards(_ http.ResponseWriter, r *http.Request) (any, error) {
	var out []string
	err := a.tx(func(tx *sql.Tx) error {
		o, err := loadOrder(tx, r.PathValue("id"))
		if err != nil {
			return err
		}
		if out, err = a.soldCards(tx, o); err != nil {
			return err
		}
		return a.record(tx, r, "查看卡密", o.ID)
	})
	return out, err
}

// deliver 是唯一的发货入口。状态检查和卡密出库在同一事务里，重复点击不会多发。
func (a *app) deliver(tx *sql.Tx, id, ref string) (order, error) {
	o, err := loadOrder(tx, id)
	if err != nil {
		return o, err
	}
	if o.Status != "pending" && o.Status != "claimed" && o.Status != "expired" {
		return o, &userError{409, "订单已处理，请刷新"}
	}
	if err = reserve(tx, o); err != nil {
		return o, err
	}
	res, err := tx.Exec("UPDATE cards SET status='sold' WHERE order_id=? AND status='reserved'", id)
	if err != nil {
		return o, err
	}
	if n, _ := res.RowsAffected(); int(n) != o.Quantity {
		return o, fmt.Errorf("订单 %s 应发 %d 份，实际 %d 份，已中止", id, o.Quantity, n)
	}
	o.Status, o.DeliveredAt, o.PaymentRef = "delivered", a.now().UnixMilli(), ref
	_, err = tx.Exec("UPDATE orders SET status='delivered',delivered_at=?,payment_ref=nullif(?,'') WHERE id=?", o.DeliveredAt, ref, id)
	return o, err
}

func (a *app) simulatePayment(_ http.ResponseWriter, r *http.Request) (any, error) {
	var o order
	err := a.tx(func(tx *sql.Tx) (err error) {
		if o, err = a.ownOrder(tx, r); err == nil {
			o, err = a.deliver(tx, o.ID, "")
		}
		return
	})
	return o, err
}

func (a *app) orderAction(w http.ResponseWriter, r *http.Request) (any, error) {
	var in struct{ Ref, Note string }
	if err := bind(w, r, &in, 8<<10); err != nil {
		return nil, err
	}
	ref, err := text("收款流水号", in.Ref, 0, 80, false)
	if err != nil {
		return nil, err
	}
	note, err := text("备注", in.Note, 0, 200, true)
	if err != nil {
		return nil, err
	}
	if a.public { // 不保存访客输入的文字
		ref, note = "", "体验操作"
	}
	id, action := r.PathValue("id"), r.PathValue("action")
	var o order
	err = a.tx(func(tx *sql.Tx) (err error) {
		if o, err = loadOrder(tx, id); err != nil {
			return
		}
		switch action {
		case "confirm":
			if ref != "" {
				var used bool
				if err = tx.QueryRow("SELECT EXISTS(SELECT 1 FROM orders WHERE payment_ref=?)", ref).Scan(&used); err != nil {
					return
				}
				if used {
					return &userError{409, "这个收款流水号已用于其他订单，请核对"}
				}
			}
			if o, err = a.deliver(tx, id, ref); err != nil {
				return
			}
			return a.record(tx, r, "确认收款并发货", fmt.Sprintf("%s · %s 元", id, yuan(o.Amount)))
		case "cancel":
			if o.Status != "pending" && o.Status != "claimed" {
				return &userError{409, "只有未发货的订单可以取消"}
			}
			o.Status = "cancelled"
		case "refund":
			if o.Status != "claimed" && o.Status != "delivered" && o.Status != "expired" && o.Status != "cancelled" {
				return &userError{409, "这笔订单不能登记退款"}
			}
			if note == "" {
				return invalid("请填写退款说明")
			}
			o.Status = "refunded"
		default:
			return &userError{404, "接口不存在"}
		}
		if err = release(tx, id); err != nil {
			return
		}
		o.Note = note
		if _, err = tx.Exec("UPDATE orders SET status=?,note=? WHERE id=?", o.Status, note, id); err != nil {
			return
		}
		label := map[string]string{"cancel": "取消订单", "refund": "登记退款"}[action]
		return a.record(tx, r, label, id)
	})
	return o, err
}

func (a *app) listOrders(_ http.ResponseWriter, r *http.Request) (any, error) {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	page = min(max(page, 1), 100000)
	where, args := "1=1", []any{}
	if s := q.Get("status"); s != "" {
		where, args = where+" AND status=?", append(args, s)
	}
	if s := strings.TrimSpace(q.Get("q")); s != "" {
		// instr 按字面匹配，不受 % 和 _ 影响
		where += " AND (instr(lower(id),lower(?))>0 OR instr(lower(contact),lower(?))>0 OR payment_ref=?)"
		args = append(args, s, s, s)
	}
	out := struct {
		Orders []order `json:"orders"`
		Total  int     `json:"total"`
		Size   int     `json:"size"`
	}{Orders: []order{}, Size: ordersPerPage}
	err := a.tx(func(tx *sql.Tx) error {
		if err := a.expireOrders(tx); err != nil {
			return err
		}
		if err := tx.QueryRow("SELECT count(*) FROM orders WHERE "+where, args...).Scan(&out.Total); err != nil {
			return err
		}
		rows, err := tx.Query("SELECT "+orderColumns+" FROM orders WHERE "+where+" ORDER BY created_at DESC,id DESC LIMIT ? OFFSET ?",
			append(args, ordersPerPage, (page-1)*ordersPerPage)...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			o, err := scanOrder(rows)
			if err != nil {
				return err
			}
			out.Orders = append(out.Orders, o)
		}
		return rows.Err()
	})
	return out, err
}

func yuan(fen int64) string { return fmt.Sprintf("%d.%02d", fen/100, fen%100) }
