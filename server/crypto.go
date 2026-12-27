package main

import (
	"crypto/hkdf"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/chacha20poly1305"
)

var base32Text = base32.StdEncoding.WithPadding(base32.NoPadding)

func randomBytes(n int) []byte {
	b := make([]byte, n)
	rand.Read(b) // Go 1.24 起失败会直接终止程序
	return b
}

// digest 只用于图片版本号这类公开内容。
func digest(v string) string {
	sum := sha256.Sum256([]byte(v))
	return hex.EncodeToString(sum[:])
}

// loadKeys 读取数据密钥，并用数据库里的校验文本确认两者配套。
func (a *app) loadKeys() error {
	const checkName, checkText = "key-check", "xiaokapu"
	path := filepath.Join(a.dir, "secret.key")
	check, err := getSetting(a.db, checkName)
	if err != nil {
		return err
	}
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) && check == "" {
		raw = []byte(base64.StdEncoding.EncodeToString(randomBytes(32)))
		err = os.WriteFile(path, raw, 0o600)
	}
	if err != nil {
		return fmt.Errorf("读取数据密钥 %s 失败，请从备份恢复：%w", path, err)
	}
	master, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(raw)))
	if err != nil || len(master) != 32 {
		return fmt.Errorf("数据密钥 %s 已损坏，请从备份恢复", path)
	}
	dataKey, err := hkdf.Key(sha256.New, master, nil, "xiaokapu data", chacha20poly1305.KeySize)
	if err != nil {
		return err
	}
	if a.indexKey, err = hkdf.Key(sha256.New, master, nil, "xiaokapu index", 32); err != nil {
		return err
	}
	if a.box, err = chacha20poly1305.NewX(dataKey); err != nil {
		return err
	}
	if check == "" {
		_, err = a.db.Exec("INSERT INTO settings VALUES(?,?)", checkName, a.encrypt(checkName, checkText))
		return err
	}
	if v, err := a.decrypt(checkName, check); err != nil || v != checkText {
		return errors.New("数据密钥与数据库不匹配，请恢复同一份备份里的 secret.key")
	}
	return nil
}

// encrypt 加密一段文本。place 说明它存在哪里，密文被挪到别处后无法解开。
func (a *app) encrypt(place, v string) string {
	nonce := randomBytes(a.box.NonceSize())
	return base64.StdEncoding.EncodeToString(a.box.Seal(nonce, nonce, []byte(v), []byte(place)))
}
func (a *app) decrypt(place, v string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(v)
	if err != nil {
		return "", err
	}
	size := a.box.NonceSize()
	if len(raw) < size {
		return "", errors.New("密文不完整")
	}
	plain, err := a.box.Open(nil, raw[:size], raw[size:], []byte(place))
	return string(plain), err
}

// fingerprint 用于查找、去重和计数。没有密钥就无法反推原文。
func (a *app) fingerprint(scope, v string) string {
	mac := hmac.New(sha256.New, a.indexKey)
	mac.Write([]byte(scope + "\x00" + v))
	return hex.EncodeToString(mac.Sum(nil))
}

// Argon2id 参数采用 OWASP 建议的最低配置，小服务器也能运行。
const (
	argonTime, argonMemory, argonThreads = 2, 19 * 1024, 1
	saltSize                             = 16
)

// 每次计算占用 19 MB 内存，排队执行避免被大量登录请求拖垮。
var hashing sync.Mutex

func stretch(password string, salt []byte) []byte {
	hashing.Lock()
	defer hashing.Unlock()
	return argon2.IDKey([]byte(password), salt, argonTime, argonMemory, argonThreads, 32)
}
func hashPassword(v string) ([]byte, error) {
	if n := len(v); n < 12 || n > 128 {
		return nil, invalid("密码长度需为 12 至 128 个字节")
	}
	salt := randomBytes(saltSize)
	return append(salt, stretch(v, salt)...), nil
}
func samePassword(stored []byte, v string) bool {
	if len(stored) <= saltSize || len(v) > 128 {
		return false
	}
	return subtle.ConstantTimeCompare(stored[saltSize:], stretch(v, stored[:saltSize])) == 1
}

func newPassword() string { return strings.ToLower(base32Text.EncodeToString(randomBytes(10))) }

// createOwner 第一次启动时设置后台密码。
func (a *app) createOwner() error {
	var exists bool
	if err := a.db.QueryRow("SELECT EXISTS(SELECT 1 FROM owner)").Scan(&exists); err != nil || exists {
		return err
	}
	password := os.Getenv("ADMIN_PASSWORD")
	if a.demo {
		password = demoPassword
	}
	if password == "" {
		password = newPassword()
		file := filepath.Join(a.dir, "initial-password.txt")
		if err := os.WriteFile(file, []byte(password+"\n"), 0o600); err != nil {
			return err
		}
		log.Print("初始后台密码已写入 ", file)
	}
	hashed, err := hashPassword(password)
	if err != nil {
		return err
	}
	_, err = a.db.Exec("INSERT INTO owner(id,password) VALUES(1,?)", hashed)
	return err
}
