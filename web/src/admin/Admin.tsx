import { useCallback, useEffect, useState, type FormEvent } from 'react'
import { QRCodeSVG } from 'qrcode.react'
import { api, ApiError, message, statusName, time, yuan, type Mode, type Order, type ShopInfo } from '../api'
import { Icon, Scenery, Symbols } from '../art'
import { applyBrand, Brand, CopyButton, Money, TrialBar } from '../ui'
import { Orders } from './Orders'
import { Products, type Product } from './Products'
import { Logs, Settings } from './Settings'
import './admin.css'

const pages = { home: '概览', orders: '订单', products: '商品', settings: '设置', logs: '日志' }
const icons: Record<Page, string> = { home: 'grid', orders: 'doc', products: 'box', settings: 'sliders', logs: 'history' }
type Page = keyof typeof pages
const currentPage = () => { const v = location.hash.slice(1).split('?')[0]; return v in pages ? v as Page : 'home' }

/** 读取后台数据，登录过期时回到登录页。 */
export function useData<T>(path: string) {
  const [data, setData] = useState<T>()
  const [error, setError] = useState('')
  const load = useCallback(async () => {
    try { setData(await api<T>(path)); setError('') } catch (e) {
      if (e instanceof ApiError && e.status === 401) dispatchEvent(new Event('signed-out'))
      setError(message(e))
    }
  }, [path])
  useEffect(() => { void load() }, [load])
  return { data, error, load }
}

export default function Admin() {
  const [info, setInfo] = useState<ShopInfo & Mode>()
  const [signedIn, setSignedIn] = useState<boolean>()
  const [binding, setBinding] = useState(false)
  const [page, setPage] = useState(currentPage)
  const loadShop = useCallback(() => api<ShopInfo & Mode>('/shop').then(v => { applyBrand(v, ' · 后台'); setInfo(v) }), [])
  useEffect(() => {
    loadShop().catch(() => undefined)
    api<{ needsBinding: boolean }>('/admin/session').then(v => { setBinding(v.needsBinding); setSignedIn(!v.needsBinding) }, () => setSignedIn(false))
    const out = () => setSignedIn(false), move = () => { setPage(currentPage()); scrollTo(0, 0) }
    addEventListener('signed-out', out)
    addEventListener('hashchange', move)
    return () => { removeEventListener('signed-out', out); removeEventListener('hashchange', move) }
  }, [loadShop])

  if (signedIn === undefined || !info) return <p className="loading" role="status">正在加载…</p>
  if (!signedIn) return <><Symbols /><Login info={info} binding={binding} bind={setBinding} done={() => { setBinding(false); setSignedIn(true) }} /></>
  const link = (key: Page) => <a key={key} href={'#' + key} aria-current={key === page ? 'page' : undefined}><Icon name={icons[key]} />{pages[key]}</a>
  const logout = () => api('/admin/logout', { body: {} }).then(() => setSignedIn(false), e => alert(message(e)))
  return <div className="admin"><Symbols />
    <aside className="side"><Brand info={info} />
      <nav aria-label="后台导航"><h2>店铺经营</h2>{(['home', 'orders', 'products'] as const).map(link)}
        <h2>系统</h2>{(['settings', 'logs'] as const).map(link)}</nav>
    </aside>
    <div className="body">
      <header className="bar"><span className="bar-logo"><Brand info={info} /></span><h1>{pages[page]}</h1>{info.demo && <span className="test">{info.public ? '体验' : '演示'}</span>}
        <span className="bar-tools"><a className="link" href="/" target="_blank" rel="noreferrer"><Icon name="external" /><span>查看店铺</span></a>
          <button className="link" onClick={logout} aria-label="退出"><Icon name="logout" /><span>退出</span></button></span></header>
      <main>
        {info.public && <TrialBar mode={info} />}
        {info.demo && !info.public && <p className="note">演示模式：不会真实收款，重启后数据会重置。</p>}
        {!info.demo && location.protocol === 'http:' && !['localhost', '127.0.0.1'].includes(location.hostname) &&
          <p className="note warn">当前没有使用 HTTPS，密码可能被窃取。正式营业前请先配置域名和证书。</p>}
        {page === 'home' && <Home />}
        {page === 'orders' && <Orders />}
        {page === 'products' && <Products />}
        {page === 'settings' && <Settings changed={loadShop} />}
        {page === 'logs' && <Logs />}
      </main>
    </div>
    <nav className="tabs" aria-label="底部导航">{(Object.keys(pages) as Page[]).map(link)}</nav>
  </div>
}

