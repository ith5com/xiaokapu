import { useState, type FormEvent } from 'react'
import { api, ApiError, message, methodName, yuan, type Method, type Order, type Shop } from '../api'
import { Art, Icon } from '../art'
import { Money } from '../ui'
import { saveReceipt } from './receipts'

export function Buy({ shop, reload }: { shop: Shop; reload: () => Promise<void> }) {
  const [selected, setSelected] = useState(() => shop.products.find(p => p.stock > 0)?.id)
  const [quantity, setQuantity] = useState(1)
  const [contact, setContact] = useState(shop.public ? 'visitor@example.com' : '')
  const [method, setMethod] = useState<Method | undefined>(shop.methods[0])
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')

  if (!shop.products.length) return <section className="panel empty"><Art name="coupon" /><h2>还没有上架商品</h2><p>请稍后再来看看。</p></section>

  const product = shop.products.find(p => p.id === selected)
  const limit = product ? Math.min(product.maxQuantity, product.stock) : 0
  const count = Math.max(1, Math.min(quantity, limit))
  const total = product ? product.price * count : 0

  async function submit(event: FormEvent) {
    event.preventDefault()
    if (busy || !product) return
    setBusy(true)
    setError('')
    try {
      const result = await api<{ order: Order; key: string }>('/orders', {
        body: { product: product.id, quantity: count, amount: total, contact, method },
      })
      saveReceipt({ id: result.order.id, key: result.key })
      location.hash = 'order/' + result.order.id
    } catch (e) {
      setError(message(e))
      if (e instanceof ApiError && e.status === 409) await reload() // 价格或库存变了
    } finally { setBusy(false) }
  }

  return <form className="layout" onSubmit={submit} aria-busy={busy}>
    <fieldset className="panel buy-panel" disabled={busy}>
      <section className="buy-section">
        <h2 id="pick">选择商品</h2>
        <div className="choice-grid" role="group" aria-labelledby="pick" data-columns={shop.products.length % 3 === 0 || shop.products.length === 5 ? 3 : 4}>
          {shop.products.map(p => <button type="button" key={p.id} className="choice" disabled={p.stock === 0} aria-pressed={p.id === selected}
            onClick={() => { setSelected(p.id); setQuantity(1); setError('') }}>
            <Art name={p.icon} /><span className="plan-name">{p.name}</span>
            <span className="cost"><small>¥</small>{yuan(p.price)}</span>
            <span className="stock" data-low={p.stock <= 5}>{p.stock === 0 ? '暂时缺货' : p.stock <= 5 ? `仅剩 ${p.stock} 份` : '现货'}</span>
            <span className="radio"><Icon name="check" /></span>
          </button>)}
        </div>
        {product ? <div className="choice-note"><p>{product.description || product.name}</p>
          <div className="stepper" role="group" aria-label="购买数量">
            <button type="button" aria-label="减少一份" disabled={count <= 1} onClick={() => setQuantity(count - 1)}><Icon name="minus" /></button>
            <output aria-live="polite">{count}</output>
            <button type="button" aria-label="增加一份" disabled={count >= limit} onClick={() => setQuantity(count + 1)}><Icon name="plus" /></button>
          </div></div> : <p className="error">商品都缺货了，请稍后再来。</p>}
      </section>
      <section className="buy-section">
        <h2><label htmlFor="contact">联系方式</label></h2>
        <div className="input"><Icon name="mail" /><input id="contact" value={contact} onChange={e => setContact(e.target.value)} readOnly={shop.public} required minLength={3} maxLength={80}
          placeholder="邮箱、手机号或微信号" autoComplete="email" autoCapitalize="off" spellCheck={false} /></div>
        <p className="tip"><Icon name="shield" />{shop.public ? '体验页面不收集联系方式，已自动填好。' : '订单有问题时，店主会用它联系你。请勿填写密码或验证码。'}</p>
      </section>
      <section className="buy-section">
        <h2 id="pay">选择支付方式</h2>
        {shop.methods.length ? <div className="payments" role="group" aria-labelledby="pay">{shop.methods.map(m =>
          <button type="button" className="pay-mode" key={m} aria-pressed={m === method} onClick={() => setMethod(m)}>
            <Art name={m} />{methodName[m]}<span className="radio"><Icon name="check" /></span></button>)}</div> :
          <p className="error">店主还没有设置收款方式，暂时不能下单。</p>}
        {error && <p className="error" role="alert">{error}</p>}
      </section>
    </fieldset>
    <aside className="aside">
      <section className="panel summary">
        <div className="section-head"><h2>订单确认</h2><Icon name="doc" /></div>
        <dl className="details">
          <div><dt>商品</dt><dd>{product ? `${product.name} × ${count}` : '未选择'}</dd></div>
          <div><dt>联系方式</dt><dd>{contact.trim() || <span className="muted">待填写</span>}</dd></div>
          <div><dt>支付方式</dt><dd>{method ? <><Art name={method} />{methodName[method]}</> : '暂无'}</dd></div>
        </dl>
        <div className="price-row"><span>应付金额</span><span className="total" aria-live="polite"><Money fen={total} /></span></div>
        <button className="primary" disabled={busy || !method || !product}>{busy ? '提交中…' : '提交订单'}<Icon name="right" /></button>
        <p className="caption"><Icon name="shield" />店主核对到账后自动发货</p>
      </section>
      <a className="redeem-banner" href="#orders"><strong>已经下单？</strong><span className="link">查看我的订单<Icon name="right" /></span><Art name="coupon" /></a>
    </aside>
  </form>
}
