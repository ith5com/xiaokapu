import { useCallback, useEffect, useState } from 'react'
import { api, ApiError, message, methodName, time, yuan, type Order, type Shop, type Status } from '../api'
import { Art, Icon } from '../art'
import { CopyButton, Money } from '../ui'
import { formatReceipt, receipts } from './receipts'

function useCountdown(until: number, active: boolean) {
  const [now, setNow] = useState(Date.now)
  useEffect(() => {
    if (!active) return
    const timer = setInterval(() => setNow(Date.now()), 1000)
    return () => clearInterval(timer)
  }, [active])
  const left = Math.max(0, Math.ceil((until - now) / 1000))
  return `${Math.floor(left / 60)}:${String(left % 60).padStart(2, '0')}`
}

function PayCode({ order, shop }: { order: Order; shop: Shop }) {
  const version = shop.images[order.method]
  if (version) return <img className="pay-code" src={`/api/images/${order.method}?v=${version}`} alt={methodName[order.method] + '收款码'} />
  return <div className="pay-code placeholder"><Icon name="scan" /><b>演示收款码</b><span>不会真实收款</span></div>
}

export function OrderPage({ id, shop, onStatus }: { id: string; shop: Shop; onStatus: (status?: Status) => void }) {
  const [receipt] = useState(() => receipts().find(v => v.id === id))
  const [order, setOrder] = useState<Order>()
  const [cards, setCards] = useState<string[]>()
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const [lost, setLost] = useState(!receipt)
  const status = order?.status
  useEffect(() => { onStatus(status) }, [status, onStatus])
  const waiting = status === 'pending' || status === 'claimed'
  const left = useCountdown(order?.expiresAt ?? 0, status === 'pending')
  const path = '/orders/' + id

  const refresh = useCallback(async () => {
    if (!receipt) return
    try {
      setOrder(await api<Order>(path, { key: receipt.key }))
      setError('')
    } catch (e) {
      if (e instanceof ApiError && e.status === 404) setLost(true)
      setError(message(e))
    }
  }, [path, receipt])
  useEffect(() => { void refresh() }, [refresh])
  useEffect(() => {
    if (!waiting) return
    const timer = setInterval(() => { if (!document.hidden) void refresh() }, 5000)
    return () => clearInterval(timer)
  }, [waiting, refresh])

  async function act(action: 'paid' | 'cancel' | 'simulate') {
    if (busy || !receipt) return
    setBusy(true)
    setError('')
    try { setOrder(await api<Order>(`${path}/${action}`, { key: receipt.key, body: {} })) } catch (e) { setError(message(e)) }
    finally { setBusy(false) }
  }
  async function reveal() {
    if (busy || !receipt) return
    setBusy(true)
    setError('')
    try { setCards(await api<string[]>(path + '/cards', { key: receipt.key })) } catch (e) { setError(message(e)) }
    finally { setBusy(false) }
  }

  if (lost) return <section className="panel empty"><Art name="coupon" /><h2>这台设备上没有这笔订单</h2>
    <p>请到「我的订单」粘贴查单凭证找回。</p><a className="primary" href="#orders">找回订单</a></section>
  if (!order || !receipt) return <p className="loading" role="status">{error || '正在读取订单…'}</p>

  const art = { pending: '', claimed: 'clock', delivered: 'check', expired: 'clock', cancelled: 'close', refunded: 'refresh' }[order.status]
  const heading = {
    pending: `请用${methodName[order.method]}扫码付款`, claimed: '等待店主核对到账', delivered: '已发货',
    expired: '订单已过期', cancelled: '订单已取消', refunded: '订单已退款',
  }[order.status]

  return <section className="panel center-panel">
    {art && <div className={'status-art' + (order.status === 'claimed' ? ' spin' : order.status === 'delivered' ? ' success' : waiting ? '' : ' quiet')}><div className="disc"><Icon name={art} /></div></div>}
    <h2>{order.status === 'pending' && <Art name={order.method} />}{heading}</h2>
    {order.status === 'pending' && <>
      <p className="muted small">库存已保留，剩余 <time>{left}</time></p>
      <PayCode order={order} shop={shop} />
      <p className="pay-amount"><Money fen={order.amount} /></p>
      <p className="remark">付款备注请填写<strong className="mono">{order.id.slice(-6)}</strong><CopyButton value={order.id.slice(-6)} /></p>
      <button className="primary" disabled={busy} onClick={() => act('paid')}>我已付款</button>
    </>}
    {order.status === 'claimed' && <p className="muted">确认后这里会自动更新。你可以先离开，稍后从「我的订单」回来查看。</p>}
    {order.status === 'delivered' && (cards ? <>
      <ul className="cards">{cards.map((card, i) => <li key={i}><code>{card}</code><CopyButton value={card} /></li>)}</ul>
      {cards.length > 1 && <CopyButton value={cards.join('\n')} label="复制全部" className="secondary" />}</> : <>
      <p className="muted">共 {order.quantity} 份，请确认周围没有他人后再查看。</p>
      <button className="primary" disabled={busy} onClick={reveal}><Icon name="ticket" />查看卡密</button></>)}
    {order.status === 'expired' && <><p className="muted">如果你已经付款，请点下面的按钮，店主核对后会处理。</p>
      <button className="secondary" disabled={busy} onClick={() => act('paid')}>我已付款</button></>}
    {(order.status === 'cancelled' || order.status === 'refunded') && <p className="muted">如有疑问请联系店主。{shop.support}</p>}
    {shop.demo && waiting && <button className="secondary" disabled={busy} onClick={() => act('simulate')}>模拟店主确认收款（仅演示）</button>}
    {order.status === 'pending' && <button className="link" disabled={busy} onClick={() => act('cancel')}>取消订单</button>}
    {error && <p className="error" role="alert">{error}</p>}
    <dl className="details">
      <div><dt>商品</dt><dd>{order.product} × {order.quantity}</dd></div>
      <div><dt>金额</dt><dd>¥{yuan(order.amount)}</dd></div>
      <div><dt>订单号</dt><dd className="mono">{order.id}</dd></div>
      <div><dt>下单时间</dt><dd>{time(order.createdAt)}</dd></div>
    </dl>
    <div className="receipt"><Icon name="key" /><div><strong>查单凭证</strong><p>换设备时用它找回订单。拿到凭证的人能看到卡密，请勿转发。</p></div>
      <CopyButton value={formatReceipt(receipt)} label="复制凭证" className="secondary compact" /></div>
    <a className="link" href={waiting || order.status === 'delivered' ? '#orders' : '#'}>{waiting || order.status === 'delivered' ? '返回我的订单' : '重新选购'}</a>
  </section>
}