function Login({ info, binding, done, bind }: { info: ShopInfo & Mode; binding: boolean; done: () => void; bind: (on: boolean) => void }) {
  const [password, setPassword] = useState('')
  const [code, setCode] = useState('')
  const [key, setKey] = useState<{ secret: string; uri: string }>()
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const fail = useCallback((e: unknown) => {
    setError(message(e))
    if (e instanceof ApiError && (e.status === 401 || e.status === 409)) bind(false)
  }, [bind])
  useEffect(() => {
    if (!binding) { setKey(undefined); return }
    let live = true
    api<{ secret: string; uri: string }>('/admin/authenticator', { body: {} }).then(v => { if (live) setKey(v) }, fail)
    return () => { live = false }
  }, [binding, fail])
  async function submit(event: FormEvent) {
    event.preventDefault()
    if (busy) return
    setBusy(true)
    setError('')
    try {
      if (binding) { await api('/admin/authenticator/bind', { body: { code } }); done(); return }
      const { needsBinding } = await api<{ needsBinding: boolean }>('/admin/login', { body: { password, code } })
      setPassword('')
      if (needsBinding) bind(true)
      else done()
    } catch (e) { fail(e) } finally { setCode(''); setBusy(false) }
  }
  const codeField = <label className="field" key="code"><span>6 位动态码</span>
    <span className="input"><Icon name="shield" /><input value={code} onChange={e => setCode(e.target.value.replace(/\D/g, ''))} placeholder={binding ? '请输入动态码' : '首次登录不用填'} inputMode="numeric" autoComplete="one-time-code" pattern="\d{6}" maxLength={6} required={binding} /></span></label>
  if (info.public) return <main className="login"><form className="panel" onSubmit={submit}>
    <div className="login-head"><Brand info={info} /><Scenery /></div>
    <h1>体验店主后台</h1>
    <p className="muted">不用密码，点一下就能进。可以试着确认收款和发货，其他访客也会看到你的操作。</p>
    {error && <p className="error" role="alert">{error}</p>}
    <button className="primary wide" disabled={busy}>{busy ? '请稍候…' : '进入后台'}<Icon name="right" /></button>
    <a className="link" href="/">返回店铺</a>
  </form></main>
  return <main className="login"><form className="panel" onSubmit={submit}>
    <div className="login-head"><Brand info={info} /><Scenery /></div>
    <h1>{binding ? '绑定验证器' : '店主管理后台'}</h1>
    {binding ? <>
      <div className="bind"><p className="muted">用 Google Authenticator 等验证器扫码，以后每次登录都要输入动态码。</p>
        {key && <><QRCodeSVG value={key.uri} size={176} marginSize={2} title="验证器绑定二维码" />
          <p className="small muted">不能扫码时手动输入密钥</p><code>{key.secret}</code><CopyButton value={key.secret} label="复制密钥" /></>}</div>
      {codeField}</> : <>
      <label className="field" key="password"><span>密码</span>
        <span className="input"><Icon name="lock" /><input type="password" value={password} onChange={e => setPassword(e.target.value)} placeholder="请输入密码" autoComplete="current-password" autoFocus required /></span>
        <small>{info.demo ? '演示密码：demo12345678' : '初始密码在服务器数据目录的 initial-password.txt 里'}</small></label>
      {!info.demo && codeField}</>}
    {error && <p className="error" role="alert">{error}</p>}
    <button className="primary wide" disabled={busy || (binding && !key)}>{busy ? '请稍候…' : binding ? '绑定并登录' : '登录'}<Icon name="right" /></button>
    {binding && <button type="button" className="link" onClick={() => { setError(''); bind(false) }}>返回</button>}
  </form></main>
}

type Overview = {
  days: { date: string; amount: number }[]; todayCount: number; todayAmount: number; monthCount: number; monthAmount: number
  claimed: number; low: Product[]; hasPayment: boolean; hasProduct: boolean
}

