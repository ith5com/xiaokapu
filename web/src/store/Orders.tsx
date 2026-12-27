import { useEffect, useState, type FormEvent } from 'react'
import { api, ApiError, message, statusName, time, yuan, type Order } from '../api'
import { Art, Icon } from '../art'
import { forgetReceipt, parseReceipt, receipts, saveReceipt, type Receipt } from './receipts'

function Row({ receipt, forget }: { receipt: Receipt; forget: () => void }) {
  const [order, setOrder] = useState<Order>()
  const [error, setError] = useState('')
  useEffect(() => {
    let live = true
    api<Order>('/orders/' + receipt.id, { key: receipt.key }).then(o => { if (live) setOrder(o) }, e => { if (live) setError(message(e)) })
    return () => { live = false }
  }, [receipt])
  if (!order) return <li className="panel order-row"><span className="mono">{receipt.id}</span><span className="muted">{error || '读取中…'}</span>
    {error && <button className="link" onClick={forget}>从本机移除</button>}</li>
  return <li><a className="panel order-row" href={'#order/' + order.id}>
    <Art name={order.icon} />
    <span className="order-name"><strong>{order.product} × {order.quantity}</strong><small>{time(order.createdAt)}</small></span>
    <span className="tag" data-status={order.status}>{statusName[order.status]}</span><b>¥{yuan(order.amount)}</b><Icon name="chevron" />
  </a></li>
}

export function Orders() {
  const [list, setList] = useState(receipts)
  const [value, setValue] = useState('')
  const [error, setError] = useState('')
  const [limit, setLimit] = useState(10)

  async function find(event: FormEvent) {
    event.preventDefault()
    const receipt = parseReceipt(value)
    if (!receipt) { setError('凭证不完整，请粘贴下单后复制的整段内容'); return }
    try {
      await api<Order>('/orders/' + receipt.id, { key: receipt.key })
      saveReceipt(receipt)
      location.hash = 'order/' + receipt.id
    } catch (e) { setError(e instanceof ApiError ? e.message : message(e)) }
  }

  return <div className="orders">
    {list.length ? <ul className="order-list">{list.slice(0, limit).map(r =>
      <Row key={r.id} receipt={r} forget={() => { forgetReceipt(r.id); setList(receipts()) }} />)}</ul> :
      <section className="panel empty"><Art name="coupon" /><h2>这台设备上还没有订单</h2><a className="primary" href="#">去选购</a></section>}
    {list.length > limit && <button className="secondary" onClick={() => setLimit(limit + 10)}>显示更多</button>}
    <form className="panel find" onSubmit={find}><label htmlFor="receipt">用查单凭证找回订单</label><div className="input"><Icon name="key" /><input id="receipt" value={value} onChange={e => { setValue(e.target.value); setError('') }} placeholder="K261226XXXXXXXX.xxxxxxxx…" autoComplete="off" spellCheck={false} required /></div>
      <button className="primary">查询</button>{error && <p className="error" role="alert">{error}</p>}</form>
  </div>
}
