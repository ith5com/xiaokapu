import { useEffect, useRef, useState, type ReactNode } from 'react'
import logo from './logo.svg'
import type { Mode, ShopInfo } from './api'
import { Icon } from './art'
import { sourceURL } from './site'

const luminance = (rgb: number[]) => {
  const [r, g, b] = rgb.map(v => { v /= 255; return v <= 0.04045 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4 })
  return 0.2126 * r + 0.7152 * g + 0.0722 * b
}

function hue([r, g, b]: number[]) {
  const max = Math.max(r, g, b), range = max - Math.min(r, g, b)
  if (!range) return 221
  const h = max === r ? (g - b) / range : max === g ? 2 + (b - r) / range : 4 + (r - g) / range
  return h * 60
}

/** 公开体验页面顶部的说明和入口。 */
export function TrialBar({ mode, shop }: { mode: Mode; shop?: boolean }) {
  return <aside className="trial" aria-label="体验说明"><p><strong>体验页面</strong>商品和卡密都是虚构的，不会真实收款，数据每小时重置。</p>
    <nav aria-label="体验入口">{shop && <a href="/admin">看店主后台</a>}
      {sourceURL && <a href={sourceURL} target="_blank" rel="noreferrer">免费下载源码</a>}
      {mode.promo && <a className="promo" href={mode.promo.url} target="_blank" rel="noreferrer">{mode.promo.text}</a>}</nav></aside>
}

export function applyBrand(info: ShopInfo, suffix = '') {
  document.title = info.name + suffix
  const root = document.documentElement.style
  const accent = [1, 3, 5].map(i => parseInt(info.accent.slice(i, i + 2), 16))
  // 主题色可以随便选：按钮文字自动选深浅，彩色文字加深到在浅底上看得清
  let deep = accent.map(v => v * 0.8)
  while (luminance(deep) > 0.13) deep = deep.map(v => v * 0.92)
  // 头图是蓝色的，按主题色旋转色相
  root.setProperty('--hue', Math.round(hue(accent) - 221) + 'deg')
  root.setProperty('--accent', info.accent)
  root.setProperty('--on-accent', luminance(accent) > 0.2 ? '#17211f' : '#ffffff')
  root.setProperty('--deep', `rgb(${deep.map(Math.round).join(' ')})`)
}

export function Brand({ info }: { info: ShopInfo }) {
  return <span className="brand">
    <img src={info.images.logo ? '/api/images/logo?v=' + info.images.logo : logo} alt="" />{info.name}
  </span>
}

export function Money({ fen }: { fen: number }) {
  const [whole, fraction] = (fen / 100).toLocaleString('en-US', { minimumFractionDigits: 2 }).split('.')
  return <span className="money"><small>¥</small>{whole}<i>.{fraction}</i></span>
}

export function CopyButton({ value, label = '复制', className = 'link' }: { value: string; label?: string; className?: string }) {
  const [state, setState] = useState<'' | 'ok' | 'failed'>('')
  useEffect(() => {
    if (!state) return
    const timer = setTimeout(() => setState(''), 1800)
    return () => clearTimeout(timer)
  }, [state])
  // 剪贴板接口只在 HTTPS 或本机可用，不可用时提示手动复制
  return <button type="button" className={className} onClick={async () => {
    try { await navigator.clipboard.writeText(value); setState('ok') } catch { setState('failed') }
  }}><Icon name={state === 'ok' ? 'check' : 'copy'} />
    <span aria-live="polite">{state === 'ok' ? '已复制' : state === 'failed' ? '请手动选中复制' : label}</span></button>
}

export function Dialog({ title, close, children }: { title: string; close: () => void; children: ReactNode }) {
  const ref = useRef<HTMLDialogElement>(null)
  useEffect(() => { ref.current?.showModal() }, [])
  return <dialog ref={ref} aria-label={title} onCancel={event => { event.preventDefault(); close() }}>
    <header><h2>{title}</h2><button type="button" className="close" aria-label="关闭" onClick={close}><Icon name="close" /></button></header>
    {children}
  </dialog>
}