function Trend({ days }: { days: Overview['days'] }) {
  const max = Math.max(...days.map(d => d.amount))
  // 坐标轴取整到 1、2、5 的倍数，最少 4 元
  const rough = Math.max(max / 400, 1), unit = 10 ** Math.floor(Math.log10(rough))
  const tick = [1, 2, 5, 10].find(n => n * unit >= rough)! * unit
  const top = tick * 400
  const x = (i: number) => i / (days.length - 1) * 100, y = (v: number) => 100 - v / top * 100
  const points = days.map((d, i) => `${x(i)},${y(d.amount)}`).join(' ')
  return <div className="plot" role="img" aria-label={'近 7 天成交额：' + days.map(d => `${d.date} ${yuan(d.amount)} 元`).join('，')}>
    {[4, 3, 2, 1, 0].map(n => <div className="guide-line" key={n} style={{ top: 100 - n * 25 + '%' }}><span>{n * tick}</span></div>)}
    <svg viewBox="0 0 100 100" preserveAspectRatio="none" aria-hidden="true">
      <defs><linearGradient id="area" x1="0" x2="0" y1="0" y2="1"><stop stopColor="var(--accent)" stopOpacity=".2" /><stop offset="1" stopColor="var(--accent)" stopOpacity="0" /></linearGradient></defs>
      <polygon points={`0,100 ${points} 100,100`} fill="url(#area)" /><polyline points={points} fill="none" stroke="var(--accent)" strokeWidth="2.2" vectorEffect="non-scaling-stroke" strokeLinejoin="round" /></svg>
    {days.map((d, i) => <div className="point" key={d.date} style={{ left: x(i) + '%' }} title={`${d.date} ¥${yuan(d.amount)}`}><i style={{ top: y(d.amount) + '%' }} /><span>{d.date}</span></div>)}
  </div>
}

function Task({ href, icon, tone, title, note, count }: { href: string; icon: string; tone: string; title: string; note: string; count: number }) {
  return <a className="task" href={href}><span className={'square ' + tone}><Icon name={icon} /></span>
    <span><b>{title}</b><small>{note}</small></span><strong>{count}</strong><Icon name="chevron" /></a>
}

function Home() {
  const { data, error, load } = useData<Overview>('/admin/overview')
  const recent = useData<{ orders: Order[] }>('/admin/orders?page=1')
  useEffect(() => { const t = setInterval(() => { if (!document.hidden) { void load(); void recent.load() } }, 15000); return () => clearInterval(t) }, [load, recent.load])
  if (!data) return <p className="loading">{error || '正在加载…'}</p>
  const empty = data.low.filter(p => p.stock === 0).length
  return <>
    {(!data.hasPayment || !data.hasProduct) && <section className="panel block"><h2>开店还差</h2><ul className="todo">
      {!data.hasPayment && <li><span className="square orange"><Icon name="scan" /></span><a href="#settings">上传收款码</a>，否则顾客不能下单</li>}
      {!data.hasProduct && <li><span className="square blue"><Icon name="box" /></span><a href="#products">添加商品并导入卡密</a></li>}</ul></section>}
    <div className="stats">
      <div className="panel stat main"><p><span className="square"><Icon name="yen" /></span>今日成交额</p><Money fen={data.todayAmount} /><small>已确认收款并发货</small></div>
      <div className="panel stat"><p><span className="square blue"><Icon name="doc" /></span>今日订单</p><span className="value">{data.todayCount}<i>单</i></span><small>已发货</small></div>
      <div className="panel stat"><p><span className="square green"><Icon name="chart" /></span>本月成交额</p><Money fen={data.monthAmount} /><small>不含已退款</small></div>
      <div className="panel stat"><p><span className="square purple"><Icon name="ticket" /></span>本月订单</p><span className="value">{data.monthCount}<i>单</i></span><small>已发货</small></div>
    </div>
    <div className="dashboard">
      <section className="panel block"><div className="head"><h2>经营趋势</h2><small className="muted">近 7 天成交额（元）</small></div><Trend days={data.days} /></section>
      <section className="panel block"><div className="head"><h2>待办事项</h2></div><div className="tasks">
        <Task href="#orders?claimed" icon="scan" tone="orange" title="待核款" note={data.claimed ? '核对到账后点确认收款' : '暂无待办'} count={data.claimed} />
        <Task href="#products" icon="box" tone="blue" title="库存不足" note={data.low.length ? data.low.slice(0, 2).map(p => p.name).join('、') : '库存充足'} count={data.low.length} />
        <Task href="#products" icon="refresh" tone="red" title="已售空" note={empty ? '补货后自动恢复销售' : '暂无待办'} count={empty} />
      </div></section>
    </div>
    <section className="panel block"><div className="head"><h2>最近订单</h2><a className="link" href="#orders">全部订单<Icon name="chevron" /></a></div>
      {recent.data?.orders.length ? <ul className="recent">{recent.data.orders.slice(0, 5).map(o => <li key={o.id}>
        <span><b>{o.product} × {o.quantity}</b><small>{o.contact} · {time(o.createdAt)}</small></span><span className="tag" data-status={o.status}>{statusName[o.status]}</span><strong>¥{yuan(o.amount)}</strong></li>)}</ul> :
        <p className="muted small">{recent.error || '还没有订单。'}</p>}</section>
  </>
}
