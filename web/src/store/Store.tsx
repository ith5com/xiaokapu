import { useCallback, useEffect, useState } from 'react'
import { api, message, type Shop, type Status } from '../api'
import { Icon, Scenery, Symbols } from '../art'
import { sourceURL } from '../site'
import { applyBrand, Brand, Dialog, TrialBar } from '../ui'
import { Buy } from './Buy'
import { OrderPage } from './OrderPage'
import { Orders } from './Orders'
import './store.css'

function useHash() {
  const [hash, setHash] = useState(location.hash.slice(1))
  useEffect(() => {
    const update = () => { setHash(location.hash.slice(1)); scrollTo(0, 0) }
    addEventListener('hashchange', update)
    return () => removeEventListener('hashchange', update)
  }, [])
  return hash
}

const stepNames = ['选择商品', '扫码付款', '等待核款', '领取卡密']
function Steps({ step }: { step: number }) {
  return <ol className="steps" aria-label="购买进度">{stepNames.map((name, i) =>
    <li key={name} className={i < step ? 'past' : i === step ? 'on' : ''} aria-current={i === step ? 'step' : undefined}>
      <span className="num">{i < step ? <Icon name="check" /> : i + 1}</span>{name}</li>)}</ol>
}

function Guide({ close }: { close: () => void }) {
  return <Dialog title="购买指南" close={close}><ol className="guide-list">
    <li><h3>选商品，填联系方式</h3><p>确认数量和应付金额后提交订单，库存会为你保留 30 分钟。</p></li>
    <li><h3>扫码付款</h3><p>按订单金额付款，备注里填写页面显示的 6 位备注码，付完点「我已付款」。</p></li>
    <li><h3>等待核款</h3><p>店主核对到账后，系统自动发货，订单页会自动更新。</p></li>
    <li><h3>查看卡密</h3><p>在订单里查看和复制。换设备时用「查单凭证」找回订单，请勿把凭证发给别人。</p></li>
  </ol><button type="button" className="primary wide" onClick={close}>知道了</button></Dialog>
}

export function Store() {
  const hash = useHash()
  const [shop, setShop] = useState<Shop>()
  const [error, setError] = useState('')
  const [status, setStatus] = useState<Status>()
  const [guide, setGuide] = useState(false)
  const load = useCallback(() => api<Shop>('/shop').then(data => {
    applyBrand(data)
    setShop(data)
    setError('')
  }, e => setError(message(e))), [])
  useEffect(() => { void load() }, [load])

  if (!shop) return <main className="loading" role="status">
    {error ? <><p>{error}</p><button className="primary" onClick={load}>重新加载</button></> : '正在加载…'}
  </main>

  const orderID = hash.startsWith('order/') ? hash.slice(6) : ''
  const view = orderID ? 'order' : hash === 'orders' ? 'orders' : 'buy'
  const step = view === 'buy' ? 0 : status === 'delivered' ? 3 : status === 'claimed' ? 2 : 1
  return <div className="store" data-view={view}>
    <Symbols />
    {shop.public && <TrialBar mode={shop} shop />}
    <header className="topbar"><div className="wrap">
      <a href="#" className="home" aria-label={shop.name + '首页'}><Brand info={shop} /></a>
      <nav aria-label="主导航">
        <a href="#" aria-current={view === 'buy' ? 'page' : undefined}>选购商品</a>
        <a href="#orders" aria-current={view === 'buy' ? undefined : 'page'}>我的订单</a>
      </nav>
      <button type="button" className="guide" onClick={() => setGuide(true)}><Icon name="book" /><span>购买指南</span></button>
    </div></header>
    <div className="sky">
      <div className="hero"><div className="wrap"><Scenery />
        <h1>{view === 'orders' ? '我的订单' : view === 'order' ? '订单详情' : shop.slogan || shop.name}</h1>
        {view === 'orders' ? <p className="muted">查看付款和发货进度，或用查单凭证找回订单。</p> : <Steps step={step} />}
      </div></div>
      <main className="wrap">
        {view === 'buy' && shop.notice && <p className="notice"><Icon name="bell" /><span>{shop.notice}</span></p>}
        {orderID ? <OrderPage key={orderID} id={orderID} shop={shop} onStatus={setStatus} /> :
          view === 'orders' ? <Orders /> : <Buy shop={shop} reload={load} />}
      </main>
      <footer className="wrap foot">
        {shop.support && <p><Icon name="chat" />客服：{shop.support}</p>}
        <p><Icon name="shield" />{shop.demo && '演示店铺，不会真实收款 · '}由开源项目{sourceURL ? <a href={sourceURL} target="_blank" rel="noreferrer">「小卡铺」</a> : '「小卡铺」'}提供技术支持</p>
      </footer>
    </div>
    {guide && <Guide close={() => setGuide(false)} />}
  </div>
}
