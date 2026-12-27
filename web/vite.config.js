import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

export default defineConfig({
  plugins: [react()],
  server: { port: 5173, proxy: { '/api': 'http://127.0.0.1:8080' } },
  // 不内联图片，配合后端的内容安全策略
  build: { assetsInlineLimit: 0 },
})
