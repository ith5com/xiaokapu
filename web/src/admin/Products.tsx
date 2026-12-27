import { useState, type FormEvent } from 'react'
import { api, message, time, yuan } from '../api'
import { Art, Icon, productArt } from '../art'
import { Dialog } from '../ui'
import { useData } from './Admin'

export type Product = {
  id: number; name: string; description: string; icon: string; price: number; maxQuantity: number
  sort: number; enabled: boolean; stock: number; reserved: number; sold: number
}
const blank: Product = { id: 0, name: '', description: '', icon: 'spark', price: 0, maxQuantity: 5, sort: 0, enabled: true, stock: 0, reserved: 0, sold: 0 }

export function Products() {
  const { data, error, load } = useData<Product[]>('/admin/products')
  const [edit, setEdit] = useState<Product>()
  const [cards, setCards] = useState<Product>()
  return <><section className="panel block list"><div className="head"><h2>商品列表</h2><button className="primary compact" onClick={() => setEdit(blank)}><Icon name="plus" />添加商品</button></div>
    {error && <p className="error" role="alert">{error}</p>}
    {!data ? <p className="loading">正在加载…</p> : data.length === 0 ? <div className="empty"><Art name="coupon" /><p>还没有商品。先添加商品，再导入卡密。</p></div> :
      <ul className="table products"><li className="table-head" aria-hidden="true"><span>商品</span><span>售价</span><span>可售</span><span>预留</span><span>已售</span><span>状态</span><span>操作</span></li>{data.map(p => <li key={p.id}>
        <div className="product-name"><Art name={p.icon} /><span><b>{p.name}</b><small>每单限购 {p.maxQuantity} 份</small></span></div>
        <strong data-label="售价">¥{yuan(p.price)}</strong><span data-label="可售" className={p.stock <= 3 ? 'low' : ''}>{p.stock}</span><span data-label="预留">{p.reserved}</span><span data-label="已售">{p.sold}</span>
        <span className="tag" data-status={!p.enabled ? '' : p.stock ? 'delivered' : 'claimed'}>{!p.enabled ? '已下架' : p.stock ? '在售' : '售空'}</span>
        <div className="actions"><button className="secondary compact" onClick={() => setCards(p)}>卡密</button><button className="link" onClick={() => setEdit(p)}>编辑</button></div></li>)}</ul>}</section>
    {edit && <Editor product={edit} close={() => setEdit(undefined)} done={() => { setEdit(undefined); void load() }} />}
    {cards && <Cards product={cards} close={() => setCards(undefined)} changed={load} />}
  </>
}

