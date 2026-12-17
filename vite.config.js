import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
export default defineConfig({
  base: './',
  plugins: [vue()],
  server: {
    proxy: {
      '/ws/risks': {
        target: process.env.WS_TARGET || 'ws://localhost:8080',
        ws: true,
        changeOrigin: true,
      },
      '/api': {
        target: process.env.API_TARGET || 'http://127.0.0.1:8081',
        changeOrigin: true,
        rewrite: (path) => path.replace(/^\/api\b/, ''),
      },
    },
  },
})
