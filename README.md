# 小卡铺：自己开一家自动发卡的小店

**[▶ 在线体验店铺](https://demo.ith5.cn/)**　·　**[看店主后台](https://demo.ith5.cn/admin)**（免密码，数据都是虚构的，每小时重置）

卖 AI 会员、礼品卡、激活码，不用再一单一单手动发货。

顾客扫你的收款码付款，你核对到账后点一下确认，卡密自动发到他的订单里。钱直接进你自己的账户，不经过任何平台。

- 不用申请支付接口，用个人收款码就能开始
- 不用另外装数据库，一个容器就能运行
- 店名、店标、主题色、商品和价格，都在后台改
- 想改功能，附了可以直接发给 AI 的[提示词](docs/ai-prompts.md)

> 到账需要你**人工核对**，系统不会自动识别付款。

## 长什么样

**顾客店铺**

![电脑上的顾客店铺，左边选商品，右边核对订单](docs/images/shop.png)

<p>
  <img src="docs/images/shop-mobile.png" width="48%" alt="手机上选商品和下单">
  <img src="docs/images/order-mobile.png" width="48%" alt="手机上领取卡密">
</p>

**店主后台**

![店主后台概览，显示成交额、待办事项和最近订单](docs/images/admin.png)

截图来自演示店铺，商品、订单和卡密都是虚构的。

## 这个项目怎么来的

我用 AI 搭了一个能给别人开店的代充平台。很多人只想先开一家自己的店，所以我另外写了这个单店版。

它是单独开发的项目，只管一家店。

## 功能

- **顾客端**：选商品、扫码付款、查单、查看和复制卡密，手机和电脑都能用
- **店主后台**：商品定价、批量导入卡密、确认收款、登记退款、库存提醒、操作日志
- **自己的品牌**：店名、店标、主题色、公告、客服、收款码都能在后台改
- **Telegram 通知**：有新订单或顾客说已付款时提醒你，机器人只能通知，不能操作订单
- **安全**：卡密加密保存，后台必须两步验证，下单预留库存，重复点击不会重复发货

## 试用

需要先安装 Git 和 Docker。

```sh
git clone https://github.com/ith5com/xiaokapu.git
cd xiaokapu
DEMO=true docker compose up
```

打开 http://localhost:8080 逛店铺，打开 http://localhost:8080/admin 看后台，密码是 `demo12345678`。演示店铺可以一键模拟收款，每次启动会重置数据。演示密码是公开的，只适合自己试用。想放到公网给别人体验，请用 `DEMO=public`：后台免密码，访客只能处理订单，不收集联系方式，数据每小时重置。8080 端口被占用时，在命令前加 `PORT=8090`，并相应修改网址。

## 正式开店

准备一台服务器和一个已经解析到它的域名，开放 80 和 443 端口。

```sh
cp .env.example .env      # 填写 DOMAIN 和 ADMIN_PASSWORD
docker compose --profile https up -d --build
```

打开 `https://你的域名/admin`：

1. 第一次只填密码，登录后用 Google Authenticator 扫码绑定。以后登录要同时填写密码和动态码
2. 在「设置」上传收款码，自己扫一次确认收款账户正确
3. 在「商品」添加商品，导入卡密，每行一条

没有填写 `ADMIN_PASSWORD` 时，运行下面的 `reset-password` 命令获取密码。

**第一次启动后请马上登录并绑定验证器。** 绑定之前，知道密码的人都可以抢先绑定。

已经有 Nginx 等反向代理时，运行 `docker compose up -d --build`，把请求转发到 `127.0.0.1:8080`，并传递 `Host`、`X-Forwarded-For`（追加真实 IP）和 `X-Forwarded-Proto`。

## 日常维护

**备份**　数据库和 `secret.key` 必须一起备份，丢了密钥就无法解开卡密。备份文件能解出全部卡密，请妥善保管。

```sh
docker compose stop shop
docker compose cp shop:/data ./backup-$(date +%F)
docker compose start shop
```

**升级**　先备份，再运行 `git pull` 和 `docker compose up -d --build`。

**忘记密码或丢了验证器**

```sh
docker compose exec shop /xiaokapu reset-password
docker compose exec shop /xiaokapu reset-2fa
```

## 订单规则

| 情况 | 处理方式 |
|---|---|
| 下单 | 预留库存 30 分钟，超时未付款自动释放 |
| 顾客点「我已付款」 | 一直保留库存，直到店主确认、取消或退款 |
| 过期后才付款 | 仍可点「我已付款」，有库存就能确认发货 |
| 店主确认收款 | 立即发货，不能撤回 |
| 登记退款 | 只做记录，钱需要自己退。已发出的卡密不会重新上架 |

顾客凭「查单凭证」查单，不需要注册。凭证保存在顾客的浏览器里，换设备时需要粘贴凭证。

## 本地开发

需要 Go 1.26.12 以上和 Node.js 22。

```sh
make demo                       # 构建并以演示模式启动，可用 ADDR=127.0.0.1:8090 换端口
make test                       # 运行后端测试和类型检查
cd web && npm run dev           # 前端热更新，接口转发到 8080
```

想用 AI 改网站，可以看 [AI 修改提示词](docs/ai-prompts.md)。代码约定写在 [AGENTS.md](AGENTS.md)，大多数 AI 编程工具会自动读取。

## 不包含的功能

一个系统只能开一家店，付款需要人工核对，卡密需要自己准备。请只销售你有权销售的商品，并遵守当地法律和平台规则。

不想自己维护服务器，或者没有货源，可以了解作者运营的[代充FUN 代理合作](https://agent.daichong.fun/#apply)。那是独立的商业服务，不影响你免费使用本项目。

## 许可证

代码采用 [AGPL-3.0](LICENSE)。可以商用，但如果你修改了代码并对外提供服务，需要向使用者提供修改后的源码。「代充FUN」的名称和标识不在授权范围内。

发现安全问题请不要公开提交 Issue，使用 GitHub 的私密漏洞报告功能。
