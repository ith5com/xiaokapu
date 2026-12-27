import { useState, type FormEvent, type ReactNode } from 'react'
import { api, message, type ShopInfo } from '../api'
import { Icon } from '../art'
import { useData } from './Admin'

type Telegram = { hasToken: boolean; chat: string; onCreated: boolean; onClaimed: boolean }
type Data = ShopInfo & { demo: boolean; telegram: Telegram }

function Section({ title, icon, tone, hint, children, action }: { title: string; icon: string; tone: string; hint?: ReactNode; children: ReactNode; action?: { label: string; run: () => Promise<string> } }) {
  const [busy, setBusy] = useState(false)
  const [notice, setNotice] = useState('')
  const [error, setError] = useState('')
  async function submit(event: FormEvent) {
    event.preventDefault()
    if (busy || !action) return
    setBusy(true)
    setError('')
    setNotice('')
    try { setNotice(await action.run()) } catch (e) { setError(message(e)) } finally { setBusy(false) }
  }
  return <form className="panel block" onSubmit={submit}><div className="head"><h2><span className={'square ' + tone}><Icon name={icon} /></span>{title}</h2></div>{hint && <p className="note">{hint}</p>}{children}
    {notice && <p className="success" role="status">{notice}</p>}{error && <p className="error" role="alert">{error}</p>}
    {action && <button className="primary compact" disabled={busy}>{busy ? '处理中…' : action.label}</button>}</form>
}

export function Settings({ changed }: { changed: () => Promise<unknown> }) {
  const { data, error, load } = useData<Data>('/admin/settings')
  if (!data) return <p className="loading">{error || '正在加载…'}</p>
  const refresh = async () => { await Promise.all([load(), changed()]) }
  return <div className="settings"><Shop data={data} refresh={refresh} /><Images data={data} refresh={refresh} />
    <TelegramForm data={data} refresh={refresh} /><Password demo={data.demo} /></div>
}

type Props = { data: Data; refresh: () => Promise<void> }
function Shop({ data, refresh }: Props) {
  const [form, setForm] = useState({ name: data.name, slogan: data.slogan, notice: data.notice, support: data.support, accent: data.accent })
  const set = (patch: Partial<typeof form>) => setForm({ ...form, ...patch })
  if (data.demo) return <Section title="店铺信息" icon="box" tone="blue"><p className="muted">店名、公告、客服和主题色在这里修改。演示模式不能修改。</p></Section>
  return <Section title="店铺信息" icon="box" tone="blue" action={{ label: '保存', run: async () => { await api('/admin/settings', { body: form }); await refresh(); return '已保存' } }}>
    <div className="columns two"><label className="field"><span>店铺名称</span><input value={form.name} onChange={e => set({ name: e.target.value })} maxLength={20} required /></label>
      <label className="field"><span>主题色</span><input type="color" value={form.accent} onChange={e => set({ accent: e.target.value })} /></label></div>
    <label className="field"><span>一句话简介</span><input value={form.slogan} onChange={e => set({ slogan: e.target.value })} maxLength={60} /></label>
    <label className="field"><span>公告</span><textarea rows={3} value={form.notice} onChange={e => set({ notice: e.target.value })} maxLength={500} /></label>
    <label className="field"><span>客服联系方式</span><input value={form.support} onChange={e => set({ support: e.target.value })} maxLength={120} /></label>
  </Section>
}

const imageLabels = { alipay: '支付宝收款码', wechat: '微信收款码', logo: '店标' }
function Images({ data, refresh }: Props) {
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState('')
  async function save(name: string, file?: File) {
    setBusy(true)
    setError('')
    try {
      if (file && file.size > 1 << 20) throw new Error('图片不能超过 1 MB')
      const encoded = file ? await new Promise<string>((resolve, reject) => {
        const reader = new FileReader()
        reader.onload = () => resolve(String(reader.result).split(',')[1] ?? '')
        reader.onerror = () => reject(new Error('读取图片失败'))
        reader.readAsDataURL(file)
      }) : ''
      await api('/admin/images/' + name, { body: { data: encoded } })
      await refresh()
    } catch (e) { setError(message(e)) } finally { setBusy(false) }
  }
  if (data.demo) return <Section title="收款码和店标" icon="scan" tone="green"><p className="muted">在这里上传支付宝、微信收款码和店标。演示模式不能修改。</p></Section>
  return <Section title="收款码和店标" icon="scan" tone="green" hint="PNG 或 JPG，不超过 1 MB。上传后请自己扫一次，确认收款账户正确。"><div className="uploads">
    {(Object.keys(imageLabels) as (keyof typeof imageLabels)[]).map(name => <div key={name}>
      <div className="upload-view">{data.images[name] ? <img src={`/api/images/${name}?v=${data.images[name]}`} alt={imageLabels[name]} /> : <span className="muted small"><Icon name="image" />未上传</span>}</div>
      <strong>{imageLabels[name]}</strong>
      <label className="secondary compact">{data.images[name] ? '更换' : '上传'}<input type="file" accept="image/png,image/jpeg" aria-label={'上传' + imageLabels[name]} disabled={busy}
        onChange={e => { const file = e.target.files?.[0]; e.target.value = ''; if (file) void save(name, file) }} /></label>
      {data.images[name] && <button type="button" className="link" disabled={busy} onClick={() => { if (confirm(`删除${imageLabels[name]}？`)) void save(name) }}>删除</button>}</div>)}
  </div>{error && <p className="error" role="alert">{error}</p>}</Section>
}

