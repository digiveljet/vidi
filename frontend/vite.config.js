import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import tailwindcss from '@tailwindcss/vite'

const backend = process.env.VIDI_BACKEND || 'http://127.0.0.1:8794'

export default defineConfig({
  plugins: [vue(), tailwindcss()],
  server: {
    proxy: {
      '/api': backend,
      '/posters': backend,
    },
  },
  build: {
    outDir: 'dist',
  },
})
