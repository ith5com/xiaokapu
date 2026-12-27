import { lazy, StrictMode, Suspense } from 'react'
import { createRoot } from 'react-dom/client'
import './base.css'
import { Store } from './store/Store'

// 后台单独打包，顾客不会下载到后台代码
const Admin = lazy(() => import('./admin/Admin'))
const admin = /^\/admin\/?$/.test(location.pathname)

createRoot(document.getElementById('root')!).render(
  <StrictMode>{admin ? <Suspense fallback={null}><Admin /></Suspense> : <Store />}</StrictMode>,
)
