package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"regexp"
	"time"
)

var tokenPattern = regexp.MustCompile(`^[0-9]{5,15}:[A-Za-z0-9_-]{30,64}$`)
var chatPattern = regexp.MustCompile(`^-?[0-9]{1,20}$`)

// Telegram 只发通知，不接收任何操作指令。
type telegramConfig struct {
	Token     string // 加密后的内容
	Chat      string
	OnCreated bool
	OnClaimed bool
}
type telegramView struct {
	HasToken  bool   `json:"hasToken"`
	Chat      string `json:"chat"`
	OnCreated bool   `json:"onCreated"`
	OnClaimed bool   `json:"onClaimed"`
}

func loadTelegram(db queryer) (telegramConfig, error) {
	c := telegramConfig{OnClaimed: true}
	raw, err := getSetting(db, "telegram")
	if err == nil && raw != "" {
		err = json.Unmarshal([]byte(raw), &c)
	}
	return c, err
}
func (a *app) telegramView(db queryer) (telegramView, error) {
	c, err := loadTelegram(db)
	return telegramView{c.Token != "", c.Chat, c.OnCreated, c.OnClaimed}, err
}

func (a *app) saveTelegram(w http.ResponseWriter, r *http.Request) (any, error) {
	var in struct {
		Token     string // 空表示沿用已保存的
		Remove    bool
		Chat      string
		OnCreated bool
		OnClaimed bool
	}
	if err := bind(w, r, &in, 4<<10); err != nil {
		return nil, err
	}
	if a.demo {
		return nil, invalid("演示模式不能配置 Telegram")
	}
	if in.Token != "" && !tokenPattern.MatchString(in.Token) {
		return nil, invalid("机器人 Token 格式不正确")
	}
	if in.Chat != "" && !chatPattern.MatchString(in.Chat) {
		return nil, invalid("Chat ID 应为数字")
	}
	return true, a.tx(func(tx *sql.Tx) error {
		c, err := loadTelegram(tx)
		if err != nil {
			return err
		}
		c.Chat, c.OnCreated, c.OnClaimed = in.Chat, in.OnCreated, in.OnClaimed
		if in.Token != "" {
			c.Token = a.encrypt("telegram", in.Token)
		}
		if in.Remove {
			c = telegramConfig{OnClaimed: true}
		}
		raw, err := json.Marshal(c)
		if err != nil {
			return err
		}
		if err = putSetting(tx, "telegram", string(raw)); err != nil {
			return err
		}
		return a.record(tx, r, "修改 Telegram 通知", "")
	})
}

// callTelegram 的错误不能带上网址，因为网址里有 Token。
func (a *app) callTelegram(sealed, method string, body, out any) error {
	token, err := a.decrypt("telegram", sealed)
	if err != nil {
		return err
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "POST", a.telegramAPI+"/bot"+token+"/"+method, bytes.NewReader(raw))
	if err != nil {
		return errors.New("无法创建 Telegram 请求")
	}
	req.Header.Set("Content-Type", "application/json")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return &userError{502, "连接不上 Telegram，请检查服务器网络"}
	}
	defer res.Body.Close()
	var reply struct {
		OK          bool
		Description string
		Result      json.RawMessage
	}
	if json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&reply) != nil {
		return &userError{502, "Telegram 返回了无法识别的内容"}
	}
	if !reply.OK {
		return &userError{502, "Telegram 拒绝了请求：" + reply.Description}
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(reply.Result, out)
}

func (a *app) send(c telegramConfig, message string) error {
	return a.callTelegram(c.Token, "sendMessage", map[string]any{"chat_id": c.Chat, "text": message}, nil)
}

// notify 在后台发送，失败不影响下单。
func (a *app) notify(event string, o order) {
	if a.demo {
		return
	}
	a.background.Go(func() {
		c, err := loadTelegram(a.db)
		if err != nil {
			log.Print("读取 Telegram 设置失败：", err)
			return
		}
		if c.Token == "" || c.Chat == "" || (event == "created" && !c.OnCreated) || (event == "claimed" && !c.OnClaimed) {
			return
		}
		title := "新订单，等待付款"
		if event == "claimed" {
			title = "顾客说已付款，请核对到账后在后台确认"
		}
		method := map[string]string{"alipay": "支付宝", "wechat": "微信"}[o.Method]
		if err = a.send(c, fmt.Sprintf("%s\n\n%s × %d\n金额 ¥%s（%s）\n订单 %s", title, o.Product, o.Quantity, yuan(o.Amount), method, o.ID)); err != nil {
			log.Print("Telegram 通知失败：", err)
		}
	})
}

func (a *app) readyTelegram() (telegramConfig, error) {
	c, err := loadTelegram(a.db)
	if err == nil && c.Token == "" {
		err = invalid("请先保存机器人 Token")
	}
	return c, err
}
func (a *app) testTelegram(http.ResponseWriter, *http.Request) (any, error) {
	c, err := a.readyTelegram()
	if err != nil {
		return nil, err
	}
	if c.Chat == "" {
		return nil, invalid("请先填写 Chat ID")
	}
	return true, a.send(c, "测试成功，新订单会通知到这里。")
}

// findTelegramChats 列出最近给机器人发过消息的会话，省去手动查 Chat ID。
func (a *app) findTelegramChats(http.ResponseWriter, *http.Request) (any, error) {
	c, err := a.readyTelegram()
	if err != nil {
		return nil, err
	}
	var updates []struct {
		Message struct {
			Chat struct {
				ID        int64
				Title     string
				FirstName string `json:"first_name"`
				Username  string
			}
		}
	}
	if err = a.callTelegram(c.Token, "getUpdates", map[string]any{"limit": 100}, &updates); err != nil {
		return nil, err
	}
	type chat struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	out, seen := []chat{}, map[int64]bool{}
	for _, u := range updates {
		t := u.Message.Chat
		if t.ID == 0 || seen[t.ID] {
			continue
		}
		seen[t.ID] = true
		name := t.Title + t.FirstName
		if t.Username != "" {
			name += " @" + t.Username
		}
		out = append(out, chat{fmt.Sprint(t.ID), name})
	}
	return out, nil
}
