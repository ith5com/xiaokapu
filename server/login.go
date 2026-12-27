package main

import (
	"crypto/hmac"
	"crypto/sha1"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"time"
)

// 登录流程：密码和动态码一次提交。还没绑定验证器时，只给一个受限会话，
// 除了绑定验证器什么都不能做。绑定成功后换成正式会话。
const (
	demoPassword = "demo12345678"
	cookieName   = "xkp_admin"
	sessionIdle  = 3 * time.Hour    // 多久不操作会退出
	sessionMax   = 24 * time.Hour   // 最长登录时间
	bindWindow   = 10 * time.Minute // 受限会话的有效期
	guessLimit   = 8                // 密码正确但动态码连错的次数
	guessPause   = 15 * time.Minute // 超过后暂停登录的时间
)

var wrongLogin = invalid("密码或动态码不正确，用过的动态码不能重复使用")
var signedOut = &userError{401, "请先登录"}

// totpCode 按 RFC 6238 计算 6 位动态码。
func totpCode(secret []byte, step int64) string {
	mac := hmac.New(sha1.New, secret)
	binary.Write(mac, binary.BigEndian, step)
	sum := mac.Sum(nil)
	offset := sum[len(sum)-1] & 15
	return fmt.Sprintf("%06d", (binary.BigEndian.Uint32(sum[offset:])&0x7fffffff)%1000000)
}

// spendCode 校验动态码并登记为已使用。
func (a *app) spendCode(tx *sql.Tx, secret, code string) (bool, error) {
	key, err := base32Text.DecodeString(secret)
	if err != nil {
		return false, err
	}
	current := a.now().Unix() / 30
	if _, err = tx.Exec("DELETE FROM used_codes WHERE step<?", current-5); err != nil {
		return false, err
	}
	for _, step := range []int64{current, current - 1, current + 1} {
		if subtle.ConstantTimeCompare([]byte(totpCode(key, step)), []byte(code)) != 1 {
			continue
		}
		res, err := tx.Exec("INSERT OR IGNORE INTO used_codes VALUES(?)", step)
		if err != nil {
			return false, err
		}
		if n, _ := res.RowsAffected(); n == 1 {
			return true, nil
		}
	}
	return false, nil
}

// authenticate 同时核对密码和动态码，不告诉对方错的是哪一个。
// bound 为 false 表示密码正确，但还没有绑定验证器。
func (a *app) authenticate(password, code string) (bound bool, err error) {
	var stored []byte
	if err = a.db.QueryRow("SELECT password FROM owner").Scan(&stored); err != nil {
		return false, err
	}
	if a.public {
		return true, nil
	}
	if !samePassword(stored, password) {
		return false, wrongLogin
	}
	if a.demo {
		return true, nil
	}
	var refused error
	err = a.tx(func(tx *sql.Tx) error {
		var sealed string
		var wrong int
		var paused int64
		if err := tx.QueryRow("SELECT authenticator,wrong_codes,paused_until FROM owner").Scan(&sealed, &wrong, &paused); err != nil {
			return err
		}
		if sealed == "" {
			return nil
		}
		bound = true
		if paused > a.now().UnixMilli() {
			return &userError{429, "动态码错误次数太多，请 15 分钟后再试"}
		}
		secret, err := a.decrypt("authenticator", sealed)
		if err != nil {
			return err
		}
		ok, err := a.spendCode(tx, secret, code)
		if err != nil {
			return err
		}
		if ok {
			_, err = tx.Exec("UPDATE owner SET wrong_codes=0,paused_until=0")
			return err
		}
		// 错误次数要保存下来，所以不能返回错误让事务回滚。
		refused = wrongLogin
		if len(code) != 6 {
			return nil
		}
		if wrong++; wrong >= guessLimit {
			wrong, paused = 0, a.now().Add(guessPause).UnixMilli()
		}
		_, err = tx.Exec("UPDATE owner SET wrong_codes=?,paused_until=?", wrong, paused)
		return err
	})
	if err == nil {
		err = refused
	}
	return bound, err
}

type session struct {
	id      string
	limited bool // 只能绑定验证器
	pending string
}

func (a *app) currentSession(db queryer, r *http.Request) (s session, err error) {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return s, signedOut
	}
	s.id = a.fingerprint("session", c.Value)
	now := a.now()
	err = db.QueryRow("SELECT limited,pending FROM sessions WHERE id=? AND seen>? AND ends>?",
		s.id, now.Add(-sessionIdle).UnixMilli(), now.UnixMilli()).Scan(&s.limited, &s.pending)
	if errors.Is(err, sql.ErrNoRows) {
		err = signedOut
	}
	return
}

func (a *app) requireAdmin(r *http.Request) error {
	s, err := a.currentSession(a.db, r)
	if err != nil {
		return err
	}
	if s.limited {
		return signedOut
	}
	now := a.now().UnixMilli()
	_, err = a.db.Exec("UPDATE sessions SET seen=? WHERE id=? AND seen<?", now, s.id, now-time.Minute.Milliseconds())
	return err
}

