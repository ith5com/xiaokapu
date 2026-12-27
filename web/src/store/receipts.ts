// 查单凭证只存在顾客自己的浏览器里，格式是「订单号.密钥」
export type Receipt = { id: string; key: string }
const slot = 'xkp-orders'
let memory: Receipt[] = []

export function parseReceipt(value: string): Receipt | null {
  const match = /^\s*(K\d{6}[2-9A-Z]{8})\.([a-z2-7]{26})\s*$/.exec(value)
  return match && { id: match[1], key: match[2] }
}
export const formatReceipt = ({ id, key }: Receipt) => id + '.' + key

export function receipts(): Receipt[] {
  try {
    const saved: unknown = JSON.parse(localStorage.getItem(slot) ?? '[]')
    if (Array.isArray(saved)) return saved.map(v => parseReceipt(String(v))).filter(v => v !== null)
  } catch { /* 无痕模式等情况下只保留在内存里 */ }
  return memory
}
export function saveReceipt(receipt: Receipt) {
  store([receipt, ...receipts().filter(v => v.id !== receipt.id)].slice(0, 100))
}
export function forgetReceipt(id: string) { store(receipts().filter(v => v.id !== id)) }
function store(list: Receipt[]) {
  memory = list
  try { localStorage.setItem(slot, JSON.stringify(list.map(formatReceipt))) } catch { /* 同上 */ }
}
