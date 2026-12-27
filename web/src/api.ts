export type Method = 'alipay' | 'wechat'
export type Status = 'pending' | 'claimed' | 'delivered' | 'expired' | 'cancelled' | 'refunded'

export type ShopInfo = {
  name: string; slogan: string; notice: string; support: string; accent: string
  images: Partial<Record<'logo' | Method, string>>
}
export type Item = { id: number; name: string; description: string; icon: string; price: number; maxQuantity: number; stock: number }
export type Mode = { demo: boolean; public: boolean; promo?: { url: string; text: string } }
export type Shop = ShopInfo & Mode & { methods: Method[]; products: Item[] }
export type Order = {
  id: string; productId: number; product: string; icon: string; quantity: number; amount: number
  contact: string; method: Method; status: Status; paymentRef?: string; note?: string
  createdAt: number; expiresAt: number; claimedAt: number; deliveredAt: number
}

export const methodName: Record<Method, string> = { alipay: '支付宝', wechat: '微信支付' }
export const statusName: Record<Status, string> = {
  pending: '待付款', claimed: '待核款', delivered: '已发货', expired: '已过期', cancelled: '已取消', refunded: '已退款',
}

export class ApiError extends Error {
  constructor(message: string, readonly status: number) { super(message) }
}

export async function api<T>(path: string, options: { method?: string; body?: unknown; key?: string } = {}): Promise<T> {
  const headers: Record<string, string> = {}
  if (options.body !== undefined) headers['Content-Type'] = 'application/json'
  if (options.key) headers['X-Order-Key'] = options.key
  let response: Response
  try {
    response = await fetch('/api' + path, {
      method: options.method ?? (options.body === undefined ? 'GET' : 'POST'), headers,
      body: options.body === undefined ? undefined : JSON.stringify(options.body),
    })
  } catch {
    throw new ApiError('网络连接失败，请重试', 0)
  }
  const data = await response.json().catch(() => null)
  if (!response.ok) throw new ApiError(data?.error ?? '服务暂时不可用，请稍后重试', response.status)
  return data as T
}

export const yuan = (fen: number) => (fen / 100).toFixed(2).replace(/\.00$/, '')
export const time = (ms: number) => new Date(ms).toLocaleString('zh-CN', { hour12: false, month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit' })
export const message = (error: unknown) => error instanceof Error ? error.message : '操作失败，请重试'
