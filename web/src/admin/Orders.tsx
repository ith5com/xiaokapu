import { useEffect, useState, type FormEvent } from 'react'
import { api, message, methodName, statusName, time, yuan, type Order, type Status } from '../api'
import { Art, Icon } from '../art'
import { CopyButton, Dialog } from '../ui'
import { useData } from './Admin'

type Action = 'confirm' | 'cancel' | 'refund' | 'cards'
const titles: Record<Action, string> = { confirm: '确认收款并发货', cancel: '取消订单', refund: '登记退款', cards: '查看卡密' }

export function Orders() {
  const [status, setStatus] = useState<Status | ''>(location.hash.endsWith('?claimed') ? 'claimed' : '')
  const [search, setSearch] = useState('')
  const [query, setQuery] = useState('')
  const [page, setPage] = useState(1)
  const [open, setOpen] = useState<{ order: Order; action: Action }>()
  const { data, error, load } = useData<{ orders: Order[]; total: number; size: number }>(
    '/admin/orders?' + new URLSearchParams({ status, q: query, page: String(page) }))
  useEffect(() => { const t = setInterval(() => { if (!document.hidden) void load() }, 15000); return () => clearInterval(t) }, [load])
  const last = data ? Math.max(1, Math.ceil(data.total / data.size)) : 1

  return <><section className="panel block list"><div className="head"><h2>订单列表</h2>{data && <small className="muted">共 {data.total} 单</small>}</div>
    <form className="filters" onSubmit={e => { e.preventDefault(); setQuery(search); setPage(1) }}>
      <span className="input"><Icon name="search" /><input aria-label="搜索" value={search} onChange={e => setSearch(e.target.value)} placeholder="订单号、备注码或联系方式" /></span>
      <label className="field"><select aria-label="状态" value={status} onChange={e => { setStatus(e.target.value as Status | ''); setPage(1) }}>
        <option value="">全部状态</option>{Object.entries(statusName).map(([k, v]) => <option key={k} value={k}>{v}</option>)}</select></label>
      <button className="secondary compact">搜索</button></form>
    {error && <p className="error" role="alert">{error}</p>}
    {!data ? <p className="loading">正在加载…</p> : data.orders.length === 0 ? <div className="empty"><Art name="coupon" /><p>没有符合条件的订单</p></div> :
      <ul className="table"><li className="table-head" aria-hidden="true"><span>订单</span><span>商品</span><span>金额</span><span>状态</span><span>操作</span></li>{data.orders.map(o => <li key={o.id}>
        <div className="order-id"><span className="mono">{o.id.slice(0, -6)}<b>{o.id.slice(-6)}</b></span><small>{time(o.createdAt)}</small></div>
        <div className="order-what"><b>{o.product} × {o.quantity}</b><small>{o.contact} · {methodName[o.method]}</small>
          {o.paymentRef && <small>流水号 {o.paymentRef}</small>}{o.note && <small>备注：{o.note}</small>}</div>
        <strong className="amount">¥{yuan(o.amount)}</strong><span className="tag" data-status={o.status}>{statusName[o.status]}</span>
        <div className="actions">
          {['pending', 'claimed', 'expired'].includes(o.status) && <button className="primary compact" onClick={() => setOpen({ order: o, action: 'confirm' })}>确认收款</button>}
          {o.status === 'delivered' && <button className="secondary compact" onClick={() => setOpen({ order: o, action: 'cards' })}>查看卡密</button>}
          {['pending', 'claimed'].includes(o.status) && <button className="link" onClick={() => setOpen({ order: o, action: 'cancel' })}>取消订单</button>}
          {['claimed', 'delivered', 'expired', 'cancelled'].includes(o.status) && <button className="link" onClick={() => setOpen({ order: o, action: 'refund' })}>登记退款</button>}
        </div></li>)}</ul>}
    {data && last > 1 && <div className="pager"><button className="secondary compact" disabled={page <= 1} onClick={() => setPage(page - 1)}>上一页</button>
      <span>{page} / {last}</span><button className="secondary compact" disabled={page >= last} onClick={() => setPage(page + 1)}>下一页</button></div>}</section>
    {open && <OrderDialog {...open} close={() => setOpen(undefined)} done={() => { setOpen(undefined); void load() }} />}
  </>
}

function OrderDialog({ order, action, close, done }: { order: Order; action: Action; close: () => void; done: () => void }) {
  const [ref, setRef] = useState('')
  const [note, setNote] = useState('')
  const [cards, setCards] = useState<string[]>()
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  async function submit(event: FormEvent) {
    event.preventDefault()
    if (busy) return
    setBusy(true)
    setError('')
    try {
      const path = '/admin/orders/' + order.id
      if (action === 'cards') setCards(await api<string[]>(path + '/cards'))
      else { await api(`${path}/${action}`, { body: { ref, note } }); done() }
    } catch (e) { setError(message(e)) } finally { setBusy(false) }
  }
  return <Dialog title={titles[action]} close={close}><form onSubmit={submit}>
    <p className="confirm-item"><Art name={order.icon} /><span>{order.product} × {order.quantity}</span><strong>¥{yuan(order.amount)}</strong></p>
    {action === 'confirm' && <><p className="muted">请先在{methodName[order.method]}账单里核对金额，付款备注应为 <strong className="mono">{order.id.slice(-6)}</strong>。确认后立即发货，不能撤回。</p>
      <label className="field"><span>收款流水号（选填）</span><input value={ref} onChange={e => setRef(e.target.value)} maxLength={80} autoComplete="off" /><small>填写后可以防止同一笔付款被重复确认</small></label></>}
    {action === 'cancel' && <><p className="muted">取消后释放预留的库存。{order.status === 'claimed' && '顾客说已付款，请先核对是否需要退款。'}</p>
      <label className="field"><span>备注（选填）</span><input value={note} onChange={e => setNote(e.target.value)} maxLength={200} /></label></>}
    {action === 'refund' && <><p className="muted">这里只做登记，请先自行退款给顾客。{order.status === 'delivered' && '已发出的卡密不会重新上架，顾客也不能再在网站上查看。'}</p>
      <label className="field"><span>退款说明</span><input value={note} onChange={e => setNote(e.target.value)} maxLength={200} required placeholder="例如：已原路退回" /></label></>}
    {action === 'cards' && (cards ? <><ul className="cards">{cards.map((c, i) => <li key={i}><code>{c}</code></li>)}</ul><CopyButton value={cards.join('\n')} label="复制全部" /></> :
      <p className="muted">查看记录会写入操作日志。</p>)}
    {error && <p className="error" role="alert">{error}</p>}
    {!cards && <button className={'primary' + (action === 'cancel' || action === 'refund' ? ' danger' : '')} disabled={busy}>{busy ? '处理中…' : titles[action]}</button>}
  </form></Dialog>
}