function Editor({ product, close, done }: { product: Product; close: () => void; done: () => void }) {
  const [form, setForm] = useState(product)
  const [price, setPrice] = useState(product.price ? yuan(product.price) : '')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  const set = (patch: Partial<Product>) => setForm({ ...form, ...patch })
  async function run(work: () => Promise<unknown>) {
    if (busy) return
    setBusy(true)
    setError('')
    try { await work(); done() } catch (e) { setError(message(e)) } finally { setBusy(false) }
  }
  function submit(event: FormEvent) {
    event.preventDefault()
    if (!/^\d{1,6}(\.\d{1,2})?$/.test(price)) { setError('价格最多两位小数'); return }
    const { id, name, description, icon, maxQuantity, sort, enabled } = form
    void run(() => api('/admin/products', { body: { id, name, description, icon, maxQuantity, sort, enabled, price: Math.round(Number(price) * 100) } }))
  }
  return <Dialog title={form.id ? '编辑商品' : '添加商品'} close={close}><form onSubmit={submit}>
    <label className="field"><span>名称</span><input value={form.name} onChange={e => set({ name: e.target.value })} maxLength={40} required /></label>
    <label className="field"><span>说明</span><textarea rows={3} value={form.description} onChange={e => set({ description: e.target.value })} maxLength={500} /></label>
    <fieldset className="icons"><legend>图标</legend>{productArt.map((name, i) => <label key={name}><input type="radio" name="icon" aria-label={'图标 ' + (i + 1)} checked={form.icon === name} onChange={() => set({ icon: name })} /><Art name={name} /></label>)}</fieldset>
    <div className="columns">
      <label className="field"><span>价格（元）</span><input value={price} onChange={e => setPrice(e.target.value)} inputMode="decimal" required /></label>
      <label className="field"><span>每单限购</span><input type="number" min={1} max={50} value={form.maxQuantity} onChange={e => set({ maxQuantity: e.target.valueAsNumber || 0 })} required /></label>
      <label className="field"><span>排序</span><input type="number" min={-9999} max={9999} value={form.sort} onChange={e => set({ sort: e.target.valueAsNumber || 0 })} /></label></div>
    <p className="muted small">排序数字小的排在前面。</p>
    <label className="check"><input type="checkbox" checked={form.enabled} onChange={e => set({ enabled: e.target.checked })} />上架销售</label>
    {error && <p className="error" role="alert">{error}</p>}
    <button className="primary" disabled={busy}>{busy ? '保存中…' : '保存'}</button>
    {form.id > 0 && form.stock + form.reserved + form.sold === 0 && <button type="button" className="link danger" disabled={busy}
      onClick={() => { if (confirm(`删除「${product.name}」？`)) void run(() => api('/admin/products/' + form.id, { method: 'DELETE' })) }}>删除商品</button>}
  </form></Dialog>
}

type Card = { id: number; tail: string; status: 'available' | 'reserved' | 'sold'; order: string; createdAt: number }
const cardStatus = { available: '可售', reserved: '预留', sold: '已售' }
function Cards({ product, close, changed }: { product: Product; close: () => void; changed: () => Promise<void> }) {
  const { data, error: loadError, load } = useData<Card[]>(`/admin/products/${product.id}/cards`)
  const [text, setText] = useState('')
  const [busy, setBusy] = useState(false)
  const [notice, setNotice] = useState('')
  const [error, setError] = useState('')
  async function run(work: () => Promise<string>) {
    if (busy) return
    setBusy(true)
    setError('')
    setNotice('')
    try { setNotice(await work()); await Promise.all([load(), changed()]) } catch (e) { setError(message(e)) } finally { setBusy(false) }
  }
  return <Dialog title={product.name + ' · 卡密'} close={close}>
    <form onSubmit={e => { e.preventDefault(); void run(async () => {
      const r = await api<{ added: number; skipped: number }>(`/admin/products/${product.id}/cards`, { body: { cards: text } })
      setText('')
      return `已导入 ${r.added} 条` + (r.skipped ? `，跳过重复的 ${r.skipped} 条` : '')
    }) }}>
      <label className="field"><span>导入卡密</span><textarea className="mono" rows={5} value={text} onChange={e => setText(e.target.value)} placeholder={'每行一条，可以是卡号、激活码或下载链接'} spellCheck={false} required /></label>
      {notice && <p role="status" className="success">{notice}</p>}{(error || loadError) && <p className="error" role="alert">{error || loadError}</p>}
      <button className="primary" disabled={busy}>{busy ? '处理中…' : '导入'}</button></form>
    {data && data.length > 0 && <><h3 className="list-title">最近 200 条</h3><ul className="card-list">{data.map(c => <li key={c.id}>
      <code>••••{c.tail}</code><span className="tag">{cardStatus[c.status]}</span><small className="muted">{c.order || time(c.createdAt)}</small>
      {c.status === 'available' && <button className="link danger" disabled={busy} aria-label={'删除卡密 ' + (c.tail || c.id)}
        onClick={() => { if (confirm('删除这条卡密？删除后不能恢复。')) void run(async () => { await api('/admin/cards/' + c.id, { method: 'DELETE' }); return '已删除' }) }}>删除</button>}</li>)}</ul></>}
  </Dialog>
}