function TelegramForm({ data, refresh }: Props) {
  const [token, setToken] = useState('')
  const [form, setForm] = useState({ chat: data.telegram.chat, onCreated: data.telegram.onCreated, onClaimed: data.telegram.onClaimed })
  const [chats, setChats] = useState<{ id: string; name: string }[]>()
  const [notice, setNotice] = useState('')
  async function run(work: () => Promise<string>) { try { setNotice(await work()) } catch (e) { setNotice(message(e)) } }
  if (data.demo) return <Section title="Telegram 通知" icon="bell" tone="purple"><p className="muted">演示模式不能配置。</p></Section>
  return <Section title="Telegram 通知" icon="bell" tone="purple" hint="在 Telegram 里找 @BotFather 创建机器人，保存 Token 后给机器人发一条消息，再点「查找会话」。机器人只发通知，不能操作订单。"
    action={{ label: '保存', run: async () => { await api('/admin/telegram', { body: { ...form, token } }); setToken(''); await refresh(); return '已保存' } }}>
    <label className="field"><span>机器人 Token</span><input type="password" value={token} onChange={e => setToken(e.target.value.trim())} placeholder={data.telegram.hasToken ? '已保存，不修改请留空' : ''} autoComplete="off" /></label>
    <label className="field"><span>Chat ID</span><input value={form.chat} onChange={e => setForm({ ...form, chat: e.target.value.trim() })} autoComplete="off" /></label>
    {chats && (chats.length ? <div className="chats">{chats.map(c => <button type="button" className="secondary compact" key={c.id} onClick={() => { setForm({ ...form, chat: c.id }); setNotice('已填入，请保存') }}>{c.name || c.id}</button>)}</div> :
      <p className="muted small">没有找到会话，请先给机器人发一条消息。</p>)}
    <label className="check"><input type="checkbox" checked={form.onClaimed} onChange={e => setForm({ ...form, onClaimed: e.target.checked })} />顾客说已付款时通知</label>
    <label className="check"><input type="checkbox" checked={form.onCreated} onChange={e => setForm({ ...form, onCreated: e.target.checked })} />有新订单时通知</label>
    {data.telegram.hasToken && <div className="chats">
      <button type="button" className="link" onClick={() => run(async () => { setChats(await api('/admin/telegram/chats', { body: {} })); return '' })}>查找会话</button>
      <button type="button" className="link" onClick={() => run(async () => { await api('/admin/telegram/test', { body: {} }); return '测试消息已发送' })}>发送测试</button>
      <button type="button" className="link" onClick={() => { if (confirm('移除机器人？之后不再收到通知。')) void run(async () => { await api('/admin/telegram', { body: { ...form, remove: true } }); setForm({ chat: '', onCreated: false, onClaimed: true }); await refresh(); return '已移除' }) }}>移除</button></div>}
    {notice && <p className="small" role="status">{notice}</p>}
  </Section>
}

function Password({ demo }: { demo: boolean }) {
  const [form, setForm] = useState({ current: '', password: '', code: '' })
  if (demo) return null
  return <Section title="修改密码" icon="lock" tone="orange" hint="修改后其他设备会退出登录。" action={{ label: '修改密码', run: async () => {
    await api('/admin/password', { body: form }); setForm({ current: '', password: '', code: '' }); return '密码已修改' } }}>
    <label className="field"><span>当前密码</span><input type="password" value={form.current} onChange={e => setForm({ ...form, current: e.target.value })} autoComplete="current-password" required /></label>
    <label className="field"><span>新密码</span><input type="password" value={form.password} onChange={e => setForm({ ...form, password: e.target.value })} autoComplete="new-password" minLength={12} required /><small>至少 12 位</small></label>
    <label className="field"><span>6 位动态码</span><input value={form.code} onChange={e => setForm({ ...form, code: e.target.value })} inputMode="numeric" pattern="\d{6}" maxLength={6} autoComplete="one-time-code" required /></label>
  </Section>
}

export function Logs() {
  const { data, error } = useData<{ time: number; action: string; detail: string; ip: string }[]>('/admin/logs')
  return <section className="panel block list"><div className="head"><h2>操作日志</h2><small className="muted">最近 200 条</small></div>
    {!data ? <p className="loading">{error || '正在加载…'}</p> : data.length === 0 ? <p className="empty">还没有记录。</p> :
      <ul className="table logs"><li className="table-head" aria-hidden="true"><span>操作</span><span>内容</span><span>IP</span><span>时间</span></li>{data.map((v, i) => <li key={i}>
        <b>{v.action}</b><span>{v.detail || '—'}</span><small>{v.ip}</small><small>{new Date(v.time).toLocaleString('zh-CN', { hour12: false })}</small></li>)}</ul>}</section>
}
