-- 金额单位都是分，时间都是 Unix 毫秒。
CREATE TABLE IF NOT EXISTS settings (key TEXT PRIMARY KEY, value TEXT NOT NULL);

CREATE TABLE IF NOT EXISTS owner (
  id INTEGER PRIMARY KEY CHECK (id = 1),
  password BLOB NOT NULL,
  authenticator TEXT NOT NULL DEFAULT '',   -- 加密后的验证器密钥，空表示未绑定
  wrong_codes INTEGER NOT NULL DEFAULT 0,   -- 密码正确但动态码连错的次数
  paused_until INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS used_codes (step INTEGER PRIMARY KEY);   -- 用过的动态码
CREATE TABLE IF NOT EXISTS sessions (
  id TEXT PRIMARY KEY, seen INTEGER NOT NULL, ends INTEGER NOT NULL,
  limited INTEGER NOT NULL, pending TEXT NOT NULL DEFAULT ''   -- 待绑定的验证器密钥
);

CREATE TABLE IF NOT EXISTS products (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  name TEXT NOT NULL, description TEXT NOT NULL, icon TEXT NOT NULL,
  price INTEGER NOT NULL CHECK (price > 0),
  max_quantity INTEGER NOT NULL CHECK (max_quantity BETWEEN 1 AND 50),
  sort INTEGER NOT NULL DEFAULT 0, enabled INTEGER NOT NULL DEFAULT 1
);

CREATE TABLE IF NOT EXISTS orders (
  id TEXT PRIMARY KEY, key_hash TEXT NOT NULL,
  product_id INTEGER NOT NULL REFERENCES products(id),
  product_name TEXT NOT NULL, icon TEXT NOT NULL,
  quantity INTEGER NOT NULL CHECK (quantity > 0), amount INTEGER NOT NULL CHECK (amount > 0),
  contact TEXT NOT NULL, method TEXT NOT NULL,
  status TEXT NOT NULL CHECK (status IN ('pending','claimed','delivered','expired','cancelled','refunded')),
  ip_tag TEXT NOT NULL, payment_ref TEXT UNIQUE, note TEXT NOT NULL DEFAULT '',
  created_at INTEGER NOT NULL, expires_at INTEGER NOT NULL,
  claimed_at INTEGER NOT NULL DEFAULT 0, delivered_at INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS orders_status ON orders(status, created_at);
CREATE INDEX IF NOT EXISTS orders_ip ON orders(ip_tag, status);

CREATE TABLE IF NOT EXISTS cards (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  product_id INTEGER NOT NULL REFERENCES products(id),
  sealed TEXT NOT NULL, fingerprint TEXT NOT NULL, tail TEXT NOT NULL,
  status TEXT NOT NULL DEFAULT 'available' CHECK (status IN ('available','reserved','sold')),
  order_id TEXT REFERENCES orders(id),
  created_at INTEGER NOT NULL,
  UNIQUE (product_id, fingerprint),
  CHECK ((status = 'available') = (order_id IS NULL))
);
CREATE INDEX IF NOT EXISTS cards_stock ON cards(product_id, status, id);
CREATE INDEX IF NOT EXISTS cards_order ON cards(order_id);

CREATE TABLE IF NOT EXISTS logs (
  id INTEGER PRIMARY KEY AUTOINCREMENT, time INTEGER NOT NULL,
  action TEXT NOT NULL, detail TEXT NOT NULL, ip TEXT NOT NULL
);