func (a *app) openSession(tx *sql.Tx, w http.ResponseWriter, r *http.Request, limited bool) error {
	now, life := a.now(), sessionMax
	if limited {
		life = bindWindow
	}
	if _, err := tx.Exec("DELETE FROM sessions WHERE ends<=? OR seen<=?", now.UnixMilli(), now.Add(-sessionIdle).UnixMilli()); err != nil {
		return err
	}
	token := base64.RawURLEncoding.EncodeToString(randomBytes(32))
	if _, err := tx.Exec("INSERT INTO sessions(id,seen,ends,limited) VALUES(?,?,?,?)",
		a.fingerprint("session", token), now.UnixMilli(), now.Add(life).UnixMilli(), limited); err != nil {
		return err
	}
	a.setCookie(w, r, token, int(life.Seconds()))
	return nil
}
func (a *app) setCookie(w http.ResponseWriter, r *http.Request, v string, age int) {
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: v, Path: "/api/admin", MaxAge: age,
		HttpOnly: true, Secure: a.https(r), SameSite: http.SameSiteStrictMode})
}

type loginState struct {
	NeedsBinding bool `json:"needsBinding"`
}

func (a *app) sessionState(_ http.ResponseWriter, r *http.Request) (any, error) {
	s, err := a.currentSession(a.db, r)
	return loginState{s.limited}, err
}

func (a *app) login(w http.ResponseWriter, r *http.Request) (any, error) {
	var in struct{ Password, Code string }
	if err := bind(w, r, &in, 4<<10); err != nil {
		return nil, err
	}
	bound, err := a.authenticate(in.Password, in.Code)
	if err != nil {
		return nil, err
	}
	return loginState{!bound}, a.tx(func(tx *sql.Tx) error {
		if err := a.openSession(tx, w, r, !bound); err != nil || !bound {
			return err
		}
		return a.record(tx, r, "登录后台", "")
	})
}

// newAuthenticator 生成待绑定的密钥。密钥跟着会话走，别人的登录不会互相覆盖。
func (a *app) newAuthenticator(_ http.ResponseWriter, r *http.Request) (any, error) {
	secret := base32Text.EncodeToString(randomBytes(20))
	err := a.tx(func(tx *sql.Tx) error {
		s, err := a.currentSession(tx, r)
		if err != nil {
			return err
		}
		if !s.limited {
			return &userError{409, "已经绑定过验证器"}
		}
		_, err = tx.Exec("UPDATE sessions SET pending=? WHERE id=?", a.encrypt("pending", secret), s.id)
		return err
	})
	label := url.PathEscape("小卡铺")
	return map[string]string{"secret": secret, "uri": "otpauth://totp/" + label + "?secret=" + secret + "&issuer=" + label}, err
}

func (a *app) bindAuthenticator(w http.ResponseWriter, r *http.Request) (any, error) {
	var in struct{ Code string }
	if err := bind(w, r, &in, 4<<10); err != nil {
		return nil, err
	}
	return true, a.tx(func(tx *sql.Tx) error {
		s, err := a.currentSession(tx, r)
		if err != nil {
			return err
		}
		if !s.limited || s.pending == "" {
			return &userError{409, "请重新登录后再绑定"}
		}
		secret, err := a.decrypt("pending", s.pending)
		if err != nil {
			return err
		}
		ok, err := a.spendCode(tx, secret, in.Code)
		if err != nil {
			return err
		}
		if !ok {
			return invalid("动态码不对，请确认手机时间准确后重试")
		}
		// 几个人同时首次登录时，先绑定的有效，其他会话全部退出。
		if _, err = tx.Exec("UPDATE owner SET authenticator=? WHERE authenticator=''", a.encrypt("authenticator", secret)); err != nil {
			return err
		}
		if _, err = tx.Exec("DELETE FROM sessions"); err != nil {
			return err
		}
		if err = a.openSession(tx, w, r, false); err != nil {
			return err
		}
		return a.record(tx, r, "绑定验证器", "")
	})
}

func (a *app) logout(w http.ResponseWriter, r *http.Request) (any, error) {
	if s, err := a.currentSession(a.db, r); err == nil {
		if _, err = a.db.Exec("DELETE FROM sessions WHERE id=?", s.id); err != nil {
			return nil, err
		}
	}
	a.setCookie(w, r, "", -1)
	return true, nil
}

func (a *app) changePassword(w http.ResponseWriter, r *http.Request) (any, error) {
	var in struct{ Current, Password, Code string }
	if err := bind(w, r, &in, 4<<10); err != nil {
		return nil, err
	}
	if a.demo {
		return nil, invalid("演示模式不能修改密码")
	}
	next, err := hashPassword(in.Password)
	if err != nil {
		return nil, err
	}
	if _, err = a.authenticate(in.Current, in.Code); err != nil {
		return nil, err
	}
	err = a.tx(func(tx *sql.Tx) error {
		if err := setPassword(tx, next); err != nil {
			return err
		}
		if err := a.openSession(tx, w, r, false); err != nil {
			return err
		}
		return a.record(tx, r, "修改密码", "其他设备已退出登录")
	})
	if err == nil {
		os.Remove(filepath.Join(a.dir, "initial-password.txt"))
	}
	return true, err
}

func setPassword(tx *sql.Tx, hashed []byte) error {
	_, err := tx.Exec("UPDATE owner SET password=?; DELETE FROM sessions;", hashed)
	return err
}
func (a *app) resetPassword() (string, error) {
	password := newPassword()
	hashed, err := hashPassword(password)
	if err != nil {
		return "", err
	}
	return password, a.tx(func(tx *sql.Tx) error { return setPassword(tx, hashed) })
}
func (a *app) resetAuthenticator() error {
	return a.tx(func(tx *sql.Tx) error {
		_, err := tx.Exec("UPDATE owner SET authenticator='',wrong_codes=0,paused_until=0; DELETE FROM sessions; DELETE FROM used_codes;")
		return err
	})
}
